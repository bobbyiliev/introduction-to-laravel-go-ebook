package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	// LinksPerPage is how many links the index page shows.
	LinksPerPage int
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		LinksPerPage: env.Int("LINKS_PER_PAGE", 20),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
