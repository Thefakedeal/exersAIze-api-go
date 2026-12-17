package equipment

import (
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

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

func Index(r *web.Request) *web.Response {
	equipment, err := model.Query[models.Equipment]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	props, fail := pageProps(r)
	if fail != nil {
		return fail
	}
	props["equipment"] = equipment

	return inertia.Render("Equipment/Index", props)
}

func Create(r *web.Request) *web.Response {
	props, fail := pageProps(r)
	if fail != nil {
		return fail
	}

	return inertia.Render("Equipment/Create", props)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[equipmentForm]()
	if err != nil {
		return web.Fail(err)
	}

	equipment := models.Equipment{Name: form.Name, Category: form.Category, Description: form.Description}
	if err := model.Create(r, &equipment); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("name", "That name is already in use.")
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Equipment added.")

	return web.RedirectRoute("equipment.index")
}

func Edit(r *web.Request) *web.Response {
	equipment, err := model.FromRoute[models.Equipment](r, "equipment")
	if err != nil {
		return web.Fail(err)
	}

	props, fail := pageProps(r)
	if fail != nil {
		return fail
	}
	props["equipment"] = equipment

	return inertia.Render("Equipment/Edit", props)
}

func Update(r *web.Request) *web.Response {
	equipment, err := model.FromRoute[models.Equipment](r, "equipment")
	if err != nil {
		return web.Fail(err)
	}

	form := equipmentForm{equipment: equipment}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	equipment.Name = form.Name
	equipment.Category = form.Category
	equipment.Description = form.Description
	if err := model.Save(r, &equipment); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("name", "That name is already in use.")
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Equipment updated.")

	return web.RedirectRoute("equipment.index")
}

func Destroy(r *web.Request) *web.Response {
	equipment, err := model.FromRoute[models.Equipment](r, "equipment")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &equipment); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Equipment deleted.")

	return web.RedirectRoute("equipment.index")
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
