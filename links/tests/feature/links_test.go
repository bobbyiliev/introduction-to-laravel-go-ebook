package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/queuetest"

	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/tests"
)

func TestTheLinksPageListsLinks(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Link, func(link *models.Link) {
		link.Title = new("The Go Programming Language")
		link.Votes = 100
	})

	client.Get("/links").
		AssertOK().
		AssertInertia("Links/Index").
		AssertProp("links.data.0.title", "The Go Programming Language")
}

func TestGuestsAreSentToTheLoginPage(t *testing.T) {
	client := tests.New(t)

	client.Get("/links/create").AssertRedirect("/login")
}

func TestUsersCanPostALink(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)
	user := client.Create(factories.User)

	client.ActingAs(&user).
		Post("/links", url.Values{"url": {"https://go.dev"}, "title": {"Go"}}).
		AssertRedirect("/links")

	client.AssertDatabaseHas("links", db.Values{"url": "https://go.dev", "title": "Go", "user_id": user.ID})
	queued.AssertNothingPushed()
}

func TestALinkWithoutATitleQueuesFetchTitle(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)
	user := client.Create(factories.User)

	client.ActingAs(&user).
		Post("/links", url.Values{"url": {"https://go.dev"}}).
		AssertRedirect("/links")

	queued.AssertPushed(func(job queuetest.Job[jobs.FetchTitle]) bool {
		return job.Job.Link.URL == "https://go.dev"
	})
}

func TestTheURLMustBeValid(t *testing.T) {
	cases := []struct {
		name    string
		url     string
		message string
	}{
		{"missing", "", "required"},
		{"not a URL", "not a url", "valid URL"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			client := tests.New(t)
			user := client.Create(factories.User)

			client.ActingAs(&user).
				Post("/links", url.Values{"url": {c.url}}).
				AssertInvalidMessage("url", c.message)
		})
	}
}

func TestUsersCanVote(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	link := client.Create(factories.Link, func(link *models.Link) { link.Votes = 3 })

	client.ActingAs(&user).Post(fmt.Sprintf("/links/%d/vote", link.ID), nil)

	client.AssertDatabaseHas("links", db.Values{"id": link.ID, "votes": 4})
}

func TestOnlyTheOwnerCanDeleteALink(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)
	link := client.Create(factories.Link.For("user", owner))
	path := fmt.Sprintf("/links/%d", link.ID)

	client.ActingAs(&other).Delete(path).AssertForbidden()
	client.AssertDatabaseHas("links", db.Values{"id": link.ID})

	client.ActingAs(&owner).Delete(path).AssertRedirect("/links")
	client.AssertDatabaseMissing("links", db.Values{"id": link.ID})
}
