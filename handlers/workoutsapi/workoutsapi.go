package workoutsapi

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	workouts, err := model.Query[models.Workout]().
		WhereNull("user_id").
		WithCount("exercises").
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	data := make([]models.WorkoutResource, len(workouts))
	for i, workout := range workouts {
		data[i] = models.NewWorkoutResource(workout)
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
