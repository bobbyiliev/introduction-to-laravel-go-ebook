# Testing

Tests let you change code without fear: after each change, one command tells you if the pages, forms and jobs still work. Laravel Go tests are ordinary Go tests that you run with `go test`, plus a test client that sends requests through your app without a server, like Laravel PHP's feature tests. You continue with the Links app from the Mail and Scheduling chapter. The database container must be running, but Mailpit and `laravel dev` are not needed.

## Running the tests

A new app already has one test, in `tests/feature/api_test.go`. Run every test in the module:

```bash
go test ./...
```

```text
?   	app	[no test files]
...
?   	app/tests	[no test files]
ok  	app/tests/feature	0.467s
```

Go lists each package. Most have no tests, and `ok` means every test in `app/tests/feature` passed. The tests do not touch your `links` database. The first run creates a second database next to it, `links_test_1`, and runs your migrations there, so it takes a few seconds. Later runs reuse it, and Laravel rebuilds it when a migration changes. The `postgres` user needs permission to create databases, which it has in the Docker container. Each test runs inside a database transaction that is rolled back at the end, so every test starts with empty tables. This is the same idea as the `RefreshDatabase` trait in Laravel PHP.

Every test starts with `tests.New(t)`, which builds the app and returns a test client. It is defined in `tests/tests.go`, a short file in your app. It calls `laraveltest.New` with your `bootstrap.Options()`, plus settings that replace the ones in `.env` during tests:

- `MAIL_MAILER=log`, so tests never need Mailpit.
- `QUEUE_CONNECTION=sync`, so a dispatched job runs at once, inside the request.
- `SESSION_DRIVER=memory` and `CACHE_STORE=memory`, and `BCRYPT_ROUNDS=4` so password hashing is fast.
- `laraveltest.RefreshDatabase`, which gives each test its own transaction on the test database.

## A first HTTP test

Test files end in `_test.go`. There is no `make:test` command, so you create them by hand in `tests/feature`, in the package `feature_test`. Create `tests/feature/links_test.go`:

```go
package feature_test

import (
	"testing"

	"app/database/factories"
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
```

`client.Create` saves one model from a factory, and the function changes fields first. The `Link` factory also creates the user who posted the link. `Title` is a `*string`, because the column can be NULL, and `new("...")` returns a pointer to that string. `client.Get` sends a request through your routes and middleware. The assertions check the status, the Inertia page component and a prop by its dot path. Each assertion returns the response, so you chain them.

Run only this package, with `-v` to see each test:

```bash
go test ./tests/feature -v
```

```text
...
=== RUN   TestTheLinksPageListsLinks
--- PASS: TestTheLinksPageListsLinks (0.01s)
=== RUN   TestGuestsAreSentToTheLoginPage
--- PASS: TestGuestsAreSentToTheLoginPage (0.00s)
PASS
ok  	app/tests/feature	0.100s
```

To see a failure, change the expected title to `"Go"` and run the test again:

```text
--- FAIL: TestTheLinksPageListsLinks (0.09s)
    links_test.go:21: Inertia prop "links.data.0.title" differs (-want +got):
          string(
        - 	"Go",
        + 	"The Go Programming Language",
          )
        
        the response is 200 OK
...
FAIL	app/tests/feature	0.096s
```

The message shows the file and line, what the test wanted, what it got, and then the response. Change the title back before you go on.

## Acting as a user and faking the queue

Posting a link needs a logged-in user. `client.ActingAs(&user)` returns a client whose requests come from that user. The test client also handles CSRF for you and follows redirects like a browser, so `AssertRedirect` checks where the form sent you.

Posting a link without a title dispatches the `FetchTitle` job. With `QUEUE_CONNECTION=sync`, that job would run during the test and fetch the real page from the internet. A test should not depend on the network, so fake the queue: `queuetest.New(client)` records dispatched jobs instead of running them. Add `net/url`, `go.laravel.com/db`, `go.laravel.com/queuetest` and `app/jobs` to the imports, then add two tests:

```go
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
```

`url.Values` is the form data. `AssertDatabaseHas` checks that a row with these values exists. `AssertPushed` takes a function that receives each recorded `FetchTitle` job and returns `true` for the one you expect; Go reads the job type from the function's parameter. `AssertNothingPushed` checks that a link with a title queues no job.

## Table-driven tests for validation

When several tests differ only in their input, Go developers write a table: a slice of cases and a loop. `t.Run` runs each case as a named subtest. Add this test:

```go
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
```

`AssertInvalidMessage` checks that the `url` field has an error that contains the text, such as "The url field is required.". Each case calls `tests.New(t)` with its own `t`, so each gets a fresh transaction.

>{notice} Do not name the slice `tests`, a common name in Go examples. It hides the `app/tests` package inside the function, and the build fails with `tests.New undefined (type []struct{...} has no field or method New)`.

## Votes and the delete policy

Two more tests check the vote button and the policy from the Authentication and Authorization chapter. Add `fmt` to the imports:

```go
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
```

`factories.Link.For("user", owner)` creates the link for a user you choose instead of a new one. Use the ID the factory returns rather than a fixed number like `1`, because IDs keep counting between tests.

## Testing a job and faking HTTP

A job can be tested on its own. `client.Attempt` runs one attempt of a job as a worker would, and `httpclienttest.New` fakes Laravel's HTTP client, so `FetchTitle` gets a prepared answer instead of calling go.dev. Create `tests/feature/fetch_title_test.go`:

```go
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
```

`Respond` takes a URL pattern, where `*` matches anything. The fake answers every request that matches, and the job saves the title as it would in production.

Mail has a fake too: `mailtest.New(client)` records email instead of sending it, and `AssertSent` or `AssertQueued` check it. The Going Further chapter uses it.

## Running some of the tests

Run the whole suite with `go test -count=1 -v ./tests/...`. `-count=1` tells Go to run the tests again instead of printing a cached result, which it does when nothing changed. The output has a `--- PASS` line for each of the nine tests and two subtests, and ends with an `ok` line for `app/tests/feature`. Nine tests run in about a tenth of a second, so run them before every commit and in your CI pipeline.

`-run` takes a pattern and runs only the tests whose names match it. A `/` picks a subtest:

```bash
go test ./tests/feature -run TestTheURLMustBeValid/missing -v
```

```text
=== RUN   TestTheURLMustBeValid
=== RUN   TestTheURLMustBeValid/missing
--- PASS: TestTheURLMustBeValid (0.03s)
    --- PASS: TestTheURLMustBeValid/missing (0.03s)
PASS
ok  	app/tests/feature	0.036s
```

The [testing documentation](https://laravel.com/go/docs/testing) lists every assertion.

## Summary

- `go test ./...` runs every test. Tests use a separate database, `links_test_1`, and each test runs in a transaction that is rolled back.
- `tests.New(t)` builds the app with test settings and returns a client. `Get`, `Post` and `Delete` send requests, and assertions such as `AssertOK`, `AssertRedirect`, `AssertInertia` and `AssertProp` check the answer.
- `client.Create` uses your factories, `ActingAs` logs a user in, and `AssertDatabaseHas` and `AssertDatabaseMissing` check rows.
- `queuetest.New` records jobs instead of running them, `httpclienttest.New` fakes outgoing HTTP requests, and `client.Attempt` runs a job directly.
- Table-driven tests loop over cases with `t.Run`. Do not call the slice `tests`. Use `-run` to pick tests and `-count=1` to skip the cache.

With the tests passing, the app is ready to leave your laptop, and the next chapter, Deployment, builds it into an image and runs it.
