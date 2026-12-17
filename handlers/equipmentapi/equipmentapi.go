package equipmentapi

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	equipment, err := model.Query[models.Equipment]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(struct {
		Data []models.Equipment `json:"data"`
	}{Data: equipment})
}
