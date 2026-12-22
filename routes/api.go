package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	apiauth "app/handlers/auth"
	"app/handlers/customexercises"
	"app/handlers/customworkouts"
	"app/handlers/equipmentapi"
	"app/handlers/exercisesapi"
	"app/handlers/workoutsapi"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Get("/equipment", equipmentapi.Index)

	route.Get("/exercises", exercisesapi.Index)
	route.Get("/exercises/{exercise}", exercisesapi.Show)

	route.Get("/workouts", workoutsapi.Index)
	route.Get("/workouts/{workout}", workoutsapi.Show)

	route.Post("/register", apiauth.Register)
	route.Post("/login", apiauth.Login)

	route.Middleware(auth.Via(apiauth.Guard)).Group(func(route *routing.Router) {
		route.Post("/logout", apiauth.Logout)
		route.Get("/user", apiauth.CurrentUser)

		route.Get("/custom-exercises", customexercises.Index).Name("api.custom-exercises.index")
		route.Post("/custom-exercises", customexercises.Store).Name("api.custom-exercises.store")
		route.Get("/custom-exercises/{exercise}", customexercises.Show).Name("api.custom-exercises.show")
		route.Put("/custom-exercises/{exercise}", customexercises.Update).Name("api.custom-exercises.update")
		route.Delete("/custom-exercises/{exercise}", customexercises.Destroy).Name("api.custom-exercises.destroy")

		route.Get("/custom-workouts", customworkouts.Index).Name("api.custom-workouts.index")
		route.Post("/custom-workouts", customworkouts.Store).Name("api.custom-workouts.store")
		route.Get("/custom-workouts/{workout}", customworkouts.Show).Name("api.custom-workouts.show")
		route.Put("/custom-workouts/{workout}", customworkouts.Update).Name("api.custom-workouts.update")
		route.Delete("/custom-workouts/{workout}", customworkouts.Destroy).Name("api.custom-workouts.destroy")
	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
