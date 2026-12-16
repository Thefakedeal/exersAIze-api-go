package permissions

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

type permissionForm struct {
	Name string `json:"name"`
}

func (f *permissionForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(191)),
	)
}

type permissionView struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func Index(r *web.Request) *web.Response {
	grants, err := model.Query[permission.Permission]().
		Where("guard_name", "=", access.Guard).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	views := []permissionView{}
	for _, grant := range grants {
		views = append(views, permissionView{ID: grant.ID, Name: grant.Name})
	}

	props, fail := pageProps(r)
	if fail != nil {
		return fail
	}
	props["permissions"] = views

	return inertia.Render("Permissions/Index", props)
}

func Create(r *web.Request) *web.Response {
	props, fail := pageProps(r)
	if fail != nil {
		return fail
	}

	return inertia.Render("Permissions/Create", props)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[permissionForm]()
	if err != nil {
		return web.Fail(err)
	}

	if fail := uniqueName(r, form.Name, 0); fail != nil {
		return fail
	}

	if _, err := actions.CreatePermission(r, form.Name); err != nil {
		if errors.Is(err, permission.ErrAlreadyExists) || db.IsUniqueViolation(err) {
			return web.Invalid("name", "A permission with that name already exists.")
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Permission created.")

	return web.RedirectRoute("permissions.index")
}

func Edit(r *web.Request) *web.Response {
	grant, err := model.FromRoute[permission.Permission](r, "permission")
	if err != nil {
		return web.Fail(err)
	}
	if grant.GuardName != access.Guard {
		return web.Abort(404)
	}

	props, fail := pageProps(r)
	if fail != nil {
		return fail
	}
	props["permission"] = permissionView{ID: grant.ID, Name: grant.Name}

	return inertia.Render("Permissions/Edit", props)
}

func Update(r *web.Request) *web.Response {
	grant, err := model.FromRoute[permission.Permission](r, "permission")
	if err != nil {
		return web.Fail(err)
	}
	if grant.GuardName != access.Guard {
		return web.Abort(404)
	}

	form, err := r.Validate[permissionForm]()
	if err != nil {
		return web.Fail(err)
	}

	if fail := uniqueName(r, form.Name, grant.ID); fail != nil {
		return fail
	}

	if err := actions.UpdatePermission(r, &grant, form.Name); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("name", "A permission with that name already exists.")
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Permission updated.")

	return web.RedirectRoute("permissions.index")
}

func Destroy(r *web.Request) *web.Response {
	grant, err := model.FromRoute[permission.Permission](r, "permission")
	if err != nil {
		return web.Fail(err)
	}
	if grant.GuardName != access.Guard {
		return web.Abort(404)
	}

	if err := actions.DeletePermission(r, &grant); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Permission deleted.")

	return web.RedirectRoute("permissions.index")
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

func uniqueName(r *web.Request, name string, ignoreID int64) *web.Response {
	q := model.Query[permission.Permission]().
		Where("guard_name", "=", access.Guard).
		Where("name", "=", name)
	if ignoreID != 0 {
		q = q.Where("id", "!=", ignoreID)
	}
	taken, err := q.Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if taken {
		return web.Invalid("name", "A permission with that name already exists.")
	}
	return nil
}
