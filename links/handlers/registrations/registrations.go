package registrations

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
	"go.laravel.com/workflow"

	"app/models"
	"app/workflows"
)

// NewUser is the input of the registration form.
type NewUser struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *NewUser) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, model.Unique[models.User]()),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

func Create(r *web.Request) *web.Response {
	return web.View("auth.register", nil)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewUser]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{Name: form.Name, Email: form.Email, Password: hashed}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}

	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}

	// The welcome email does not need to hold up the response.
	r.Background(func(ctx context.Context) error {
		return mail.To(user).Send(ctx, mail.Message{
			Subject: "Welcome to Links",
			Text:    "Thanks for joining Links, " + user.Name + ".",
		})
	})

	if _, err := workflow.Start(r, workflows.Onboarding{UserID: user.ID}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("links.index").With("status", "Welcome, "+user.Name+".")
}
