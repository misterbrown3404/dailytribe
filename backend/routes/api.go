package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/pacts"
	"app/handlers/tribes"
	"app/handlers/verifications"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Prefix("/v1").Group(func(route *routing.Router) {
		route.Get("/tribes", tribes.Index).Name("api.tribes.index")
		route.Get("/tribes/{tribe:slug}", tribes.Show).Name("api.tribes.show")

		route.Get("/pacts", pacts.Index).Name("api.pacts.index")
		route.Post("/pacts", pacts.Store).Name("api.pacts.store")
		route.Get("/pacts/{pact}", pacts.Show).Where("pact", routing.Number).Name("api.pacts.show")

		route.Get("/verify", verifications.Index).Name("api.verify.index")
		route.Post("/verify", verifications.Store).Name("api.verify.store")
	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
