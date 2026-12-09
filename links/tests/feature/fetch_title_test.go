package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"

	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/tests"
)

func TestFetchTitleSavesThePageTitle(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).
		Respond("go.dev/*", httpclienttest.Text("<html><head><title>The Go Programming Language</title></head></html>"))
	link := client.Create(factories.Link, func(link *models.Link) {
		link.URL = "https://go.dev/"
		link.Title = nil
	})

	client.Attempt(jobs.FetchTitle{Link: link}).AssertSucceeded()

	client.AssertDatabaseHas("links", db.Values{"id": link.ID, "title": "The Go Programming Language"})
}
