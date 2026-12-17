package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	apiauth "app/handlers/auth"
	"app/handlers/equipmentapi"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Get("/equipment", equipmentapi.Index)

	route.Post("/register", apiauth.Register)
	route.Post("/login", apiauth.Login)

	route.Middleware(auth.Via(apiauth.Guard)).Group(func(route *routing.Router) {
		route.Post("/logout", apiauth.Logout)
		route.Get("/user", apiauth.CurrentUser)
	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
