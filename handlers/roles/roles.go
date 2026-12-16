package roles

import (
	"errors"

	permission "github.com/spatie/laravel-permission-go"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	"app/actions"
	"app/models"
)

type roleForm struct {
	Name          string  `json:"name"`
	PermissionIDs []int64 `json:"permission_ids"`
}

func (f *roleForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(191)),
		rule.Field(&f.PermissionIDs, rule.Max(200)),
	)
}

type roleView struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Locked bool   `json:"locked"`
}

func Index(r *web.Request) *web.Response {
	roles, err := model.Query[permission.Role]().
		Where("guard_name", "=", access.Guard).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	views := []roleView{}
	for _, role := range roles {
		views = append(views, roleView{ID: role.ID, Name: role.Name, Locked: access.IsSuperAdmin(role.Name)})
	}

	props, fail := pageProps(r)
	if fail != nil {
		return fail
	}
	props["roles"] = views

	return inertia.Render("Roles/Index", props)
}

func Create(r *web.Request) *web.Response {
	grants, fail := allPermissions(r)
	if fail != nil {
		return fail
	}

	props, fail := pageProps(r)
	if fail != nil {
		return fail
	}
	props["permissions"] = grants

	return inertia.Render("Roles/Create", props)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[roleForm]()
	if err != nil {
		return web.Fail(err)
	}

	if access.IsReservedRole(form.Name) {
		return web.Invalid("name", "That role name is reserved.")
	}

	if fail := validatePermissionIDs(r, form.PermissionIDs); fail != nil {
		return fail
	}

	if err := actions.CreateRole(r, form.Name, form.PermissionIDs); err != nil {
		if errors.Is(err, permission.ErrAlreadyExists) || db.IsUniqueViolation(err) {
			return web.Invalid("name", "A role with that name already exists.")
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Role created.")

	return web.RedirectRoute("roles.index")
}

func Edit(r *web.Request) *web.Response {
	role, err := model.FromRoute[permission.Role](r, "role")
	if err != nil {
		return web.Fail(err)
	}
	if role.GuardName != access.Guard {
		return web.Abort(404)
	}

	if access.IsSuperAdmin(role.Name) {
		inertia.Flash(r, "toast", "The super-admin role is managed by the application and cannot be edited.")
		return web.RedirectRoute("roles.index")
	}

	ids, err := rolePermissionIDs(r, role)
	if err != nil {
		return web.Fail(err)
	}

	grants, fail := allPermissions(r)
	if fail != nil {
		return fail
	}

	props, fail := pageProps(r)
	if fail != nil {
		return fail
	}
	props["role"] = struct {
		ID            int64   `json:"id"`
		Name          string  `json:"name"`
		PermissionIDs []int64 `json:"permission_ids"`
	}{ID: role.ID, Name: role.Name, PermissionIDs: ids}
	props["permissions"] = grants

	return inertia.Render("Roles/Edit", props)
}

func Update(r *web.Request) *web.Response {
	role, err := model.FromRoute[permission.Role](r, "role")
	if err != nil {
		return web.Fail(err)
	}
	if role.GuardName != access.Guard {
		return web.Abort(404)
	}

	if access.IsSuperAdmin(role.Name) {
		return web.Abort(403)
	}

	form, err := r.Validate[roleForm]()
	if err != nil {
		return web.Fail(err)
	}

	if access.IsReservedRole(form.Name) {
		return web.Invalid("name", "That role name is reserved.")
	}

	if fail := uniqueName(r, role, form.Name); fail != nil {
		return fail
	}

	if fail := validatePermissionIDs(r, form.PermissionIDs); fail != nil {
		return fail
	}

	if err := actions.UpdateRole(r, &role, form.Name, form.PermissionIDs); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("name", "A role with that name already exists.")
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Role updated.")

	return web.RedirectRoute("roles.index")
}

func Destroy(r *web.Request) *web.Response {
	role, err := model.FromRoute[permission.Role](r, "role")
	if err != nil {
		return web.Fail(err)
	}
	if role.GuardName != access.Guard {
		return web.Abort(404)
	}

	if access.IsSuperAdmin(role.Name) {
		return web.Abort(403)
	}

	if err := actions.DeleteRole(r, &role); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Role deleted.")

	return web.RedirectRoute("roles.index")
}

func pageProps(r *web.Request) (inertia.Props, *web.Response) {
	user := models.CurrentUser(r)
	if user == nil {
		return nil, web.Abort(401)
	}

	return inertia.Props{
		"appName": config.From(r).App.Name,
		"user": struct {
			Name  string `json:"name"`
			Email string `json:"email"`
		}{Name: user.Name, Email: user.Email},
	}, nil
}

func allPermissions(r *web.Request) ([]permission.Permission, *web.Response) {
	grants, err := model.Query[permission.Permission]().
		Where("guard_name", "=", access.Guard).
		OrderBy("name").
		Get(r)
	if err != nil {
		return nil, web.Fail(err)
	}
	return grants, nil
}

func rolePermissionIDs(r *web.Request, role permission.Role) ([]int64, error) {
	grants, err := permission.From(r).RolePermissions(r, permission.FromModel(role), access.Guard)
	if err != nil {
		return nil, err
	}

	ids := []int64{}
	for _, grant := range grants {
		ids = append(ids, grant.ID)
	}
	return ids, nil
}

func validatePermissionIDs(r *web.Request, ids []int64) *web.Response {
	if len(ids) == 0 {
		return nil
	}

	known := map[int64]bool{}
	grants, err := model.Query[permission.Permission]().
		Where("guard_name", "=", access.Guard).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	for _, grant := range grants {
		known[grant.ID] = true
	}
	for _, id := range ids {
		if !known[id] {
			return web.Invalid("permission_ids", "One or more selected permissions are invalid.")
		}
	}
	return nil
}

func uniqueName(r *web.Request, role permission.Role, name string) *web.Response {
	if name == role.Name {
		return nil
	}
	taken, err := model.Query[permission.Role]().
		Where("guard_name", "=", access.Guard).
		Where("name", "=", name).
		Where("id", "!=", role.ID).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if taken {
		return web.Invalid("name", "A role with that name already exists.")
	}
	return nil
}
