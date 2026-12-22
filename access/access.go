package access

import (
	"context"
	"strconv"
	"strings"

	permission "github.com/spatie/laravel-permission-go"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/schema"
	"go.laravel.com/web"

	"app/models"
)

const (
	Guard          = "web"
	SuperAdminRole = "super-admin"

	RolesView         = "roles.view"
	RolesCreate       = "roles.create"
	RolesUpdate       = "roles.update"
	RolesDelete       = "roles.delete"
	PermissionsView   = "permissions.view"
	PermissionsCreate = "permissions.create"
	PermissionsUpdate = "permissions.update"
	PermissionsDelete = "permissions.delete"
	UsersView         = "users.view"
	UsersUpdate       = "users.update"
	EquipmentView     = "equipment.view"
	EquipmentCreate   = "equipment.create"
	EquipmentUpdate   = "equipment.update"
	EquipmentDelete   = "equipment.delete"
	ExercisesView     = "exercises.view"
	ExercisesCreate   = "exercises.create"
	ExercisesUpdate   = "exercises.update"
	ExercisesDelete   = "exercises.delete"
	WorkoutsView      = "workouts.view"
	WorkoutsCreate    = "workouts.create"
	WorkoutsUpdate    = "workouts.update"
	WorkoutsDelete    = "workouts.delete"
)

func Catalog() []string {
	return []string{
		RolesView, RolesCreate, RolesUpdate, RolesDelete,
		PermissionsView, PermissionsCreate, PermissionsUpdate, PermissionsDelete,
		UsersView, UsersUpdate,
		EquipmentView, EquipmentCreate, EquipmentUpdate, EquipmentDelete,
		ExercisesView, ExercisesCreate, ExercisesUpdate, ExercisesDelete,
		WorkoutsView, WorkoutsCreate, WorkoutsUpdate, WorkoutsDelete,
	}
}

func UIAbilities() []string { return Catalog() }

func IsSuperAdmin(name string) bool { return name == SuperAdminRole }

func IsReservedRole(name string) bool {
	return strings.EqualFold(strings.TrimSpace(name), SuperAdminRole)
}

// Configure installs the super-admin rule. Super-admin checks bypass every
// permission, including permissions created after the role was seeded. It uses
// HasRole, which does not call the hook again, so it never recurses.
func Configure(c *permission.Config) {
	c.Migrate = migrate
	c.Before = func(ctx context.Context, subject permission.Subject, _ permission.Ref) (bool, bool, error) {
		if subject.Guard != Guard || subject.Type != model.MorphName[models.User]() {
			return false, false, nil
		}

		u, err := permission.From(ctx).User(subject)
		if err != nil {
			return false, false, err
		}

		ok, err := u.HasRole(ctx, permission.Name(SuperAdminRole))
		if err != nil {
			return false, false, err
		}

		// Only take over the check when the subject is a super-admin;
		// otherwise fall through to normal grants.
		if !ok {
			return false, false, nil
		}

		return true, true, nil
	}
}

func Gate() permission.Authorization[permission.Role, permission.Permission] {
	return permission.Authorize(func(r *web.Request) (*permission.Subject, error) {
		user := models.CurrentUser(r)
		if user == nil {
			return nil, nil
		}

		return &permission.Subject{
			Type:  model.MorphName[models.User](),
			ID:    strconv.FormatInt(user.ID, 10),
			Guard: Guard,
		}, nil
	})
}

func Abilities(ctx context.Context, user *models.User) (map[string]bool, error) {
	abilities := map[string]bool{}
	for _, name := range UIAbilities() {
		ok, err := permission.Can(ctx, user, permission.Name(name))
		if err != nil {
			return nil, err
		}
		abilities[name] = ok
	}
	return abilities, nil
}

// ShareAbilities exposes every ability to dashboard pages as a shared `can`
// prop. Server-side permission middleware remains the real gatekeeper.
func ShareAbilities(r *web.Request, next web.Next) *web.Response {
	if user := models.CurrentUser(r); user != nil {
		abilities, err := Abilities(r, user)
		if err != nil {
			return web.Fail(err)
		}
		inertia.Share(r, "can", abilities)
	}
	return next(r)
}

// migrate creates the package tables. It matches the package's built-in schema
// but names the subject lookup index more briefly, because MySQL's 64-character
// identifier limit rejects the package's auto-generated name.
func migrate(ctx context.Context) error {
	if err := schema.Create(ctx, "permissions", func(b *schema.Blueprint) {
		b.BigIncrements("id")
		b.String("name").Length(191)
		b.String("guard_name").Length(64)
		b.Unique("name", "guard_name")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "roles", func(b *schema.Blueprint) {
		b.BigIncrements("id")
		b.String("name").Length(191)
		b.String("guard_name").Length(64)
		b.String("team_id").Length(64).Default("")
		b.Unique("name", "guard_name", "team_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "role_has_permissions", func(b *schema.Blueprint) {
		b.ForeignID("role_id").References("roles", "id").CascadeOnDelete()
		b.ForeignID("permission_id").References("permissions", "id").CascadeOnDelete()
		b.Primary("role_id", "permission_id")
	}); err != nil {
		return err
	}

	for _, pivot := range []struct {
		table, key, target string
	}{
		{"model_has_roles", "role_id", "roles"},
		{"model_has_permissions", "permission_id", "permissions"},
	} {
		if err := schema.Create(ctx, pivot.table, func(b *schema.Blueprint) {
			b.ForeignID(pivot.key).References(pivot.target, "id").CascadeOnDelete()
			b.String("model_type").Length(100)
			b.String("model_id").Length(191)
			b.String("guard_name").Length(64)
			b.String("team_id").Length(64).Default("")
			b.Primary(pivot.key, "model_type", "model_id", "guard_name", "team_id")
			b.Index("model_type", "model_id", "guard_name", "team_id").Name(pivot.table + "_subject_index")
		}); err != nil {
			return err
		}
	}

	return nil
}
