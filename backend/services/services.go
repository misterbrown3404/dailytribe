package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/verification"
)

type Services struct {
	Verifier *verification.Verifier
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Verifier: verification.NewVerifier(
			env.Bool("VERIFY_LIVE_API", false),
			env.String("GITHUB_API_URL", "https://api.github.com"),
		),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
