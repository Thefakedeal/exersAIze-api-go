# Exercises Implementation Plan

Plan for the **system exercise** catalog: a permission-gated dashboard CRUD plus two public read-only API endpoints. The model follows `migrate_docs/features/exercise-management.md` and `migrate_docs/API.md`, with one addition — a `difficulty` field (`easy` | `medium` | `hard`) — and with the equipment catalog from `docs/equipment-implementation-plan.md`.

Depends on plan 1 (`docs/equipment-implementation-plan.md`): the `equipment` table, `models.Equipment`, and the seeded catalog must exist first.

## Scope

In scope:

- `exercises` and `equipment_exercise` migrations, `models.Exercise`, and the vocabulary enums.
- `exercises.view` / `exercises.create` / `exercises.update` / `exercises.delete` permissions.
- Dashboard CRUD pages under `/dashboard/exercises`.
- Public `GET /api/exercises` and `GET /api/exercises/{exercise}`.
- Factories and seeders for exercises.
- Feature tests.

Out of scope:

- `user_id`, custom exercises, ownership, and the `is_custom` flag (plan 3).
- Routines, likes, and any other exercise consumer.
- API write endpoints — the system exercise API stays read-only.

## Endpoints and pages

| Method | Path | Handler | Gate |
| --- | --- | --- | --- |
| `GET` | `/dashboard/exercises` | `exercises.Index` | `exercises.view` |
| `GET` | `/dashboard/exercises/create` | `exercises.Create` | `exercises.create` |
| `POST` | `/dashboard/exercises` | `exercises.Store` | `exercises.create` |
| `GET` | `/dashboard/exercises/{exercise}` | `exercises.Show` | `exercises.view` |
| `GET` | `/dashboard/exercises/{exercise}/edit` | `exercises.Edit` | `exercises.update` |
| `PUT` | `/dashboard/exercises/{exercise}` | `exercises.Update` | `exercises.update` |
| `DELETE` | `/dashboard/exercises/{exercise}` | `exercises.Destroy` | `exercises.delete` |
| `GET` | `/api/exercises` | `exercisesapi.Index` | none (public) |
| `GET` | `/api/exercises/{exercise}` | `exercisesapi.Show` | none (public) |

Named routes: `exercises.index`, `exercises.create`, `exercises.store`, `exercises.show`, `exercises.edit`, `exercises.update`, `exercises.destroy`.

## Response contract

### Exercise resource

```json
{
  "uuid": "0199b1e2-4a10-7c33-9a5e-2f8a4e0c9c11",
  "name": "Bench Press",
  "description": "Barbell horizontal press on a flat bench.",
  "exercise_type": "weighted",
  "category": "strength",
  "difficulty": "medium",
  "track_options": ["reps"],
  "primary_muscle": "chest",
  "secondary_muscles": ["triceps", "shoulders"],
  "equipment": [
    { "id": 3, "name": "Olympic Barbell" },
    { "id": 8, "name": "Dumbbells" }
  ],
  "created_at": "2026-12-16T10:00:00.000000Z",
  "updated_at": "2026-12-16T10:00:00.000000Z"
}
```

`difficulty` is a new required field: `easy`, `medium`, or `hard`. `equipment` is an empty array when the exercise has none; omit the key when the relation is not eager loaded. `secondary_muscles` is stored in a nullable JSON column, so the resource maps a `NULL` to `[]` rather than `null`.

- `GET /api/exercises` → `200` with `{"data": [...]}`, ordered by `name`, all rows at once (pagination parameters are ignored).
- `GET /api/exercises/{exercise}` → `200` with a single resource under `data`, or `404` for an unknown UUID.
- No write endpoints are exposed; `POST`/`PUT`/`DELETE` on these paths fall through to the API router's `404`/`405` handling.

## Technical approach

### Vocabulary enums

Declared next to the model in `models/exercise.go`, as plain string types (see `database.md`, "Enums, UUIDs, and IP addresses"):

```go
type ExerciseType string

const (
	ExerciseTypeBodyweight ExerciseType = "bodyweight"
	ExerciseTypeWeighted   ExerciseType = "weighted"
	ExerciseTypeAssisted   ExerciseType = "assisted"
)

type ExerciseCategory string // cardio, stretching, strength
type ExerciseTrackOption string // reps, time, distance
type Muscle string // chest, back, traps, shoulders, biceps, triceps, forearms,
	// abs, obliques, lower_back, glutes, quads, hamstrings, calves, adductors, abductors
type Difficulty string

const (
	DifficultyEasy   Difficulty = "easy"
	DifficultyMedium Difficulty = "medium"
	DifficultyHard   Difficulty = "hard"
)
```

Give each type a `Label()` method (e.g. `DifficultyMedium.Label() == "Medium"`) for display, and an `All()` slice so the dashboard selects and the API validation can enumerate every supported value. `rule.In` accepts enum constants directly (`rule.In(DifficultyEasy, DifficultyMedium, DifficultyHard)`), and spreading an `All()` slice works too: `rule.In(difficulties()...)`.

### Schema

`database/migrations/0001_01_01_000008_create_exercises_table.go`:

- `id` — `table.UUID("id").Primary()`. Using the UUID as the identity means `model.FromRoute` resolves `{exercise}` straight from the route parameter (the `uuid.UUID` key implements `encoding.TextUnmarshaler`), and the API never exposes a sequential ID. This replaces migrate_docs' integer `id` plus backfilled secondary `uuid` column.
- `name` — string, **unique**. With no `user_id` yet, every row is system content, so the database enforces uniqueness directly; plan 3 replaces this index with the per-owner composite one.
- `description` — nullable text.
- `exercise_type` — string, indexed.
- `category` — string.
- `difficulty` — string, indexed.
- `track_options` — `table.JSON("track_options")`.
- `primary_muscle` — string.
- `secondary_muscles` — nullable JSON.
- `created_at`, `updated_at`.

`database/migrations/0001_01_01_000009_create_equipment_exercise_table.go`:

```go
table.ForeignUUID("exercise_id").References("exercises", "id").CascadeOnDelete()
table.ForeignID("equipment_id").References("equipment", "id").CascadeOnDelete()
table.Unique("exercise_id", "equipment_id")
```

Both migrations are registered in `migrations.All` in order.

### Model

`models/exercise.go`:

```go
type Exercise struct {
	ID               uuid.UUID           `json:"id"`
	Name             string              `json:"name"`
	Description      *string             `json:"description"`
	ExerciseType     ExerciseType        `json:"exercise_type"`
	Category         ExerciseCategory    `json:"category"`
	Difficulty       Difficulty          `json:"difficulty"`
	TrackOptions     db.JSON[[]string]   `json:"track_options"`
	PrimaryMuscle    Muscle              `json:"primary_muscle"`
	SecondaryMuscles *db.JSON[[]string]  `json:"secondary_muscles"`
	Equipment        []Equipment          `json:"equipment,omitzero" model:"belongs_to_many"`
	CreatedAt        time.Time           `json:"created_at"`
	UpdatedAt        time.Time           `json:"updated_at"`
}
```

- The zero `uuid.UUID` key is filled with a time-ordered v7 UUID on create.
- `TrackOptions` and `SecondaryMuscles` use `db.JSON` so the column stores an array and the field serialises as a plain JSON array. `SecondaryMuscles` is a pointer because the column is nullable.
- The `belongs_to_many` tag derives the `equipment_exercise` table and `exercise_id` / `equipment_id` columns by convention (the two model names in alphabetical order) — no options needed.
- Add `Label()` helpers used by the dashboard, and a `Difficulty` label for the index badge.

`models/equipment.go` gains the inverse side:

```go
Exercises []Exercise `json:"exercises,omitzero" model:"belongs_to_many"`
```

### Permissions

Add to `access/access.go` and `Catalog()`:

```go
ExercisesView   = "exercises.view"
ExercisesCreate = "exercises.create"
ExercisesUpdate = "exercises.update"
ExercisesDelete = "exercises.delete"
```

Same automatic propagation as plan 1 (seeder + shared `can` prop).

### Handlers

New package `handlers/exercises`, following `handlers/roles` but with the extra list filters and the read-only `Show` page.

**Index** — search by name, filter by type and difficulty, paginate:

```go
exercises, err := model.Query[models.Exercise]().
	When(filters.Search != "", func(q *model.Builder[models.Exercise]) *model.Builder[models.Exercise] {
		return q.Where("name", "like", "%"+filters.Search+"%")
	}).
	When(filters.Type != "", func(q *model.Builder[models.Exercise]) *model.Builder[models.Exercise] {
		return q.Where("exercise_type", "=", filters.Type)
	}).
	When(filters.Difficulty != "", func(q *model.Builder[models.Exercise]) *model.Builder[models.Exercise] {
		return q.Where("difficulty", "=", filters.Difficulty)
	}).
	With("equipment").
	OrderBy("name").
	Paginate(r, r.Page(15))
```

Query parameters come from `r.QueryInto(&filters)`; call `.WithQueryString()` on the paginator so page links keep the active filters. Always pair the pagination with the deterministic `OrderBy("name")` (add `id` as a tie-breaker if names can collide across plans).

**Create / Edit** — render the form with every vocabulary option (`ExerciseType.All()`, `Difficulty.All()`, `Muscle.All()`, …) plus the equipment list from `model.Query[models.Equipment]().OrderBy("name")`. `Edit` resolves through `model.FromRoute[models.Exercise](r, "exercise")` and pre-selects the current `equipment` IDs.

**Store / Update** — one shared `exerciseForm`:

```go
type exerciseForm struct {
	Name             string   `json:"name"`
	Description      *string  `json:"description"`
	ExerciseType     string   `json:"exercise_type"`
	Category         string   `json:"category"`
	Difficulty       string   `json:"difficulty"`
	TrackOptions     []string `json:"track_options"`
	PrimaryMuscle    string   `json:"primary_muscle"`
	SecondaryMuscles []string `json:"secondary_muscles"`
	EquipmentIDs     []int64  `json:"equipment_ids"`
}

func (f *exerciseForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255), model.Unique[models.Exercise]()),
		rule.Field(&f.Description, rule.Max(1000)),
		rule.Field(&f.ExerciseType, rule.Required, rule.In(ExerciseTypes()...)),
		rule.Field(&f.Category, rule.Required, rule.In(ExerciseCategories()...)),
		rule.Field(&f.Difficulty, rule.Required, rule.In(Difficulties()...)),
		rule.Field(&f.TrackOptions, rule.Required, rule.Min(1), rule.Max(3), rule.Each(rule.Distinct, rule.In(TrackOptions()...))),
		rule.Field(&f.PrimaryMuscle, rule.Required, rule.In(Muscles()...)),
		rule.Field(&f.SecondaryMuscles, rule.Max(16), rule.Each(rule.Distinct, rule.In(Muscles()...))),
		rule.Field(&f.EquipmentIDs, rule.Max(50), rule.Each(rule.Distinct, model.Exists[models.Equipment]())),
	)
}
```

- `rule.Min(1)` and `rule.Max(n)` bound the **length** of a list; `rule.Each(...)` applies rules to every item. `rule.Distinct` must sit inside `Each` to reject duplicate values in the array.
- `rule.In(...)` inside `Each` rejects unsupported vocabulary values per item, and `model.Exists[models.Equipment]()` rejects unknown equipment IDs.
- `Update` replaces the unique rule with `rule.Unique("exercises", "name").Ignore(exercise.ID)` and maps `db.IsUniqueViolation(err)` onto the `name` field error.

Create and update both save the scalar fields first, then `model.Sync(r, &exercise, "equipment", form.EquipmentIDs)` to write the pivot rows. Wrap both writes in `db.Transaction(r, func(ctx context.Context) error { ... })` so a failed sync never leaves a half-saved exercise.

**Show** — read-only page rendering the resource, the vocabulary labels, and the equipment list.

**Destroy** — resolve, `model.Delete`, flash, redirect to `exercises.index`.

### Routes

In `routes/web.go`, inside the authenticated group, mirroring the `equipment` block from plan 1 with the seven routes above. The `Show` route sits behind `exercises.view`; the four write routes each use their own permission.

### API

`routes/api.go`, public (outside the `auth.Via` group):

```go
route.Get("/exercises", exercisesapi.Index)
route.Get("/exercises/{exercise}", exercisesapi.Show)
```

New package `handlers/exercisesapi`:

- `Index` — `model.Query[models.Exercise]().With("equipment").OrderBy("name").Get(r)`, mapped into resources, wrapped as `{"data": [...]}`.
- `Show` — `model.FromRoute[models.Exercise](r, "exercise")`, then `web.Fail(err)`, which turns the framework's `*db.NotFoundError` into a `404`.

A shared `exerciseResource(e models.Exercise)` struct (or small constructor) produces the documented shape for both handlers and is reused by plan 3's custom endpoints. It serialises `uuid` from `e.ID` — never a numeric ID — and exposes `equipment` only when the relation was eager loaded.

### Factories and seeders

- `database/factories/exercise.go` — a valid system exercise with a name, type, category, `medium` difficulty, one track option, a primary muscle, and optional equipment.
- `database/seeders/exercises.go` — a handful of representative exercises across types, categories, and all three difficulties, with equipment attached. Registered like the equipment seeder and called from `database`.

### Frontend

- `resources/js/pages/Exercises/Index.tsx` — search input, type select, difficulty select, paginated table (name, type, category, difficulty badge, equipment), permission-gated New/Edit/Delete, `ConfirmDeleteButton`. Render the paginator's `links` with Inertia `Link` components, keeping the active filters in the query string.
- `resources/js/pages/Exercises/Create.tsx` and `Edit.tsx` — one shared form component (`resources/js/components/ExerciseForm.tsx`) covering every field, with equipment checkboxes, distinct-value validation hints, and per-field `422` errors.
- `resources/js/pages/Exercises/Show.tsx` — read-only detail with humanised vocabulary labels.
- `resources/js/types/index.ts` — add `ExerciseSummary`, `ExerciseDetail`, `EquipmentSummary`, and a `Difficulty` union type.
- `resources/js/layouts/DashboardLayout.tsx` — nav item gated by `can['exercises.view']`.

## Implementation tasks in order

1. **Enums** — add the five vocabulary types with `Label()` and `All()` helpers in `models/exercise.go`.
2. **Migrations** — add `create_exercises_table` and `equipment_exercise`, register both in `migrations.All`.
3. **Models** — add `models.Exercise`; add the inverse `Exercises` relation to `models.Equipment`.
4. **Permissions** — add the four `exercises.*` constants to `access.Catalog()`.
5. **Factories and seeders** — add `database/factories/exercise.go` and `database/seeders/exercises.go`; wire into `seeders.All`.
6. **API resource and handlers** — add the shared resource plus `handlers/exercisesapi` with `Index` and `Show`; wire the two public routes.
7. **Web handlers** — add `handlers/exercises` with the seven actions and the shared form.
8. **Web routes** — wire the seven gated routes in `routes/web.go`.
9. **Frontend** — add the four pages, the shared form component, the types, and the nav link.
10. **Tests** — add `tests/feature/exercises_test.go` and `tests/feature/exercises_api_test.go`.
11. **Verify** — `go test ./...`, `go vet ./...`, `gofmt -w .`, `npm run types:check`, `npm run check`, `npm run build`, then update `migrate_docs/API.md`, `migrate_docs/ARCHITECTURE.md`, and `migrate_docs/CHANGELOG.md`.

Tasks 1–5 are prerequisites; 6–9 can proceed in parallel.

## Tests

`tests/feature/exercises_api_test.go`:

- `GET /api/exercises` returns `200` with `data`, ordered by `name`, without a bearer token; pagination parameters are ignored.
- Each item has `uuid`, `difficulty`, and `equipment`; no numeric `id` and no `user_id` are exposed.
- `GET /api/exercises/{exercise}` returns `200` for a known exercise and `404` for an unknown UUID.
- `POST`, `PUT`, and `DELETE` on `/api/exercises` and `/api/exercises/{exercise}` are not routed.

`tests/feature/exercises_test.go`:

- Per-route access for a super-admin, an `exercises.*`-granted user, a view-only user, a role-less user, and a guest.
- Search, type filter, and difficulty filter narrow the index; pagination keeps the filters in the query string.
- Create and edit persist every field including `difficulty` and the equipment pivot; `model.Sync` adds and removes equipment on update.
- Validation rejects an invalid `difficulty`, an invalid type/category/muscle/track option, empty `track_options`, duplicate values in an array, unknown equipment IDs, and a duplicate name.
- Delete removes the exercise and its pivot rows.
- The dashboard nav link is hidden without `exercises.view`.

Model behaviour, covered in the same file:

- A new exercise receives a unique v7 UUID.
- `Difficulty` round-trips through the database.
- The `equipment` relation syncs in both directions.

## Acceptance criteria

- A super-admin can create, view, edit, and delete system exercises from the dashboard, including `difficulty` and equipment attachments.
- A user with only `exercises.view` sees the index and show pages and no write controls; every write route rejects them server-side.
- `difficulty` accepts exactly `easy`, `medium`, and `hard` and rejects anything else with a field-level error.
- `GET /api/exercises` and `GET /api/exercises/{exercise}` return the documented shape with no authentication, and the API exposes no write routes.
- Validation rejects invalid vocabulary values, empty or duplicated arrays, unknown equipment IDs, and duplicate names.
- No custom-exercise behaviour exists yet; every exercise row is system content.

## Risks and notes

- **UUID primary key:** this differs from migrate_docs (integer `id` plus a secondary `uuid` column). It simplifies route binding and removes the backfill, but anything that later joins on exercise IDs — routines, likes — must use the UUID type from the start. Confirm no existing code assumes integer exercise keys (none does in this repo today).
- **`difficulty` default:** the plan makes it required with no database default, so every row carries an explicit value. If a default is wanted for future imports, add `db:",default"` and seed `medium`.
- **`equipment` naming:** plan 1 standardises on `equipment` across table, model, permissions, routes, and API, which matches migrate_docs' `equipment` array and `equipment_exercise` pivot, so no rename is needed there. Confirm `migrate_docs/API.md` and `migrate_docs/ARCHITECTURE.md` wording when this ships.
- **Name uniqueness:** enforced by the database while there is no `user_id`. Plan 3 must drop that index and move system uniqueness into the dashboard form validation — a known limitation carried over from migrate_docs.
- **Public read API:** unauthenticated by design, matching the documented contract.
