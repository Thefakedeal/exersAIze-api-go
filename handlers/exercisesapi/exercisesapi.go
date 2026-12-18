package exercisesapi

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	exercises, err := model.Query[models.Exercise]().WhereNull("user_id").With("equipment").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	data := make([]models.ExerciseResource, len(exercises))
	for i, exercise := range exercises {
		data[i] = models.NewExerciseResource(exercise)
	}

	return web.JSON(struct {
		Data []models.ExerciseResource `json:"data"`
	}{Data: data})
}

func Show(r *web.Request) *web.Response {
	exercise, err := model.Query[models.Exercise]().WhereNull("user_id").With("equipment").FromRoute(r, "exercise")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(struct {
		Data models.ExerciseResource `json:"data"`
	}{Data: models.NewExerciseResource(exercise)})
}
