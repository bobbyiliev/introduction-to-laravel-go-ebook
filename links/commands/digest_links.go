package commands

import (
	"context"

	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/mail"
	"go.laravel.com/model"

	"app/mails"
	"app/models"
)

// DigestLinks emails every user the top links of the last seven days.
type DigestLinks struct{}

func (*DigestLinks) Name() string        { return "links:digest" }
func (*DigestLinks) Description() string { return "Email the weekly digest of top links to every user" }

func (cmd *DigestLinks) Run(ctx context.Context, c *console.Console) error {
	links, err := model.Query[models.Link]().
		Where("created_at", ">=", date.Now(ctx).AddDate(0, 0, -7)).
		OrderByDesc("votes").
		Limit(5).
		Get(ctx)
	if err != nil {
		return err
	}

	if len(links) == 0 {
		c.Info("No links this week.")

		return nil
	}

	users, err := model.Query[models.User]().Get(ctx)
	if err != nil {
		return err
	}

	for _, user := range users {
		if err := mail.To(user).Queue(ctx, mails.WeeklyDigest{Links: links}); err != nil {
			return err
		}
	}

	c.Successf("Queued the digest for %d users.", len(users))

	return nil
}
