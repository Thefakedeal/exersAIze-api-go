package routes

import (
	"net/http"

	permission "github.com/spatie/laravel-permission-go"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/access"
	"app/handlers/dashboard"
	"app/handlers/equipment"
	"app/handlers/exercises"
	"app/handlers/home"
	"app/handlers/permissions"
	"app/handlers/roles"
	"app/handlers/sessions"
	"app/handlers/users"
	"app/handlers/workouts"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", home.Show)

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
	})

	route.Middleware(auth.Authenticate{}, web.MiddlewareFunc(access.ShareAbilities)).Group(func(route *routing.Router) {
		route.Get("/dashboard", dashboard.Show).Name("dashboard")
		route.Post("/logout", sessions.Destroy).Name("logout")

		rolesGate := access.Gate()
		roleRoutes := route.Prefix("/dashboard/roles")
		roleRoutes.Get("", roles.Index).Name("roles.index").Middleware(rolesGate.Permissions(permission.Name(access.RolesView)))
		roleRoutes.Get("/create", roles.Create).Name("roles.create").Middleware(rolesGate.Permissions(permission.Name(access.RolesCreate)))
		roleRoutes.Post("", roles.Store).Name("roles.store").Middleware(rolesGate.Permissions(permission.Name(access.RolesCreate)))
		roleRoutes.Get("/{role}/edit", roles.Edit).Name("roles.edit").Middleware(rolesGate.Permissions(permission.Name(access.RolesUpdate)))
		roleRoutes.Put("/{role}", roles.Update).Name("roles.update").Middleware(rolesGate.Permissions(permission.Name(access.RolesUpdate)))
		roleRoutes.Delete("/{role}", roles.Destroy).Name("roles.destroy").Middleware(rolesGate.Permissions(permission.Name(access.RolesDelete)))

		permissionsGate := access.Gate()
		permissionRoutes := route.Prefix("/dashboard/permissions")
		permissionRoutes.Get("", permissions.Index).Name("permissions.index").Middleware(permissionsGate.Permissions(permission.Name(access.PermissionsView)))
		permissionRoutes.Get("/create", permissions.Create).Name("permissions.create").Middleware(permissionsGate.Permissions(permission.Name(access.PermissionsCreate)))
		permissionRoutes.Post("", permissions.Store).Name("permissions.store").Middleware(permissionsGate.Permissions(permission.Name(access.PermissionsCreate)))
		permissionRoutes.Get("/{permission}/edit", permissions.Edit).Name("permissions.edit").Middleware(permissionsGate.Permissions(permission.Name(access.PermissionsUpdate)))
		permissionRoutes.Put("/{permission}", permissions.Update).Name("permissions.update").Middleware(permissionsGate.Permissions(permission.Name(access.PermissionsUpdate)))
		permissionRoutes.Delete("/{permission}", permissions.Destroy).Name("permissions.destroy").Middleware(permissionsGate.Permissions(permission.Name(access.PermissionsDelete)))

		usersGate := access.Gate()
		userRoutes := route.Prefix("/dashboard/users")
		userRoutes.Get("", users.Index).Name("users.index").Middleware(usersGate.Permissions(permission.Name(access.UsersView)))
		userRoutes.Get("/{user}/edit", users.Edit).Name("users.edit").Middleware(usersGate.Permissions(permission.Name(access.UsersUpdate)))
		userRoutes.Put("/{user}", users.Update).Name("users.update").Middleware(usersGate.Permissions(permission.Name(access.UsersUpdate)))

		equipmentGate := access.Gate()
		equipmentRoutes := route.Prefix("/dashboard/equipment")
		equipmentRoutes.Get("", equipment.Index).Name("equipment.index").Middleware(equipmentGate.Permissions(permission.Name(access.EquipmentView)))
		equipmentRoutes.Get("/create", equipment.Create).Name("equipment.create").Middleware(equipmentGate.Permissions(permission.Name(access.EquipmentCreate)))
		equipmentRoutes.Post("", equipment.Store).Name("equipment.store").Middleware(equipmentGate.Permissions(permission.Name(access.EquipmentCreate)))
		equipmentRoutes.Get("/{equipment}/edit", equipment.Edit).Name("equipment.edit").Middleware(equipmentGate.Permissions(permission.Name(access.EquipmentUpdate)))
		equipmentRoutes.Put("/{equipment}", equipment.Update).Name("equipment.update").Middleware(equipmentGate.Permissions(permission.Name(access.EquipmentUpdate)))
		equipmentRoutes.Delete("/{equipment}", equipment.Destroy).Name("equipment.destroy").Middleware(equipmentGate.Permissions(permission.Name(access.EquipmentDelete)))

		exerciseGate := access.Gate()
		exerciseRoutes := route.Prefix("/dashboard/exercises")
		exerciseRoutes.Get("", exercises.Index).Name("exercises.index").Middleware(exerciseGate.Permissions(permission.Name(access.ExercisesView)))
		exerciseRoutes.Get("/create", exercises.Create).Name("exercises.create").Middleware(exerciseGate.Permissions(permission.Name(access.ExercisesCreate)))
		exerciseRoutes.Post("", exercises.Store).Name("exercises.store").Middleware(exerciseGate.Permissions(permission.Name(access.ExercisesCreate)))
		exerciseRoutes.Get("/{exercise}", exercises.Show).Name("exercises.show").Middleware(exerciseGate.Permissions(permission.Name(access.ExercisesView)))
		exerciseRoutes.Get("/{exercise}/edit", exercises.Edit).Name("exercises.edit").Middleware(exerciseGate.Permissions(permission.Name(access.ExercisesUpdate)))
		exerciseRoutes.Put("/{exercise}", exercises.Update).Name("exercises.update").Middleware(exerciseGate.Permissions(permission.Name(access.ExercisesUpdate)))
		exerciseRoutes.Delete("/{exercise}", exercises.Destroy).Name("exercises.destroy").Middleware(exerciseGate.Permissions(permission.Name(access.ExercisesDelete)))

		workoutGate := access.Gate()
		workoutRoutes := route.Prefix("/dashboard/workouts")
		workoutRoutes.Get("", workouts.Index).Name("workouts.index").Middleware(workoutGate.Permissions(permission.Name(access.WorkoutsView)))
		workoutRoutes.Get("/create", workouts.Create).Name("workouts.create").Middleware(workoutGate.Permissions(permission.Name(access.WorkoutsCreate)))
		workoutRoutes.Post("", workouts.Store).Name("workouts.store").Middleware(workoutGate.Permissions(permission.Name(access.WorkoutsCreate)))
		workoutRoutes.Get("/{workout}", workouts.Show).Name("workouts.show").Middleware(workoutGate.Permissions(permission.Name(access.WorkoutsView)))
		workoutRoutes.Get("/{workout}/edit", workouts.Edit).Name("workouts.edit").Middleware(workoutGate.Permissions(permission.Name(access.WorkoutsUpdate)))
		workoutRoutes.Put("/{workout}", workouts.Update).Name("workouts.update").Middleware(workoutGate.Permissions(permission.Name(access.WorkoutsUpdate)))
		workoutRoutes.Delete("/{workout}", workouts.Destroy).Name("workouts.destroy").Middleware(workoutGate.Permissions(permission.Name(access.WorkoutsDelete)))
		workoutRoutes.Post("/{workout}/exercises", workouts.AssignExercises).Name("workouts.exercises.assign").Middleware(workoutGate.Permissions(permission.Name(access.WorkoutsUpdate)))
		workoutRoutes.Delete("/{workout}/exercises/{exercise}", workouts.RemoveExercise).Name("workouts.exercises.remove").Middleware(workoutGate.Permissions(permission.Name(access.WorkoutsUpdate)))
		workoutRoutes.Put("/{workout}/exercises", workouts.ReorderExercises).Name("workouts.exercises.reorder").Middleware(workoutGate.Permissions(permission.Name(access.WorkoutsUpdate)))
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
