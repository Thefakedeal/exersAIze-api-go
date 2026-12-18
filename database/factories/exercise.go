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
