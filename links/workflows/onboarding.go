package workflows

import (
	"context"
	"time"

	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/workflow"

	"app/models"
)

// Onboarding waits three days after a user registers, and nudges
// them if they have not shared a link yet.
type Onboarding struct {
	UserID int64 `json:"user_id"`
}

func (o Onboarding) Handle(run *workflow.Run) error {
	if err := run.Sleep(3 * 24 * time.Hour); err != nil {
		return err
	}

	shared, err := run.Step("count links", o.countLinks)
	if err != nil || shared > 0 {
		return err
	}

	return run.Do("send nudge", o.sendNudge)
}

func (o Onboarding) countLinks(ctx context.Context) (int, error) {
	return model.Query[models.Link]().WhereEq("user_id", o.UserID).Count(ctx)
}

func (o Onboarding) sendNudge(ctx context.Context) error {
	user, err := model.Find[models.User](ctx, o.UserID)
	if err != nil {
		return err
	}

	return mail.To(user).Send(ctx, mail.Message{
		Subject: "Share your first link",
		Text:    "Found something good on the web? Share it on Links.",
	})
}
