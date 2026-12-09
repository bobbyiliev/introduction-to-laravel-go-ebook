package stats

import (
	"context"

	"go.laravel.com/model"
	"go.laravel.com/task"
	"go.laravel.com/web"

	"app/models"
)

// Show counts links and users at the same time.
func Show(r *web.Request) *web.Response {
	links, users, err := task.Both(r,
		func(ctx context.Context) (int, error) { return model.Query[models.Link]().Count(ctx) },
		func(ctx context.Context) (int, error) { return model.Query[models.User]().Count(ctx) },
	)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]int{"links": links, "users": users})
}
