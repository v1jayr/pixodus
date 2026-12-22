package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/photochecks"
	"app/handlers/tokens"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Middleware(middleware.ThrottlePerMinute(10)).Post("/tokens", tokens.Store)

	route.Middleware(auth.Via(tokens.User), middleware.ThrottlePerMinute(120)).Group(func(route *routing.Router) {
		route.Delete("/tokens/current", tokens.Destroy)
		route.Post("/photos/check", photochecks.Store)
	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
