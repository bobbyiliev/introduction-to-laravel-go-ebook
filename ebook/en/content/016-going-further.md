# Going Further

The Links app now covers what most web apps need. Laravel Go has more, and this chapter gives a short, working tour of five features you are likely to want next: background work after the response, durable workflows, running queries at the same time, feature flags and broadcasting. It ends with how to upgrade Laravel Go as new versions come out. You continue with the Links app from the Deployment chapter, in development, with the database and Mailpit containers running.

## Two new tables

Workflows and feature flags keep their data in tables that the framework defines. Create two migrations and run them:

```bash
laravel make:migration create_features_table
laravel make:migration create_workflow_tables
```

`make:migration` guesses a table from the name and writes a `schema.Create` call. Replace the body of `createFeaturesTable` with `return feature.CreateTable(ctx)` and the body of `createWorkflowTables` with `return workflow.CreateTables(ctx)`, and import `go.laravel.com/feature` and `go.laravel.com/workflow` in those files. The second helper creates five tables, such as `workflow_runs` and `workflow_steps`. Then `laravel migrate` creates the tables:

```text
Migrating `2026_12_09_173000_create_features_table`...
Migrating `2026_12_09_173002_create_workflow_tables`...
2 migrations ran.
```

## Work after the response with r.Background

A new user should get a welcome email, but the registration page should not wait for the mail server. `r.Background` runs a function after the handler returns. Open `handlers/registrations/registrations.go`, add `context` and `go.laravel.com/mail` to the imports, and add this to `Store`, after `auth.Login`:

```go
	// The welcome email does not need to hold up the response.
	r.Background(func(ctx context.Context) error {
		return mail.To(user).Send(ctx, mail.Message{
			Subject: "Welcome to Links",
			Text:    "Thanks for joining Links, " + user.Name + ".",
		})
	})
```

A `mail.Message` is a mailable on its own, so a one-off email needs no new type. Use the `ctx` the function receives, not `r`: the request's context ends when the response is sent. Laravel reports an error the function returns, and the server waits for background work when it shuts down. A plain `go func()` would have neither, and its panic would stop the server. Background work is not stored, though, so a crash loses it and a failure is not retried. Use `Queue` for email that must arrive.

## Durable workflows

Three days after someone registers, Links should remind them to share a link if they have not posted one yet. A delayed job could do that, but a workflow lets you write the whole process as one Go method that sleeps for days. Laravel saves the result of each step, so the run survives deploys and worker restarts, and no worker waits while it sleeps. Create `workflows/onboarding.go`:

```go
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
```

The workflow's fields are its input, stored as JSON. A queue worker runs `Handle` from the top each time the run wakes up. `run.Step` runs a function once, saves its result under the step's name, and returns the saved result on later runs. `run.Do` is the same for a step that returns only an error. Because `Handle` runs again and again, do every query, HTTP call and email inside a step, never directly in `Handle`.

Like jobs, workflows go into a list. Create `workflows/workflows.go` with the line `package workflows` and the list `var All = []any{Onboarding{}}`. In `bootstrap/app.go`, import `app/workflows` and add `Workflows: workflows.All,` after `Jobs: jobs.All,`. Then start a run in the registration handler, after the background email. Import `go.laravel.com/workflow` and `app/workflows`:

```go
	if _, err := workflow.Start(r, workflows.Onboarding{UserID: user.ID}); err != nil {
		return web.Fail(err)
	}
```

With `laravel dev` running, register `Jo Park` with `jo@example.com` at http://localhost:8000/register. The page answers in about 0.2 seconds, Mailpit shows the "Welcome to Links" email, and the queue worker starts the run, which goes to sleep (`[queue] laravel.workflow.advance  10.4ms`). `laravel workflow:list` lists the runs with their IDs, and `workflow:show` shows one:

```bash
laravel workflow:show 01a25bdb-8914-7301-ba9f-1247e049cf87
```

```text
Run       01a25bdb-8914-7301-ba9f-1247e049cf87
Workflow  workflows.Onboarding
Status    waiting
...
Wakes     2026-12-12 17:30:45

Kind   Name     Status   Tries  Took  Error
sleep  sleep 1  pending
```

A sleeping run shows as `waiting`, while the docs and the test helper call it sleeping. In production, schedule `workflow:recover` and `workflow:prune` as the [workflows documentation](https://laravel.com/go/docs/workflows) describes.

You do not have to wait three days to test it. `workflowtest.Start` runs the workflow until it sleeps, `client.Travel` moves the test's clock three days ahead, `run.Advance` wakes the run as a worker would, and `mailtest.New` records email so `AssertSent` can check the nudge. Create `tests/feature/going_further_test.go` with this test. The file starts with `package feature_test` and imports `testing`, `time`, `go.laravel.com/mail`, `go.laravel.com/mailtest`, `go.laravel.com/workflowtest`, `app/database/factories`, `app/tests` and `app/workflows`:

```go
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
```

## Running queries at the same time

Go runs code concurrently with goroutines, and the `task` package wraps them so errors and cancellation work the Laravel way. `task.Both` runs two functions at the same time and returns both results. Create `handlers/stats/stats.go` for a small API endpoint:

```go
package stats

import (
	"context"

	"go.laravel.com/model"
	"go.laravel.com/task"
	"go.laravel.com/web"

	"app/models"
)

// Show counts links and users at the same time.
func Show(r *web.Request) *web.Response {
	links, users, err := task.Both(r,
		func(ctx context.Context) (int, error) { return model.Query[models.Link]().Count(ctx) },
		func(ctx context.Context) (int, error) { return model.Query[models.User]().Count(ctx) },
	)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]int{"links": links, "users": users})
}
```

If one function fails, `task.Both` returns its error and cancels the other. Add the route to `routes/api.go`, with `app/handlers/stats` in the imports:

```go
	route.Get("/stats", stats.Show).Name("api.stats")
```

`curl -s http://localhost:8000/api/stats` now answers `{"links":30,"users":6}`. Two counts are fast anyway, but the pattern pays off when a page calls two slow APIs, and `task.Run` takes any number of functions, as the [tasks documentation](https://laravel.com/go/docs/tasks) shows. Add a test to `tests/feature/going_further_test.go`. The link factory creates a user for each of the two links, so it expects two users:

```go
func TestTheStatsCountLinksAndUsers(t *testing.T) {
	client := tests.New(t)
	client.CreateMany(2, factories.Link)

	client.GetJSON("/api/stats").AssertOK().AssertJSON(map[string]int{"links": 2, "users": 2})
}
```

## Feature flags

A feature flag turns a feature on for some users and off for others, so you can try it on a few people first. Laravel PHP has the Pennant package for this. Links tries a vote button on the link details page for half of the users. Create `features/features.go`:

```go
package features

import (
	"context"

	"go.laravel.com/feature"
	"go.laravel.com/lottery"

	"app/models"
)

// VoteOnDetails shows a vote button on the link details page,
// for one user in two while we try it out.
var VoteOnDetails = feature.Define("vote_on_details", func(ctx context.Context, user *models.User) (bool, error) {
	return lottery.Odds(1, 2).Draw(ctx), nil
})

var All = []feature.Definition{VoteOnDetails}
```

The function runs on the first check for each user, and Laravel stores the answer in the `features` table, so a user keeps the same result on every visit. In `bootstrap/app.go`, import `app/features` and add `Features: features.All,`. Checking a feature that is not in that list panics. A user needs a key to store values under. Open `models/user.go`, import `go.laravel.com/feature`, and add:

```go
// FeatureScope is the key that feature flags store this user's values under.
func (u *User) FeatureScope() string {
	return feature.KeyOf("User", u.ID)
}
```

In `resources/views/links/show.html`, add the button after the line with the votes. The `feature` view function checks the flag for the logged-in user:

```html
{{if feature "vote_on_details"}}
    <form method="POST" action="{{route "links.vote" "link" .ID}}" class="mt-4">
        {{csrfField}}
        <button type="submit" class="rounded-md border border-gray-300 px-2 text-sm">▲ Vote</button>
    </form>
{{end}}
```

After Jo and Alex each open http://localhost:8000/links/2 twice, `select name, scope, value from features` in `psql` shows one value per user:

```text
      name       | scope  | value 
-----------------+--------+-------
 vote_on_details | User|6 | true
 vote_on_details | User|1 | false
```

Jo sees the button and Alex does not. Guests never see it: without a user, `feature` returns false. In handlers, check a flag with `feature.For(user).Active(r, features.VoteOnDetails)`. The [feature flags documentation](https://laravel.com/go/docs/feature-flags) also covers values other than true and false, and tests.

## Broadcasting and Reverb

Broadcasting sends your events to the browser over a WebSocket, so a page updates without a reload, for example when a link gets a new vote. Laravel Go publishes the events to Reverb, Laravel's WebSocket server, and the page listens with Laravel Echo, as in Laravel PHP. `laravel reverb:start` runs a Reverb server for development, and in production you use managed Reverb on Laravel Cloud or another Pusher-compatible service. It needs a running server and JavaScript in the browser, so this book does not build it; the [broadcasting documentation](https://laravel.com/go/docs/broadcasting) walks through a full example.

## Upgrading Laravel Go

Laravel Go is in beta, so new versions come often and may change APIs. `go.mod` shows the version you use, and Go lists the published ones:

```bash
go list -m -versions go.laravel.com
```

```text
go.laravel.com v0.1.0 v0.1.1 v0.1.2 v0.2.0 v0.3.0
```

Upgrade one step at a time, on a branch:

1. Read the [upgrading guide](https://laravel.com/go/docs/upgrading). Each release also ships `docs/upgrade.md` inside the module, with every breaking change, what to search for, and before and after examples. v0.3.0, for example, removed maintenance mode and changed the CSRF error from 419 to 403.
2. Update the module with `go get go.laravel.com@latest`, or name a version such as `@v0.3.0`, then run `go mod tidy`.
3. Apply the changes from `upgrade.md` that affect your code. The compiler finds renamed functions for you.
4. Run `gofmt -l .`, `go vet ./...` and `go test ./...`, then try the app with `laravel dev`. Update the `laravel` CLI too, with the install command from the Your First App chapter.

Your app also has instructions for AI coding agents, described in the Project Structure and Configuration chapter. One of its skills, `upgrading-laravel-go` in `.agents/skills`, follows these same steps when you ask your agent to "Upgrade Laravel to the latest version". Read its changes and run the tests yourself before you deploy. Your tests from the Testing chapter are what make an upgrade safe.

## Summary

- `r.Background` runs work after the response, such as a welcome email, with its own `ctx`. It is not retried; use the queue for work that must happen.
- A workflow is one `Handle` method with `run.Sleep`, `run.Step` and `run.Do`. It needs `workflow.CreateTables`, the `Workflows` option and a queue worker, and `workflowtest` tests it with a moved clock.
- `task.Both` and `task.Run` run functions at the same time and stop the others on the first error.
- `feature.Define` with `lottery.Odds` rolls a feature out to some users, stored per user in the `features` table. Broadcasting with Reverb pushes events to the browser.
- To upgrade, read the upgrading guide and `docs/upgrade.md`, run `go get go.laravel.com@<version>`, and run your tests.

The appendix that follows, Laravel PHP to Laravel Go, puts the names from this book next to the Laravel PHP ones you already know.
