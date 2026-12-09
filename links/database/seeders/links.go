package seeders

import (
	"context"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

// links creates 30 links, each posted by one of the seeded users.
func links(ctx context.Context) error {
	users, err := model.Query[models.User]().Get(ctx)
	if err != nil {
		return err
	}

	_, err = factories.Link.Recycle(users).CreateMany(ctx, 30)

	return err
}
