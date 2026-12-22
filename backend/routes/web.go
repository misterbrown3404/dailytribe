package routes

import (
	"app/controllers"
	"go.laravel.com/api"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

var Web = web.RouteGroup{}.Routes(
	web.Get("/", controllers.Home{}),
	web.Get("/tribes", controllers.TribeIndex{}),
	web.Get("/tribes/{slug}", controllers.TribeShow{}),
	web.Get("/start/{slug}", controllers.TribeStart{}),
	web.Get("/verify", controllers.Verify{}),
	web.Post("/verify", controllers.VerifyPost{}),
)

var API = api.RouteGroup{}.Middleware(
	"auth.session",
).Routes(
	api.Get("/verify", controllers.VerifyAPI{}),
)

var Auth = auth.RouteGroup{}.Routes(
	auth.Get("/register", controllers.Register{}),
	auth.Get("/login", controllers.Login{}),
	auth.Post("/register", controllers.RegisterPost{}),
	auth.Post("/login", controllers.LoginPost{}),
	auth.Get("/forgot-password", controllers.ForgotPassword{}),
	auth.Post("/forgot-password", controllers.ForgotPasswordPost{}),
	auth.Get("/reset-password/{token}", controllers.ResetPassword{}),
	auth.Post("/reset-password/{token}", controllers.ResetPasswordPost{}),
)
