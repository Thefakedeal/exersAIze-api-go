package dashboard

import (
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

type userView struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Abort(401)
	}

	return inertia.Render("Dashboard", inertia.Props{
		"appName": config.From(r).App.Name,
		"user": userView{
			Name:  user.Name,
			Email: user.Email,
		},
	})
}
