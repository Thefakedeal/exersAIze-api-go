# Equipment Implementation Plan

Plan for the exercise **equipment** catalog: a permission-gated dashboard CRUD plus one public read-only API endpoint. Equipment is what an exercise can use (free weights, machines, accessories); it is the first building block of the exercise module and must land before `docs/exercises-implementation-plan.md`.

Source requirements: `migrate_docs/features/exercise-management.md` (the `equipment` catalog), reworked here as a first-class `equipment` resource with its own dashboard CRUD and API. The module was briefly named `machines`; it standardises on `equipment` everywhere — table, model, permissions, routes, and API — which also matches the vocabulary in `migrate_docs`.

## Scope

In scope:

- `equipment` migration, `models.Equipment`, the `EquipmentCategory` enum, and a seeded catalog.
- `equipment.view` / `equipment.create` / `equipment.update` / `equipment.delete` permissions.
- Dashboard CRUD pages under `/dashboard/equipment`.
- Public `GET /api/equipment` returning every item.
- Feature tests.

Out of scope:

- The `exercises` table, the `equipment_exercise` pivot, and every exercise field (plan 2).
- Custom exercises (plan 3).
- Any equipment write endpoint — the API is read-only by design.

## Endpoints and pages

| Method | Path | Handler | Gate |
| --- | --- | --- | --- |
| `GET` | `/dashboard/equipment` | `equipment.Index` | `equipment.view` |
| `GET` | `/dashboard/equipment/create` | `equipment.Create` | `equipment.create` |
| `POST` | `/dashboard/equipment` | `equipment.Store` | `equipment.create` |
| `GET` | `/dashboard/equipment/{equipment}/edit` | `equipment.Edit` | `equipment.update` |
| `PUT` | `/dashboard/equipment/{equipment}` | `equipment.Update` | `equipment.update` |
| `DELETE` | `/dashboard/equipment/{equipment}` | `equipment.Destroy` | `equipment.delete` |
| `GET` | `/api/equipment` | `equipmentapi.Index` | none (public) |

Named routes follow the existing convention: `equipment.index`, `equipment.create`, `equipment.store`, `equipment.edit`, `equipment.update`, `equipment.destroy`.

## Response contract

`GET /api/equipment` → `200 OK`, ordered by `name`, all rows in one array (no pagination):

```json
{
  "data": [
    { "id": 1, "name": "Treadmill", "category": "machines", "description": "Motorized running and walking machine with adjustable speed and incline.", "created_at": "2026-12-16T10:00:00.000000Z", "updated_at": "2026-12-16T10:00:00.000000Z" }
  ]
}
```

Dashboard writes reuse the standard Inertia flow: `422` field errors on invalid input, `web.RedirectRoute("equipment.index")` plus a flash toast on success, `404` for an unknown `{equipment}`.

## Technical approach

### Schema

The `equipment` table, created by `database/migrations/0001_01_01_000004_create_machines_table.go` and renamed in place by `0001_01_01_000006_rename_machines_table_to_equipment.go`:

- `id` — big increments (the item is referenced by integer ID from the exercise pivot).
- `name` — string, **unique**. The catalog is a flat name list; uniqueness is enforced by the database and surfaced as a field error.
- `category` — string, added by `0001_01_01_000005_add_category_to_machines_table.go` with a `machines` default so existing rows backfill. One of `free_weights`, `machines`, `accessories`.
- `description` — nullable text, optional helper text for the dashboard.
- `created_at`, `updated_at`.

`0001_01_01_000007_rename_machines_permissions.go` renames the legacy `machines.*` permission rows to `equipment.*` (skipped on a fresh database, where the permission tables do not exist yet and the seeder creates the current names itself).

### Model

`models/equipment.go`:

```go
type Equipment struct {
	ID          int64           `json:"id"`
	Name        string          `json:"name"`
	Category    EquipmentCategory `json:"category" db:",default"`
	Description *string         `json:"description"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

type EquipmentCategory string

const (
	EquipmentCategoryFreeWeights EquipmentCategory = "free_weights"
	EquipmentCategoryMachines    EquipmentCategory = "machines"
	EquipmentCategoryAccessories EquipmentCategory = "accessories"
)

func EquipmentCategories() []EquipmentCategory { /* all three */ }
```

Table name `equipment` is derived automatically (`Equipment` is uncountable, so it does not pluralise). No relationships yet — the `belongs_to_many` side is declared on `Exercise` in plan 2.

### Permissions

Add to the `access` constants and `Catalog()` in `access/access.go`:

```go
EquipmentView   = "equipment.view"
EquipmentCreate = "equipment.create"
EquipmentUpdate = "equipment.update"
EquipmentDelete = "equipment.delete"
```

`Catalog()` feeds `seeders.seedAccess` (which finds or creates each permission and syncs them onto the super-admin role) and `UIAbilities()` (which feeds the shared `can` prop). Both pick the new permissions up automatically — no other wiring.

### Handlers

New package `handlers/equipment` following `handlers/roles`:

- `Index` — list every item ordered by `name`, render `Equipment/Index`.
- `Create` / `Edit` — render the form; `Edit` resolves `model.FromRoute[models.Equipment](r, "equipment")`.
- `Store` — `r.Validate[equipmentForm]()`, create, flash, redirect.
- `Update` — resolve, validate ignoring the current ID on `name`, update, flash, redirect.
- `Destroy` — resolve, delete, flash, redirect.

Shared form:

```go
type equipmentForm struct {
	Name        string                   `json:"name"`
	Category    models.EquipmentCategory `json:"category"`
	Description *string                  `json:"description"`
	equipment   models.Equipment
}

func (f *equipmentForm) Rules() validation.Rules {
	nameRules := []validation.Rule{rule.Required, rule.Max(255)}
	if f.equipment.ID != 0 {
		nameRules = append(nameRules, rule.Unique("equipment", "name").Ignore(f.equipment.ID))
	} else {
		nameRules = append(nameRules, model.Unique[models.Equipment]())
	}

	return validation.For(f,
		rule.Field(&f.Name, nameRules...),
		rule.Field(&f.Category, rule.Required, rule.In(models.EquipmentCategories()...)),
		rule.Field(&f.Description, rule.Max(1000)),
	)
}
```

`Update` builds the form with the loaded item (`equipmentForm{equipment: equipment}`) and calls `r.ValidateInto(&form)`, so `Rules()` swaps `model.Unique` for `rule.Unique(...).Ignore(id)`; both `Store` and `Update` map `db.IsUniqueViolation(err)` onto the `name` field error, matching `handlers/roles`.

### Routes

In `routes/web.go`, inside the existing authenticated group, following the `roles` / `permissions` blocks:

```go
equipmentGate := access.Gate()
equipmentRoutes := route.Prefix("/dashboard/equipment")
equipmentRoutes.Get("", equipment.Index).Name("equipment.index").Middleware(equipmentGate.Permissions(permission.Name(access.EquipmentView)))
equipmentRoutes.Get("/create", equipment.Create).Name("equipment.create").Middleware(equipmentGate.Permissions(permission.Name(access.EquipmentCreate)))
equipmentRoutes.Post("", equipment.Store).Name("equipment.store").Middleware(equipmentGate.Permissions(permission.Name(access.EquipmentCreate)))
equipmentRoutes.Get("/{equipment}/edit", equipment.Edit).Name("equipment.edit").Middleware(equipmentGate.Permissions(permission.Name(access.EquipmentUpdate)))
equipmentRoutes.Put("/{equipment}", equipment.Update).Name("equipment.update").Middleware(equipmentGate.Permissions(permission.Name(access.EquipmentUpdate)))
equipmentRoutes.Delete("/{equipment}", equipment.Destroy).Name("equipment.destroy").Middleware(equipmentGate.Permissions(permission.Name(access.EquipmentDelete)))
```

### API

`routes/api.go` gets a public route outside the `auth.Via` group:

```go
route.Get("/equipment", equipmentapi.Index)
```

The API handler lives in its own package (`handlers/equipmentapi`) rather than adding a JSON action to the Inertia `handlers/equipment` package: the two have different response shapes, and plan 2 follows the same split (`handlers/exercises` / `handlers/exercisesapi`).

The handler returns `web.JSON(struct{ Data []models.Equipment }{Data: equipment})`.

### Seeder

`database/seeders/equipment.go` embeds `database/seeders/equipment.json` (`//go:embed`) and `seedEquipment(ctx)` `FirstOrCreate`s each entry by `name` (idempotent), writing its `category` and `description`. An entry whose category is not one of the three supported values fails the seed instead of inserting a bad row. Registered as `{Name: "equipment", ...}` in `seeders.All` and called from `database` after `access`, mirroring `laravel.CallSeeder(ctx, "access")`.

The JSON catalog holds the full list — each entry is `{ "name", "category", "description" }` (88 items: free weights, machines, and accessories).

### Frontend

- `resources/js/pages/Equipment/Index.tsx` — table (name, category badge, description, updated), an "Add equipment" link gated by `can['equipment.create']`, Edit gated by `can['equipment.update']`, delete via the existing `ConfirmDeleteButton` gated by `can['equipment.delete']`.
- `resources/js/pages/Equipment/Create.tsx` and `Edit.tsx` — shared field markup with a category `<select>`, inline `422` errors per the existing pages.
- `resources/js/pages/Equipment/categories.ts` — the category labels and select options shared by the three pages.
- `resources/js/types/index.ts` — `EquipmentCategory` union type, `EquipmentSummary { id, name, category, description, updated_at }`, and an `EquipmentPageProps` prop type.
- `resources/js/layouts/DashboardLayout.tsx` — nav item gated by `can['equipment.view']`, plus the "Manage equipment" card on `pages/Dashboard.tsx`.

## Implementation tasks in order

1. **Migrations** — add `create_machines_table`, `add_category_to_machines_table`, `rename_machines_table_to_equipment`, and `rename_machines_permissions`, registered in `migrations.All`.
2. **Model** — add `models/equipment.go` with the `EquipmentCategory` enum.
3. **Permissions** — add the four constants and append them to `access.Catalog()`.
4. **Seeder** — add `database/seeders/equipment.go` + `equipment.json`, wire it into `seeders.All` and `database`.
5. **Handlers** — add `handlers/equipment` with the six actions and the shared form.
6. **Web routes** — wire the six gated routes in `routes/web.go`.
7. **API** — add the public `GET /api/equipment` route and handler.
8. **Frontend** — add the three pages, the category options, the shared types, and the nav link.
9. **Tests** — add `tests/feature/equipment_test.go`.
10. **Verify** — run migrations, `go test ./...`, `go vet ./...`, `gofmt -w .`, `npm run types:check`, `npm run check`, `npm run build`.

Tasks 1–4 are prerequisites for 5–8; 5–8 can proceed in parallel.

## Tests

`tests/feature/equipment_test.go` using `tests.New(t)`, modelled on the existing `tests/feature/access_test.go` (which already builds a role with a subset of permissions):

- `GET /dashboard/equipment` renders for a user with `equipment.view`; a role-less authenticated user gets `403`, and a guest is redirected to `/login`.
- Each write route enforces its own permission: a view-only user gets `403` on create, update, and delete.
- Store creates an item; a duplicate name returns `422` on `name`; an unsupported `category` returns `422` on `category`.
- Update renames an item and changes its category; a duplicate name or invalid category returns `422`; an unknown ID returns `404`.
- Destroy deletes the item; a second delete returns `404`.
- `GET /api/equipment` returns `200` with `data`, ordered by `name`, without a bearer token.
- The seeded catalog is idempotent (running the seeder twice does not duplicate rows) and every `equipment.json` entry lands with its category and description.
- The dashboard nav ability is hidden without `equipment.view`.

## Acceptance criteria

- A super-admin can create, read, update, and delete equipment from the dashboard.
- A user granted only `equipment.view` sees the list but no create/edit/delete controls, and every write route rejects them server-side.
- A role-less user and a guest cannot reach any `/dashboard/equipment` page.
- Duplicate names and unsupported categories are rejected with a field-level error and cannot be inserted.
- `GET /api/equipment` returns the whole catalog as JSON with no authentication.
- No exercise or custom-exercise behaviour changes.

## Risks and notes

- **Public read endpoint:** the equipment list is intentionally unauthenticated, matching the public exercise API. Confirm the catalog is not considered internal data before shipping.
- **`description` column:** not present on the original `equipment` table. It is cheap and useful for the dashboard, but drop it if the catalog should stay name-only.
- **Deletion and the pivot:** plan 2's `equipment_exercise` table must cascade on `equipment_id`, so deleting an item removes it from every exercise. Decide at that point whether deleting an item referenced by an exercise should be blocked instead.
- **Naming:** the module standardises on `equipment` across table, model, permissions, routes, and API, matching `migrate_docs/API.md` and `migrate_docs/ARCHITECTURE.md`; the legacy `machines.*` rows are renamed by migration, so no stale permission names remain. Update `migrate_docs` only if its wording differs in other ways when the module ships.
- **Catalog source of truth:** `database/seeders/equipment.json` is the catalog; the seeder inserts but never updates existing rows, so editing a description there does not rewrite a row that already exists.
