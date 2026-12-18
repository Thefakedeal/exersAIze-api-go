package factories

import (
	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/models"
)

var Exercise = factory.New(func(fake *factory.Faker) models.Exercise {
	return models.Exercise{
		Name:          fake.Unique().Word() + " " + fake.Word(),
		ExerciseType:  models.ExerciseTypeWeighted,
		Category:      models.ExerciseCategoryStrength,
		Difficulty:    models.DifficultyMedium,
		TrackOptions:  db.NewJSON([]string{string(models.TrackOptionReps)}),
		PrimaryMuscle: models.MuscleChest,
	}
})

// Custom makes the exercise one of user's custom exercises instead of system
// content, which stays the default state.
func Custom(user *models.User) func(*factory.Faker, *models.Exercise) {
	return func(_ *factory.Faker, exercise *models.Exercise) {
		exercise.UserID = &user.ID
	}
}
