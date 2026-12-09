package seeders

import (
	"context"

	"app/database/factories"
	"app/models"
)

// users creates Alex Doe (password "password") and four other users.
func users(ctx context.Context) error {
	_, err := factories.User.Create(ctx, func(user *models.User) {
		user.Name = "Alex Doe"
		user.Email = "alex@example.com"
	})
	if err != nil {
		return err
	}

	_, err = factories.User.CreateMany(ctx, 4)

	return err
}
