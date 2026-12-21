package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Workout = factory.New(func(fake *factory.Faker) models.Workout {
	return models.Workout{
		Name:       fake.Unique().Word() + " " + fake.Word(),
		Difficulty: models.WorkoutDifficultyIntermediate,
	}
})

func CustomWorkout(user *models.User) func(*factory.Faker, *models.Workout) {
	return func(_ *factory.Faker, workout *models.Workout) {
		workout.UserID = &user.ID
	}
}
