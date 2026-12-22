package routes

import (
	"app/controllers"
	"go.laravel.com/auth"
	"go.laravel.com/routing"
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
