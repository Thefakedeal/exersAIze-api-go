package seeders

import (
	"context"
	"fmt"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	permission "github.com/spatie/laravel-permission-go"

	"app/access"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "access", Run: seedAccess, WithoutEvents: true},
	{Name: "equipment", Run: seedEquipment, WithoutEvents: true},
	{Name: "exercises", Run: seedExercises, WithoutEvents: true},
	{Name: "workouts", Run: seedWorkouts, WithoutEvents: true},
	{Name: "database", Run: database, WithoutEvents: true},
}

func database(ctx context.Context) error {
	if err := laravel.CallSeeder(ctx, "access"); err != nil {
		return err
	}

	if err := laravel.CallSeeder(ctx, "equipment"); err != nil {
		return err
	}

	if err := laravel.CallSeeder(ctx, "exercises"); err != nil {
		return err
	}

	if err := laravel.CallSeeder(ctx, "workouts"); err != nil {
		return err
	}

	env := config.ReadEnv(config.Root())

	name, ok := env.Lookup("SEED_USER_NAME")
	if !ok {
		return fmt.Errorf("set SEED_USER_NAME before running the database seeders")
	}

	email, ok := env.Lookup("SEED_USER_EMAIL")
	if !ok {
		return fmt.Errorf("set SEED_USER_EMAIL before running the database seeders")
	}

	password, ok := env.Lookup("SEED_USER_PASSWORD")
	if !ok {
		return fmt.Errorf("set SEED_USER_PASSWORD before running the database seeders")
	}

	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return err
	}

	user, _, err := model.FirstOrCreate[models.User](ctx,
		db.Values{"email": email},
		db.Values{"name": name, "password": hashed},
	)
	if err != nil {
		return err
	}

	return permission.AssignRole(ctx, &user, permission.Name(access.SuperAdminRole))
}
