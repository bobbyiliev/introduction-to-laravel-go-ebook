package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

// DeleteLink allows only the user who posted the link to delete it.
func DeleteLink(link *models.Link) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(link.UserID != nil && *link.UserID == user.ID)
	}
}
