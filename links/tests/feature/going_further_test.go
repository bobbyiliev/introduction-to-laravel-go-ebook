package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/workflowtest"

	"app/database/factories"
	"app/tests"
	"app/workflows"
)

func TestTheStatsCountLinksAndUsers(t *testing.T) {
	client := tests.New(t)
	client.CreateMany(2, factories.Link)

	client.GetJSON("/api/stats").AssertOK().AssertJSON(map[string]int{"links": 2, "users": 2})
}

func TestOnboardingNudgesUsersWithoutLinks(t *testing.T) {
	client := tests.New(t)
	sent := mailtest.New(client)
	user := client.Create(factories.User)

	run := workflowtest.Start(client, workflows.Onboarding{UserID: user.ID})
	run.AssertSleeping()

	client.Travel(3 * 24 * time.Hour)
	run.Advance()

	run.AssertCompleted()
	sent.AssertSent(func(m mail.Message, _ *mail.Email) bool {
		return m.Subject == "Share your first link"
	})
}
