package workoutsapi

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	// Exercises load so muscles_worked derives from them, while the list
	// shape keeps the exercise list itself out of the body.
	workouts, err := model.Query[models.Workout]().
		WhereNull("user_id").
		WithCount("exercises").
		With("exercises").
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	data := make([]models.WorkoutResource, len(workouts))
	for i, workout := range workouts {
		data[i] = models.NewWorkoutListResource(workout)
	}

	return web.JSON(struct {
		Data []models.WorkoutResource `json:"data"`
	}{Data: data})
}

func Show(r *web.Request) *web.Response {
	workout, err := model.Query[models.Workout]().
		WhereNull("user_id").
		WithCount("exercises").
		WithQuery("exercises", func(q *model.Builder[models.WorkoutExercise]) *model.Builder[models.WorkoutExercise] {
			return q.OrderBy("workout_exercise.position").With("equipment")
		}).
		FromRoute(r, "workout")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(struct {
		Data models.WorkoutResource `json:"data"`
	}{Data: models.NewWorkoutResource(workout)})
}
