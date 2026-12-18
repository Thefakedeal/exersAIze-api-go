# Roles & Permissions (RBAC)

Role-based access control built on [`github.com/spatie/laravel-permission-go`](https://github.com/spatie/laravel-permission-go) v0.1.3. Roles group permissions; users receive permissions through their roles; every admin screen is gated by a permission.

## Quick start

```sh
go run . migrate:fresh --seed   # rebuild the database and seed permissions, roles, and the super-user
npm run dev                     # or: go run . (requires Vite for the frontend)
```

Log in with the `SEED_USER_*` credentials from `.env` (defaults: `test@example.com` / `password`). That account is the **super-user** and can reach every management screen.

## Concepts

| Concept | Meaning |
|---|---|
| **Permission** | A specific ability the app checks for, such as `roles.view`. |
| **Role** | A named group of permissions, assigned to users. |
| **Guard** | `web` is the only guard. Teams, wildcards, and package events are disabled. |
| **Super-admin** | The `super-admin` role. Any user holding it passes **every** permission check, including permissions created after it was seeded. |

## Permission catalog

All permission names live as constants in `access/access.go`.

| Constant | Name | Gates |
|---|---|---|
| `RolesView` | `roles.view` | GET `/dashboard/roles` |
| `RolesCreate` | `roles.create` | GET create, POST store |
| `RolesUpdate` | `roles.update` | GET edit, PUT update |
| `RolesDelete` | `roles.delete` | DELETE |
| `PermissionsView` | `permissions.view` | GET `/dashboard/permissions` |
| `PermissionsCreate` | `permissions.create` | GET create, POST store |
| `PermissionsUpdate` | `permissions.update` | GET edit, PUT update |
| `PermissionsDelete` | `permissions.delete` | DELETE |
| `UsersView` | `users.view` | GET `/dashboard/users` |
| `UsersUpdate` | `users.update` | GET edit, PUT update (assign roles) |
| `EquipmentView` | `equipment.view` | GET `/dashboard/equipment` |
| `EquipmentCreate` | `equipment.create` | GET create, POST store |
| `EquipmentUpdate` | `equipment.update` | GET edit, PUT update |
| `EquipmentDelete` | `equipment.delete` | DELETE |

The seeders create all fourteen. `access.Catalog()` is the single source of truth — the seeder, the `can` map, and the UI abilities all read from it. See [Equipment](equipment.md) for the equipment module.

## Super-admin

`access.Configure` registers a `permission.Config.Before` hook that runs on every `permission.Can` check:

- If the subject holds the `super-admin` role, the hook returns `handled=true, allowed=true` — every permission passes, even ones that don't exist as rows yet.
- Otherwise it returns `handled=false` and normal role/direct grants are checked.

The hook calls `HasRole` (which does not re-enter the hook), so it can never recurse. `permission.HasPermissionTo` deliberately bypasses the hook — use it when you need to inspect stored grants rather than authorization.

### Reserved role

The name `super-admin` is reserved: `access.IsReservedRole` rejects it (case-insensitively) on role create and update, and the seeded role itself cannot be edited or deleted through the handlers (`web.Abort(403)`). Without these guards, any user with `roles.create` could create a role named `super-admin` and escalate.

## Backend architecture

### `access` package

- Constants for the catalog and the super-admin role name.
- `Configure(*permission.Config)` — installs the `Before` hook and a custom `Migrate` (see [schema note](#schema-note)).
- `Gate()` — builds `permission.Authorization` middleware whose resolver turns the session user (`models.CurrentUser`) into a `permission.Subject`.
- `Abilities(ctx, user)` — resolves the `can` map via `permission.Can` (so the super-admin hook applies).
- `ShareAbilities` — route middleware that shares the `can` map to every dashboard page as a shared Inertia prop.

### Actions (`actions/access.go`)

Thin, transactional domain operations used by handlers:

- `CreateRole` / `UpdateRole` / `DeleteRole` — create runs inside `db.Transaction` so the role and its synced permissions are all-or-nothing.
- `CreatePermission` / `UpdatePermission` / `DeletePermission`.
- `SyncRolePermissions` and `SyncUserRoles` — both de-duplicate IDs before syncing.

### Handlers

| Package | Actions |
|---|---|
| `handlers/roles` | `Index`, `Create`, `Store`, `Edit`, `Update`, `Destroy` |
| `handlers/permissions` | `Index`, `Create`, `Store`, `Edit`, `Update`, `Destroy` |
| `handlers/users` | `Index`, `Edit`, `Update` (role assignment only) |

Validation details:

- Names are required, max 191 characters (matching the package schema), and unique per guard. Duplicate names return a `web.Invalid` field error rather than a 500.
- `PermissionIDs` / `RoleIDs` are validated against the actual `web` rows in the handler so every error lands under a single key (`permission_ids` / `role_ids`).

### Routes

All routes live in `routes/web.go` inside one authenticated group that runs `auth.Authenticate` and `access.ShareAbilities`:

```
GET    /dashboard                        dashboard
POST   /logout                           logout
GET    /dashboard/roles                  roles.index        roles.view
GET    /dashboard/roles/create           roles.create       roles.create
POST   /dashboard/roles                  roles.store        roles.create
GET    /dashboard/roles/{role}/edit      roles.edit         roles.update
PUT    /dashboard/roles/{role}           roles.update       roles.update
DELETE /dashboard/roles/{role}           roles.destroy      roles.delete
GET    /dashboard/permissions            permissions.index  permissions.view
GET    /dashboard/permissions/create     permissions.create permissions.create
POST   /dashboard/permissions            permissions.store  permissions.create
GET    /dashboard/permissions/{permission}/edit  permissions.edit    permissions.update
PUT    /dashboard/permissions/{permission}       permissions.update  permissions.update
DELETE /dashboard/permissions/{permission}       permissions.destroy permissions.delete
GET    /dashboard/users                  users.index        users.view
GET    /dashboard/users/{user}/edit      users.edit         users.update
PUT    /dashboard/users/{user}           users.update       users.update
```

Guests are redirected to login by `auth.Authenticate`; authenticated users without the permission receive `403`. The package's permission middleware calls `Can`, so the super-admin hook applies to routes too.

### Seeders

`database/seeders/access.go` seeds the catalog and the super-admin role idempotently (`FindOrCreate…` + `SyncRolePermissions`). It syncs **all** current `web` permissions to the role — not just the catalog — so permissions created later at runtime are granted on the next seed run. The hook covers them in the meantime.

`database/seeders/seeders.go` runs `access` and `equipment` before `database`; the `database` seeder calls both (so `db:seed database` works standalone) and assigns `super-admin` to the `SEED_USER_*` account. `AssignRole` is idempotent.

## Frontend

- `resources/js/layouts/DashboardLayout.tsx` — shared header: gated nav links (Dashboard / Roles / Permissions / Users / Equipment), sign-out, and the flash toast (`usePage().flash.toast`).
- `resources/js/types/index.ts` — `SharedPageProps` includes `can: Record<string, boolean>`. Access dotted keys with bracket notation: `can['roles.view']`.
- `resources/js/components/` — `ConfirmDeleteButton` (confirm + `router.delete`), `PermissionChecklist` and `RoleChecklist` (checkbox lists), `RoleForm` (`useForm` with `name` and `permission_ids`).
- Pages under `resources/js/pages/{Roles,Permissions,Users}/` — each page declares the shared props plus its own data.
- The super-admin role renders with a "System" badge and no edit/delete controls on the roles index.

Server-side middleware remains the real gate — hiding buttons is presentation only.

## Guardrails

1. `super-admin` is reserved and the seeded role is locked (no edit/delete via handlers).
2. Only a super-admin can grant or revoke the `super-admin` role on the users screen; the role is hidden from the assignable list otherwise and the rule is enforced in the handler.
3. Nobody can edit their own roles (prevents self-lockout).
4. Deleting a role or permission cascades through the package's foreign keys, so users lose access immediately. Delete confirmations warn about this.

## Testing

`tests/feature/access_test.go` covers:

- Guests redirected from all admin pages.
- 403 without the right permission; 200 with it.
- Role and permission CRUD end-to-end (create with permissions, rename + re-sync, delete).
- Duplicate names, reserved names, and the locked super-admin role.
- Super-admin bypass (`permission.Can` is `true` for a permission that doesn't exist).
- User role assignment, including sync-removes-roles.
- Non-super-admin cannot grant `super-admin`; nobody edits their own roles.
- Seeder idempotency and permission-deletion cascade.

`tests/feature/auth_test.go` includes `TestTheDashboardSharesTheCanMap`, a regression test that the dashboard receives the shared `can` prop.

```sh
go test ./tests/feature -count=1
```

## Schema note

The package's auto-generated migration names the subject index
`model_has_permissions_model_type_model_id_guard_name_team_id_index`, which exceeds MySQL's 64-character identifier limit. `access.Configure` therefore supplies a custom `permission.Config.Migrate` (`access/access.go`) that creates the identical tables but names the subject index `<table>_subject_index`. Do not add your own migration for these tables — the package registers `2026_12_02_000000_create_permission_tables` through `Options.Packages`.

## Adding a new permission

1. Add the constant to `access/access.go` and include it in `Catalog()` (and `UIAbilities()`, which currently returns the catalog).
2. Gate the new route(s) with `access.Gate().Permissions(permission.Name(<constant>))`.
3. Add the check to the `can`-gated UI where appropriate.
4. Run `go run . db:seed` — `FindOrCreatePermission` creates the new permission and the super-admin role picks it up automatically.

Package docs: <https://spatie.be/docs/laravel-permission-go/v1>.
