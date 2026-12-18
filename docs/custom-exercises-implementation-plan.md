# Custom Exercises Implementation Plan

Plan for **user-owned custom exercises**, exposed only through an authenticated JSON API. Custom exercises live in the same `exercises` table as system exercises, distinguished by `user_id`; a user can read and write only their own rows.

Builds on plan 2 (`docs/exercises-implementation-plan.md`) — the `exercises` table, `models.Exercise`, the vocabulary enums (including `difficulty`), and the shared exercise resource must exist first. Plan 1 (`docs/equipment-implementation-plan.md`) supplies the equipment catalog referenced by custom exercises.

Source requirements: `migrate_docs/features/custom-exercise-management.md` and the "Custom exercises" section of `migrate_docs/API.md`.

## Scope

In scope:

- Migration adding `user_id`, replacing the global unique `name` index with the per-owner composite index.
- Ownership helpers on `models.Exercise` and an `exercises()` relation on `models.User`.
- `GET`, `POST`, `PUT`, `DELETE` on `/api/custom-exercises`.
- Store/update request validation with per-owner name uniqueness.
- Scoping the existing system exercise reads (API and dashboard) to `user_id IS NULL`.
- Feature tests.

Out of scope:

- Any web UI for custom exercises — there is no `CustomExerciseController`, no `/custom-exercises` page routes, and no dashboard nav item.
- Staff management of user content; staff manage system exercises only.
- Routines and likes.

## Endpoints

| Method | Path | Auth | Purpose |
| --- | --- | --- | --- |
| `GET` | `/api/custom-exercises` | Bearer | The requester's custom exercises, paginated by name |
| `POST` | `/api/custom-exercises` | Bearer | Create one owned by the requester → `201` |
| `GET` | `/api/custom-exercises/{exercise}` | Bearer | One of the requester's custom exercises → `200` / `404` |
| `PUT` | `/api/custom-exercises/{exercise}` | Bearer | Update one of theirs → `200` / `404` |
| `DELETE` | `/api/custom-exercises/{exercise}` | Bearer | Delete one of theirs → `204` / `404` |

All five join the existing `auth.Via(apiauth.Guard)` group in `routes/api.go`. None require an `exercises.*` staff permission — ownership is the only authorisation.

The existing public endpoints keep their paths but change behaviour: `GET /api/exercises` and `GET /api/exercises/{exercise}` return system exercises only (`user_id IS NULL`), and `404` for a custom exercise UUID.

## Response contract

Custom exercise resources use the plan 2 shape plus the ownership flag:

```json
{
  "uuid": "0199b1e2-4a10-7c33-9a5e-2f8a4e0c9c11",
  "is_custom": true,
  "name": "My Bench Press",
  "description": "My preferred variation.",
  "exercise_type": "weighted",
  "category": "strength",
  "difficulty": "hard",
  "track_options": ["reps"],
  "primary_muscle": "chest",
  "secondary_muscles": ["triceps"],
  "equipment": [{ "id": 3, "name": "Olympic Barbell" }],
  "created_at": "2026-12-16T10:00:00.000000Z",
  "updated_at": "2026-12-16T10:00:00.000000Z"
}
```

- `uuid` is the primary key; numeric `id` and `user_id` are never serialised.
- `is_custom` is `true` on custom endpoints and `false` on the public system endpoints.
- `GET /api/custom-exercises` returns `data`, `links`, and `meta` via `Paginate`.
- `POST` → `201 Created`; `PUT` → `200`; `DELETE` → `204 No Content`.
- Missing or invalid bearer token → `401 {"message":"Unauthenticated."}`.
- Unknown UUID, a system exercise, or another user's exercise → `404`, checked **before** validation so responses never reveal that a hidden record exists.
- Invalid input on an owned record → `422` with field errors.

### Request fields (create and update)

| Field | Required | Rules |
| --- | --- | --- |
| `name` | Yes | max 255; unique among the requester's own exercises |
| `description` | No | nullable string, max 1000 |
| `exercise_type` | Yes | one of `bodyweight`, `weighted`, `assisted` |
| `category` | Yes | one of `cardio`, `stretching`, `strength` |
| `difficulty` | Yes | one of `easy`, `medium`, `hard` |
| `track_options` | Yes | at least one of `reps`, `time`, `distance`; no duplicates |
| `primary_muscle` | Yes | a supported muscle |
| `secondary_muscles` | No | supported muscles; no duplicates |
| `equipment` | No | equipment IDs; no duplicates; must exist |

A client-supplied `user_id` (or `uuid`) is ignored; ownership always comes from the bearer token. Different users may reuse a name; reusing your own name returns `422`.

## Technical approach

### Migration

`database/migrations/0001_01_01_000010_add_user_id_to_exercises_table.go`:

```go
func addUserIDToExercisesTable(ctx context.Context) error {
	return schema.Alter(ctx, "exercises", func(table *schema.Blueprint) {
		table.DropUnique("exercises_name_unique")
		table.ForeignID("user_id").Nullable().Constrained().CascadeOnDelete()
		table.Unique("user_id", "name") // exercises_user_id_name_unique
	})
}
```

- `user_id` NULL means system content; set means custom content owned by that user.
- `CascadeOnDelete` removes a user's custom exercises with the account.
- Dropping the global unique index is what lets different users reuse a name.
- System name uniqueness moves into the dashboard form, because a SQL unique index treats `NULL` `user_id` rows as distinct: `Store` rejects a name already taken by any system row, and `Update` rejects a name taken by a *different* system row, via an explicit `WhereNull("user_id").Where("name", ...)` query. This matches the known limitation in migrate_docs.
- Rollback restores the global unique index and drops the column.

Register it in `migrations.All` after the plan 2 migrations.

### Model changes

`models/exercise.go`:

```go
UserID *int64 `json:"user_id"`

func (e Exercise) IsSystem() bool { return e.UserID == nil }
func (e Exercise) IsCustom() bool { return e.UserID != nil }
```

Add an inverse relation on the model:

```go
User *User `json:"user,omitzero" model:"belongs_to"`
```

`models/user.go` gains:

```go
Exercises []Exercise `json:"exercises,omitzero" model:"has_many"`
```

`database/factories/exercise.go` gains a `Custom(user)` state that sets `UserID`; the default stays system.

### Ownership resolution

Resolve member routes through the relationship, which returns `404` for anything outside the owner's set — no separate existence check, and no IDOR surface:

```go
user := models.CurrentUser(r)
exercise, err := model.Related[models.Exercise](user, "exercises").FromRoute(r, "exercise")
if err != nil {
	return web.Fail(err) // *db.NotFoundError → 404
}
```

`model.Related` takes the parent pointer and returns a `*Builder` scoped to the relationship, so `FromRoute` parses the UUID key and restricts the lookup to `user_id = user.ID` in one step. A system exercise and another user's exercise both miss the scope and return `404` — no separate existence check and no IDOR surface.

Collection reads scope the same way:

```go
exercises, err := model.Query[models.Exercise]().
	Where("user_id", "=", user.ID).
	With("equipment").
	OrderBy("name").
	Paginate(r, r.Page(15))
```

### Handlers

New package `handlers/customexercises`, containing only `Index`, `Store`, `Show`, `Update`, and `Destroy` — no `Create`/`Edit` pages.

- `Index` — the requester's exercises, paginated, `WithQueryString()` so page links keep any query params.
- `Store` — validate, then create through the relation so ownership is assigned from the token and never from input: `model.Create(r, &models.Exercise{...})` with `UserID` set from `user.ID`, then `model.Sync(r, &exercise, "equipment", form.Equipment)`, return `web.Created(resource)`.
- `Show` — resolve through `Related`, return `web.JSON(resource)`.
- `Update` — resolve through `Related` **before** validating, then update scalars and `Sync` the equipment.
- `Destroy` — resolve through `Related`, delete, return `web.NoContent()`.

Keep the resource in one shared constructor with plan 2 (`exerciseResource`) and add `IsCustom` to it, so system and custom responses stay byte-compatible apart from the flag.

### Validation

Two form types in the handler package. They reuse plan 2's field rules, with two differences: the name rule is owner-scoped, and the equipment field is JSON-named `equipment` (the documented API field) rather than the dashboard's `equipment_ids`.

```go
// Store
rule.Field(&f.Name, rule.Required, rule.Max(255),
	rule.Unique("exercises", "name").Where("user_id", user.ID))

// Update
rule.Field(&f.Name, rule.Required, rule.Max(255),
	rule.Unique("exercises", "name").Where("user_id", user.ID).Ignore(exercise.ID))
```

`Where("user_id", user.ID)` never matches system rows (NULL), so a system exercise name never blocks a custom one and vice versa. Map `db.IsUniqueViolation(err)` onto the `name` field error to close the validation/insert race.

Every other rule is identical to plan 2: `rule.In(...)` over the vocabulary, `rule.Min(1)`/`rule.Max(n)` on list lengths, `rule.Each(rule.Distinct, rule.In(...))` to reject duplicate array values, `rule.Each(rule.Distinct, model.Exists[models.Equipment]())` on `equipment`, and `rule.Required` on `track_options`. The form struct itself is:

```go
type NewCustomExercise struct {
	Name             string   `json:"name"`
	Description      *string  `json:"description"`
	ExerciseType     string   `json:"exercise_type"`
	Category         string   `json:"category"`
	Difficulty       string   `json:"difficulty"`
	TrackOptions     []string `json:"track_options"`
	PrimaryMuscle    string   `json:"primary_muscle"`
	SecondaryMuscles []string `json:"secondary_muscles"`
	Equipment        []int64  `json:"equipment"`
}
```

`UpdateCustomExercise` embeds or mirrors it; `rule.Unique(...).Ignore(...)` is the only rule that differs between the two.

No policy type is introduced. The app gates access with route middleware plus explicit handler checks (`access.Gate`, `model.FromRoute`, `web.Abort`), and ownership here is a handler-level `Related` scope that already yields `404`; adding a policy for one resource would be a second, unused mechanism. If a policy is added later, move the owner check into it without changing the routes.

### Routes

In `routes/api.go`, inside the existing guarded group:

```go
route.Middleware(auth.Via(apiauth.Guard)).Group(func(route *routing.Router) {
	route.Post("/logout", apiauth.Logout)
	route.Get("/user", apiauth.CurrentUser)

	route.Get("/custom-exercises", customexercises.Index).Name("api.custom-exercises.index")
	route.Post("/custom-exercises", customexercises.Store).Name("api.custom-exercises.store")
	route.Get("/custom-exercises/{exercise}", customexercises.Show).Name("api.custom-exercises.show")
	route.Put("/custom-exercises/{exercise}", customexercises.Update).Name("api.custom-exercises.update")
	route.Delete("/custom-exercises/{exercise}", customexercises.Destroy).Name("api.custom-exercises.destroy")
})
```

### System-content guards

Plan 2's read paths must become system-only in this plan:

- `handlers/exercisesapi.Index` and `.Show` — add `.WhereNull("user_id")`; `Show` returns `404` for a custom UUID.
- `handlers/exercises.Index`, `Show`, `Edit`, `Update`, `Destroy` — scope queries to `user_id IS NULL` and `404` on a custom record resolved directly, so a forged request or a direct action call cannot touch user content.
- `handlers/exercises.Store` and `.Update` — replace `model.Unique[models.Exercise]()` with an explicit system-only name check, since the composite index no longer covers `NULL` `user_id` rows:

```go
taken, err := model.Query[models.Exercise]().
	WhereNull("user_id").
	Where("name", "=", form.Name).
	When(exercise != nil, func(q *model.Builder[models.Exercise]) *model.Builder[models.Exercise] {
		return q.Where("id", "!=", exercise.ID)
	}).
	Exists(r)
if taken {
	return web.Invalid("name", "An exercise with that name already exists.")
}
```

### Frontend

None. Custom exercises are API-only; no pages, components, or nav items are added.

## Implementation tasks in order

1. **Migration** — add `add_user_id_to_exercises_table`, register it in `migrations.All`, run it.
2. **Model changes** — `UserID`, `IsSystem`, `IsCustom`, the `user()` relation, `User.Exercises`, and the factory state.
3. **Resource** — add `is_custom` to the shared exercise resource.
4. **Forms** — add the store and update forms with per-owner unique name rules.
5. **Handler** — add `handlers/customexercises` with the five actions.
6. **Routes** — wire the five authenticated routes in `routes/api.go`.
7. **System guards** — scope the public API and the dashboard to system exercises.
8. **Tests** — add `tests/feature/custom_exercises_api_test.go` and extend the plan 2 suites.
9. **Verify** — `go test ./...`, `go vet ./...`, `gofmt -w .`, `npm run types:check`, `npm run build`, then update `migrate_docs/API.md`, `migrate_docs/AUTHORIZATION.md`, `migrate_docs/ARCHITECTURE.md`, and `migrate_docs/CHANGELOG.md`.

Tasks 1–3 are prerequisites; 4–7 can proceed in parallel.

## Tests

`tests/feature/custom_exercises_api_test.go`:

- A bearer-authenticated user can create, list, show, update, and delete their own custom exercises.
- `POST` sets the owner from the token and ignores a supplied `user_id` and `uuid`.
- Two different users can create custom exercises with the same name.
- One user cannot create two custom exercises with the same name → `422`.
- `GET /api/custom-exercises` returns only the requester's rows; another user's rows never appear.
- `GET`, `PUT`, and `DELETE` for another user's exercise return `404`; the record is unchanged after a failed delete.
- A system exercise UUID returns `404` on every custom endpoint.
- `DELETE` returns `204` and removes the pivot rows.
- Missing, malformed, and invalid bearer tokens return `401`.
- Validation rejects an invalid `difficulty`, invalid vocabulary values, empty or duplicated arrays, unknown equipment IDs, and a duplicate name.

Extend the plan 2 suites:

- `exercises_api_test.go` — `GET /api/exercises` excludes custom rows; `GET /api/exercises/{exercise}` returns `404` for a custom UUID; the resource reports `is_custom: false`.
- `exercises_test.go` — the dashboard index shows system exercises only; `Edit`, `Update`, and `Destroy` return `404` for a custom exercise resolved directly.

Model tests:

- `IsSystem` / `IsCustom` return the right value for NULL and non-NULL `user_id`.
- Deleting a user cascades to their custom exercises.
- A new custom exercise receives a unique UUID.

## Acceptance criteria

- Any authenticated user can create, list, read, update, and delete their own custom exercises over the bearer-token API, with no staff permission required.
- Cross-owner and system-resource requests to every custom endpoint return `404`, checked before validation.
- The public `/api/exercises` endpoints and the staff dashboard expose system exercises only.
- The custom exercise API exposes no other user's data, no numeric IDs, and no `user_id`.
- Client-supplied `user_id` and `uuid` are ignored; ownership comes only from the token.
- Names are unique per owner, different users may reuse a name, and deleting a user removes their custom exercises.
- `difficulty` is validated and returned on custom exercises exactly as on system exercises.
- The exercise API remains free of any staff-permission check on custom endpoints.

## Risks and notes

- **System name uniqueness:** after the index change, system uniqueness lives only in the dashboard form validation, so two system exercises with the same name can be inserted by a direct query. This matches migrate_docs' known limitation; a generated scope column is the documented future fix.
- **`model.Related` scoping:** the plan relies on relationship-scoped route binding for the `404` guarantee. Verify the helper returns `404` (not `500`) for a UUID that parses but is outside the scope, and that a malformed UUID still returns `404`.
- **Validation/insert race:** `Where("user_id", ...)` plus a composite unique index keeps the database authoritative; always translate the unique violation to a `422`.
- **Pagination shape:** `Paginate` emits `data` alongside `links` and `meta`. Confirm the mobile client accepts that shape (it matches the documented `migrate_docs/API.md` contract).
- **No web surface:** deliberately no routes, handlers, pages, or nav items for custom exercises. Adding them later should reuse the same ownership helpers rather than re-deriving the checks.
