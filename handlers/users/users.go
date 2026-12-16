package users

import (
	permission "github.com/spatie/laravel-permission-go"
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	"app/actions"
	"app/models"
)

type assignRolesForm struct {
	RoleIDs []int64 `json:"role_ids"`
}

func (f *assignRolesForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.RoleIDs, rule.Max(50)),
	)
}

type userView struct {
	ID          int64    `json:"id"`
	Name        string   `json:"name"`
	Email       string   `json:"email"`
	RoleNames   []string `json:"role_names"`
	Current     bool     `json:"current"`
	SuperAdmin  bool     `json:"super_admin"`
	LockedRoles bool     `json:"locked_roles"`
}

func Index(r *web.Request) *web.Response {
	all, err := model.Query[models.User]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	current := models.CurrentUser(r)
	views := []userView{}
	for _, user := range all {
		grants, err := permission.For(r, &user)
		if err != nil {
			return web.Fail(err)
		}
		roles, err := grants.Roles(r)
		if err != nil {
			return web.Fail(err)
		}

		names := []string{}
		super := false
		for _, role := range roles {
			names = append(names, role.Name)
			if access.IsSuperAdmin(role.Name) {
				super = true
			}
		}

		views = append(views, userView{
			ID:          user.ID,
			Name:        user.Name,
			Email:       user.Email,
			RoleNames:   names,
			Current:     current != nil && current.ID == user.ID,
			SuperAdmin:  super,
			LockedRoles: current != nil && current.ID == user.ID,
		})
	}

	props, fail := pageProps(r)
	if fail != nil {
		return fail
	}
	props["users"] = views

	return inertia.Render("Users/Index", props)
}

func Edit(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	current := models.CurrentUser(r)
	if current != nil && current.ID == user.ID {
		inertia.Flash(r, "toast", "You cannot edit your own roles.")
		return web.RedirectRoute("users.index")
	}

	grants, err := permission.For(r, &user)
	if err != nil {
		return web.Fail(err)
	}

	roles, err := grants.Roles(r)
	if err != nil {
		return web.Fail(err)
	}
	selected := []int64{}
	for _, role := range roles {
		selected = append(selected, role.ID)
	}

	targetSuper, err := grants.HasRole(r, permission.Name(access.SuperAdminRole))
	if err != nil {
		return web.Fail(err)
	}

	assignable, fail := assignableRoles(r, targetSuper)
	if fail != nil {
		return fail
	}

	props, fail := pageProps(r)
	if fail != nil {
		return fail
	}
	props["editingUser"] = userView{ID: user.ID, Name: user.Name, Email: user.Email}
	props["roles"] = assignable
	props["selectedRoleIDs"] = selected

	return inertia.Render("Users/Edit", props)
}

func Update(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	current := models.CurrentUser(r)
	if current != nil && current.ID == user.ID {
		return web.Invalid("role_ids", "You cannot edit your own roles.")
	}

	form, err := r.Validate[assignRolesForm]()
	if err != nil {
		return web.Fail(err)
	}

	grants, err := permission.For(r, &user)
	if err != nil {
		return web.Fail(err)
	}

	targetSuper, err := grants.HasRole(r, permission.Name(access.SuperAdminRole))
	if err != nil {
		return web.Fail(err)
	}

	assignable, fail := assignableRoles(r, targetSuper)
	if fail != nil {
		return fail
	}
	assignableIDs := map[int64]bool{}
	for _, role := range assignable {
		assignableIDs[role.ID] = true
	}

	for _, id := range form.RoleIDs {
		if !assignableIDs[id] {
			return web.Invalid("role_ids", "One or more selected roles cannot be assigned.")
		}
	}

	if err := actions.SyncUserRoles(r, &user, form.RoleIDs); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Roles updated.")

	return web.RedirectRoute("users.index")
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

// assignableRoles returns every web role a user may receive. Only a
// super-admin may grant the super-admin role.
func assignableRoles(r *web.Request, allowSuperAdmin bool) ([]roleOption, *web.Response) {
	roles, err := model.Query[permission.Role]().
		Where("guard_name", "=", access.Guard).
		OrderBy("name").
		Get(r)
	if err != nil {
		return nil, web.Fail(err)
	}

	options := []roleOption{}
	for _, role := range roles {
		if access.IsSuperAdmin(role.Name) && !allowSuperAdmin {
			continue
		}
		options = append(options, roleOption{ID: role.ID, Name: role.Name})
	}
	return options, nil
}

type roleOption struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}
