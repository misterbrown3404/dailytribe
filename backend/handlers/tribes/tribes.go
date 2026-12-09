package tribes

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	tribes, err := model.Query[models.Tribe]().OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(tribes)
}

func Show(r *web.Request) *web.Response {
	tribe, err := model.FromRoute[models.Tribe](r, "tribe")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(tribe)
}
