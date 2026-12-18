# Equipment

The exercise **equipment** catalog: a permission-gated dashboard CRUD plus one public read-only API endpoint. Built from [`equipment-implementation-plan.md`](equipment-implementation-plan.md). Equipment is what an exercise can use — free weights, machines, or accessories — and is the first building block of the exercise module (plans 2 and 3).

The module was first built as `machines` and then renamed to `equipment` across table, model, permissions, routes, API, pages, and tests, matching the vocabulary in `migrate_docs`.

## Quick start

```sh
go run . migrate      # includes the table and permission renames
go run . db:seed      # access (permissions) + equipment (catalog)
```

Log in at `/dashboard` with the `SEED_USER_*` account (the super-user) and open **Equipment** in the nav.

## Endpoints

| Method | Path | Handler | Gate |
|---|---|---|---|
| `GET` | `/dashboard/equipment` | `equipment.Index` | `equipment.view` |
| `GET` | `/dashboard/equipment/create` | `equipment.Create` | `equipment.create` |
| `POST` | `/dashboard/equipment` | `equipment.Store` | `equipment.create` |
| `GET` | `/dashboard/equipment/{equipment}/edit` | `equipment.Edit` | `equipment.update` |
| `PUT` | `/dashboard/equipment/{equipment}` | `equipment.Update` | `equipment.update` |
| `DELETE` | `/dashboard/equipment/{equipment}` | `equipment.Destroy` | `equipment.delete` |
| `GET` | `/api/equipment` | `equipmentapi.Index` | none (public) |

Named routes: `equipment.index`, `equipment.create`, `equipment.store`, `equipment.edit`, `equipment.update`, `equipment.destroy`. Guests are redirected to `/login`; authenticated users without the permission get `403`.

### Dashboard form fields

| Field | Required | Rules |
|---|---|---|
| `name` | Yes | Max 255, unique across the catalog |
| `category` | Yes | One of `free_weights`, `machines`, `accessories` |
| `description` | No | Max 1000 |

Invalid input returns `422` field errors (a browser redirects back with the errors and old input); a duplicate name also maps a database unique-violation race onto the `name` error with the message "That name is already in use." An unknown `{equipment}` id returns `404`. Successful writes flash a toast ("Equipment added." / "Equipment updated." / "Equipment deleted.") and redirect to `equipment.index`.

### API contract

`GET /api/equipment` returns every row ordered by `name` in one array — no pagination, no authentication:

```json
{
  "data": [
    { "id": 1, "name": "Treadmill", "category": "machines", "description": "Motorized running and walking machine with adjustable speed and incline.", "created_at": "2026-12-16T10:00:00.000000Z", "updated_at": "2026-12-16T10:00:00.000000Z" }
  ]
}
```

`description` is `null` when empty. There are no equipment write endpoints — the API is read-only by design.

## Schema

The `equipment` table (the model name maps to `equipment` because the noun is uncountable):

| Column | Type | Notes |
|---|---|---|
| `id` | big increments primary key | Referenced by integer ID from plan 2's pivot |
| `name` | string, unique | Database-enforced; surfaced as a `name` field error |
| `category` | string, default `machines` | `free_weights`, `machines`, or `accessories` |
| `description` | nullable text | Optional dashboard helper text |
| `created_at`, `updated_at` | timestamps | |

Migration history (the rename was added after the original table had already run on the dev database, so migrations stay forward-only):

| Migration | Change |
|---|---|
| `0001_01_01_000004_create_machines_table` | Original table (historical `machines` name) |
| `0001_01_01_000005_add_category_to_machines_table` | Adds `category` with default `machines`, backfilling existing rows |
| `0001_01_01_000006_rename_machines_table_to_equipment` | Renames the table, preserving data |
| `0001_01_01_000007_rename_machines_permissions` | Renames legacy `machines.*` permission rows to `equipment.*`; skips when the permission tables do not exist yet (fresh database) |

## Model and categories

`models/equipment.go` defines `Equipment` and the `EquipmentCategory` string enum (`EquipmentCategoryFreeWeights`, `EquipmentCategoryMachines`, `EquipmentCategoryAccessories`), with `EquipmentCategories()` as the single list validation reads (`rule.In(models.EquipmentCategories()...)`).

The category **value** `machines` is unrelated to the old module name and is unchanged — the three values are `free_weights`, `machines`, and `accessories`.

## Permissions

Constants in `access/access.go`: `EquipmentView`, `EquipmentCreate`, `EquipmentUpdate`, `EquipmentDelete` → `equipment.view`, `equipment.create`, `equipment.update`, `equipment.delete`.

They ride the existing machinery: `access.Catalog()` feeds the permission seeder (find-or-create plus super-admin sync) and `UIAbilities()`, so the shared `can` prop and every `can['equipment.*']` check pick them up with no other wiring. Routes gate with `access.Gate().Permissions(permission.Name(...))`.

## Code map

| File | Responsibility |
|---|---|
| `database/migrations/0001_01_01_000004_create_machines_table.go` … `0001_01_01_000007_rename_machines_permissions.go` | Schema and renames (see above), registered in `database/migrations/migrations.go` |
| `models/equipment.go` | `models.Equipment` and the category enum |
| `handlers/equipment/equipment.go` | `Index`, `Create`, `Store`, `Edit`, `Update`, `Destroy`, the shared `equipmentForm`, and `pageProps` |
| `handlers/equipmentapi/equipmentapi.go` | Public JSON `Index` |
| `routes/web.go` | The six gated dashboard routes |
| `routes/api.go` | The public `GET /api/equipment` route |
| `database/seeders/equipment.go` | `seedEquipment` (embeds the JSON catalog) |
| `database/seeders/equipment.json` | The catalog — 88 entries: 11 `free_weights`, 47 `machines`, 30 `accessories` |
| `tests/feature/equipment_test.go` | Feature tests |

### Validation details

- One shared `equipmentForm` serves Store and Update. It carries an unexported `equipment` field; Update loads the route model into it and calls `r.ValidateInto(&form)`, so `Rules()` can swap `model.Unique[models.Equipment]()` for `rule.Unique("equipment", "name").Ignore(id)` and skip the item's own row.
- `Store` and `Update` translate `db.IsUniqueViolation(err)` into the same `name` field error, closing the check/insert race.

## Seeder

`database/seeders/equipment.go` embeds `equipment.json` (`//go:embed`) and `FirstOrCreate`s every entry by `name`, writing its `category` and `description`. Running it twice creates nothing new, and an entry with an unsupported category fails the seed instead of inserting a bad row.

Registered as `{Name: "equipment"}` in `seeders.All`; the `database` seeder calls `access` then `equipment` before creating the `SEED_USER_*` account. Run just this catalog with `go run . db:seed equipment`.

The seeder inserts but never updates: editing a description in `equipment.json` does not rewrite a row that already exists (delete the row first, or the change only lands on fresh databases).

## Frontend

- `resources/js/pages/Equipment/Index.tsx` — table of name, category badge, description, and updated date; "Add equipment" (`can['equipment.create']`), Edit (`can['equipment.update']`), and `ConfirmDeleteButton` (`can['equipment.delete']`).
- `resources/js/pages/Equipment/Create.tsx` and `Edit.tsx` — name input, category `<select>`, description textarea, inline `422` errors per field.
- `resources/js/pages/Equipment/categories.ts` — category labels and select options shared by the three pages.
- `resources/js/types/index.ts` — `EquipmentCategory` union, `EquipmentSummary`, `EquipmentPageProps`.
- `resources/js/layouts/DashboardLayout.tsx` — "Equipment" nav link gated by `can['equipment.view']`; `resources/js/pages/Dashboard.tsx` links it from an "Equipment" card with the same gate.

Server-side middleware remains the real gate — hiding buttons is presentation only.

## Testing

`tests/feature/equipment_test.go` covers:

- Guests redirected to `/login`; a role-less user gets `403` on every route; a view-only user sees the index but is rejected (`403`) on create, update, and delete.
- Store creates an item; duplicate names and unsupported categories return `422` on the right field; exactly one row is inserted.
- Update renames and re-categorises; a duplicate name or invalid category returns `422`; an unknown id returns `404`.
- Destroy deletes the row; a second delete returns `404`.
- `GET /api/equipment` returns `200` with `data` in the database's name order, without a token, and matches the JSON catalog's size.
- The seeder is idempotent, and every `equipment.json` entry lands with its category and description.
- The dashboard shares `equipment.view` only when granted — the nav gate.

```sh
go test ./tests/feature -count=1
```

## Verification

```sh
go test ./...                  # full suite passes
go vet ./...                   # clean
gofmt -l .                     # clean
npm run types:check            # clean
npm run build                  # Equipment pages in the Vite manifest
go run . migrate               # 0006 + 0007 applied on the dev database
go run . db:seed access        # super-admin re-synced with the renamed permissions
go run . db:seed equipment     # catalog loads (88 rows, matches equipment.json)
go run . route:list            # six dashboard routes + GET /api/equipment
```

`npm run check` reports all files correctly formatted; its lint stage cannot start on this machine because the bundled `tsgolint` binary requires a newer glibc (a pre-existing environment issue, unrelated to this module).

## Notes

- **Naming:** the module standardises on `equipment` everywhere; migration `000007` renames the legacy `machines.*` permission rows, so no stale names remain. The `machines` category value is unrelated and unchanged.
- **Public endpoint:** `GET /api/equipment` is intentionally unauthenticated, matching the public exercise API. Confirm the catalog is not considered internal data before shipping.
- **Deletion and the pivot:** plan 2's `equipment_exercise` table must cascade on `equipment_id` so deleting an item removes it from every exercise; decide at that point whether deleting an item referenced by an exercise should be blocked instead.
- **Catalog source of truth:** `database/seeders/equipment.json`; the seeder inserts but never updates existing rows.
- **migrate_docs:** naming now matches `migrate_docs`' `equipment` table and `equipment_exercise` pivot; update `migrate_docs/API.md` and `migrate_docs/ARCHITECTURE.md` only where the wording differs in other ways when the module ships.
- **Out of scope:** the `exercises` table, the pivot, custom exercises (plans 2 and 3), and any equipment write endpoint.
