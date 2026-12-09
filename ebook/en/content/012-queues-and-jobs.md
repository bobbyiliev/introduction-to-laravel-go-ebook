# Queues and Jobs

A queue lets your app finish slow work after the response has gone out. In this chapter, when someone posts a link without a title, a background job downloads the page and saves its `<title>`. You start from the Links app at the end of the Inertia and React chapter, with `laravel dev` running.

## Why queues

Downloading another website can take seconds, and the site may be down. If the `Store` handler did it, the user would wait for every slow page, and a dead site would turn into an error page. Instead, `Store` puts a job on a queue and redirects at once. A separate process, the queue worker, takes jobs from the queue and runs them. When a job fails, the worker can try it again later.

![The links.Store handler saves the link in the links table, pushes a FetchTitle job into the jobs table and redirects at once, and then the queue worker takes the job, fetches the linked page and updates the link's title in the links table](../assets/images/queue-flow.png)

Laravel Go has the same queue drivers as Laravel PHP. A new app uses the `database` driver, set by `QUEUE_CONNECTION=database` in `.env`. Jobs wait in the `jobs` table, and jobs that failed for good go to `failed_jobs`. The starter's `create_jobs_table` migration created both tables when you first ran `laravel migrate`.

## Creating a job

A job is a struct with a `Handle(ctx context.Context) error` method. Create one with the `make:job` command:

```bash
laravel make:job FetchTitle
```

```text
Job created at `jobs/fetch_title.go`.
```

The command writes a small file:

```go
package jobs

import "context"

type FetchTitle struct {
}

func (j FetchTitle) Handle(ctx context.Context) error {
	return nil
}
```

It also adds `FetchTitle{}` to the list in `jobs/jobs.go`:

```go
var All = []any{
	FetchTitle{},
}
```

`bootstrap/app.go` passes `jobs.All` to Laravel. The worker reads a job's type name from the queue and needs this list to turn it back into a Go value. If you write a job by hand, add it to `All` yourself, or the worker cannot run it.

## Fetching the title

Replace `jobs/fetch_title.go` with the full job:

```go
package jobs

import (
	"context"
	"html"
	"regexp"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclient"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/models"
)

// FetchTitle downloads a link's page and saves its <title> as the link's title.
type FetchTitle struct {
	Link models.Link `queue:"model"`
}

func (FetchTitle) JobOptions() queue.Options {
	return queue.Options{
		Tries:   3,
		Backoff: []time.Duration{5 * time.Second},
		Timeout: 30 * time.Second,
	}
}

var titleTag = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)

func (j FetchTitle) Handle(ctx context.Context) error {
	res, err := httpclient.EnsureSuccessful().Get(ctx, j.Link.URL)
	if err != nil {
		return err
	}

	match := titleTag.FindStringSubmatch(res.Text())
	if match == nil {
		return nil
	}

	title := strings.TrimSpace(html.UnescapeString(match[1]))

	return model.Update(ctx, &j.Link, db.Values{"title": title})
}
```

Step by step:

- **The job's data.** The queue stores a job's exported fields as JSON until a worker runs it. The `queue:"model"` tag stores only the link's ID, and the worker loads the row again before `Handle` runs, so the job always sees fresh data. This is `SerializesModels` from Laravel PHP. If the link was deleted in the meantime, the worker drops the job.
- **The context.** `Handle` gets a `ctx` instead of a request. It carries the app, so queries and HTTP requests work as in a handler, but there is no session and no logged-in user.
- **The HTTP client.** `httpclient.Get(ctx, url)` from `go.laravel.com/httpclient` is the `Http::get()` of Laravel Go, with a timeout built in. A 404 or 500 response is not an error by default; `EnsureSuccessful()` makes it one. `res.Text()` returns the body as a string.
- **The title.** A regular expression finds the text inside `<title>`. `(?is)` ignores case and lets `.` match new lines. `html.UnescapeString` turns `&amp;` into `&`. A page without a title is not a failure, so the job returns `nil`.
- **The update.** `model.Update` writes only the `title` column, as in the Models and the Query Builder chapter.
- **Options.** `JobOptions` replaces the `$tries`, `$backoff` and `$timeout` properties of a PHP job. This job gets three tries, waits 5 seconds before each retry and may run for 30 seconds. Without the method, a job runs once and is not retried.

Returning an error from `Handle` fails the attempt. There is no exception to throw.

## Dispatching the job

Open `handlers/links/links.go` and add `go.laravel.com/queue` and `app/jobs` to the imports. In `Store`, after `model.Create`, queue the job when the form had no title:

```go
	if link.Title == nil {
		if _, err := queue.Dispatch(r, jobs.FetchTitle{Link: link}); err != nil {
			return web.Fail(err)
		}
	}

	return web.RedirectRoute("links.index").With("status", "Link added.")
```

`queue.Dispatch` is `FetchTitle::dispatch($link)`. It stores the job in the `jobs` table and returns the job's ID, which this code does not need. Dispatch after `model.Create`, because the link needs its ID before the queue can store it.

## Running the worker

`laravel dev` already runs a worker next to the server; its lines start with `[queue]`, and it restarts when your Go code changes. Log in, post `https://go.dev` without a title, and watch the `laravel dev` output:

```text
[queue] jobs.FetchTitle  370.1ms
```

The page you land on may still show the URL, because the job ran after the redirect. Reload the page and the title is there. You can also check it in the database:

```bash
docker exec links-db psql -U postgres links -c "select id, title, url from links where url = 'https://go.dev'"
```

```text
 id |            title            |      url
----+-----------------------------+----------------
 32 | The Go Programming Language | https://go.dev
(1 row)
```

Outside `laravel dev` you run the worker yourself, as its own process: `laravel queue:work` during development, or `./app queue:work` with the built binary in production, as the Deployment chapter shows. To see it on its own, stop `laravel dev` with Ctrl+C and start only the web server with `laravel serve`. Post `https://www.postgresql.org` without a title. The job waits in the `jobs` table, because no worker is running:

```bash
docker exec links-db psql -U postgres links -c "select id, queue, attempts from jobs"
```

```text
 id |  queue  | attempts
----+---------+----------
  3 | default |        0
(1 row)
```

In a second terminal, run a worker that stops when the queue is empty:

```bash
laravel queue:work --stop-when-empty
```

```text
Processing jobs from `database:default`. Press Ctrl+C to stop.
jobs.FetchTitle  840.7ms
```

The link now has the title "PostgreSQL: The world's most advanced open source database". Without `--stop-when-empty`, the worker keeps waiting for new jobs until you press Ctrl+C. In a real terminal, the lines start with colored markers, such as `●` before "Processing" and `◆` before a job that succeeded.

## Retries and failed jobs

A job can fail. Post `https://links.invalid`, a domain that cannot exist, with `laravel dev` running again. The worker tries three times, 5 seconds apart, and then gives up (lines shortened):

```text
[queue] time=2026-12-09T17:37:32.001Z level=WARN msg="the job failed and will be retried: httpclient: the request to https://links.invalid failed: dial tcp: lookup links.invalid on 0.250.250.200:53: no such host" attempt=1 retry_in=5s job=app/jobs.FetchTitle ...
[queue] jobs.FetchTitle retrying  7.2ms
...
[queue] time=2026-12-09T17:37:44.096Z level=ERROR msg="httpclient: the request to https://links.invalid failed: ..." attempt=3 location=/root/links/jobs/fetch_title.go:33 type=*httpclient.ConnectionError job=app/jobs.FetchTitle ...
[queue] jobs.FetchTitle failed  14.7ms
```

The address in `lookup links.invalid on ...` is your own DNS server. The link keeps an empty title, and the job is now in `failed_jobs`. List the failed jobs:

```bash
laravel queue:failed
```

```text
ID                                    Queue             Job              Failed at
01a25be1-beaf-728f-93af-d4c4c425126f  database:default  jobs.FetchTitle  2026-12-09 17:37:44
```

After you fix the cause of a failure, push the job back onto the queue with its ID, or retry every failed job:

```bash
laravel queue:retry all
```

```text
Failed job `01a25be1-beaf-728f-93af-d4c4c425126f` retried.
```

The job keeps its ID and gets three new tries. This domain still does not exist, so it fails again and returns to `queue:failed`. `laravel queue:forget <id>` deletes one failed job, and `laravel queue:flush` deletes them all.

Watch out for `--stop-when-empty` with retries. While a job waits for its 5-second backoff, it does not count as available, so the worker sees an empty queue and exits after the first attempt. The job stays in the `jobs` table, and the next worker picks it up. To watch all three attempts, run a plain `laravel queue:work` and press Ctrl+C after the `failed` line.

## Other drivers

The `database` driver needs nothing beyond PostgreSQL and fits small and medium apps. For more jobs, set `QUEUE_CONNECTION=redis` and point `REDIS_URL` at a Redis server; your jobs do not change. Laravel Go also has drivers for Amazon SQS and Laravel Cloud, a `sync` driver that runs each job at once inside `Dispatch`, and `discard`, which drops jobs. The tests in the Testing chapter run with `sync`, which is why they fake the queue. The [queues docs](https://laravel.com/go/docs/queues) cover delays, chains, batches and worker options, and the [HTTP client docs](https://laravel.com/go/docs/http-client) cover headers, JSON and retries.

## Summary

- A job is a struct with a `Handle(ctx) error` method. `laravel make:job` creates it and adds it to `jobs.All`, which the worker needs.
- A `queue:"model"` field stores only the model's ID, and the worker loads the row again before `Handle` runs.
- `queue.Dispatch(r, job)` stores the job, and the worker runs it: `laravel dev` starts one, and `laravel queue:work` runs one on its own.
- `JobOptions` sets `Tries`, `Backoff` and `Timeout`. A failed job goes to `failed_jobs`, where `queue:failed` lists it and `queue:retry` sends it back.
- `httpclient` makes HTTP requests with a context; `EnsureSuccessful()` turns 4xx and 5xx responses into errors.

The queue is ready for more work, and the next chapter, Mail and Scheduling, uses it to send a weekly email with the top links.
