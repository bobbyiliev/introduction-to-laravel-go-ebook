# Mail and Scheduling

Most apps send email, and many have work that runs on a clock instead of on a request. In this chapter you send the Links weekly digest: an email with the top links of the week, built by a console command and sent every Sunday by the scheduler. You continue with the Links app from the Queues and Jobs chapter, with the database container running, because the digest emails go through the queue.

## Mailpit for development

While you develop, you do not want to send real email. Mailpit is a small mail server that accepts every email and shows it in a web page instead of delivering it. Run it in Docker next to the database:

```bash
docker run -d --name links-mail -p 1025:1025 -p 8025:8025 axllent/mailpit:v1.34.1
```

Port 1025 receives email over SMTP, the standard protocol for sending mail. Port 8025 serves the inbox at http://localhost:8025.

## Mailers and a small SMTP transport

A mailer is a named way to send email, and `MAIL_MAILER` in `.env` picks the default one. Laravel Go v0.3.0 includes `log` (writes each email to the log, the default in a new app), `resend` (the Resend API), `ses` (Amazon SES) and `failover` (tries `resend`, then `ses`). Laravel PHP also has an `smtp` mailer. At this version Laravel Go does not, so it cannot talk to Mailpit yet. A mailer is only a transport, though: any type with a `Send(ctx, *mail.Email) error` method. Go's standard library can send SMTP mail, so the transport is short. Create `mails/smtp.go`:

```go
package mails

import (
	"context"
	"net/smtp"

	"go.laravel.com/mail"
)

// SMTP sends email to an SMTP server without authentication,
// such as Mailpit in development.
type SMTP struct {
	Addr string
}

func (s SMTP) Send(ctx context.Context, email *mail.Email) error {
	message, err := email.MIME(ctx)
	if err != nil {
		return err
	}

	var to []string
	for _, list := range [][]mail.Address{email.To, email.CC, email.BCC} {
		for _, address := range list {
			to = append(to, address.Email)
		}
	}

	return smtp.SendMail(s.Addr, nil, email.From.Email, to, message)
}
```

Laravel renders and checks the email before it calls `Send`. `email.MIME(ctx)` returns the whole message, with headers, the HTML body and the text body, in the format SMTP servers expect. The loop collects every recipient address, and `smtp.SendMail` connects to the server and delivers the message. The `nil` argument means no login, which Mailpit does not need. Register the transport under the name `smtp`. Open `bootstrap/app.go`, add `"app/mails"` to the imports, and add a `Register` function after `Services` in the options:

```go
		Register: func(app *laravel.Registrar) error {
			app.Mailer("smtp", mails.SMTP{Addr: app.Env().String("MAIL_SMTP_ADDR", "127.0.0.1:1025")})

			return nil
		},
```

`app.Env()` reads `.env`, with a default when the variable is missing. In `.env` and `.env.example`, change `MAIL_MAILER=log` to these two lines. The existing `MAIL_FROM_ADDRESS` and `MAIL_FROM_NAME` set the sender, `hello@example.com` named after `APP_NAME`:

```env
MAIL_MAILER=smtp
MAIL_SMTP_ADDR=127.0.0.1:1025
```

>{notice} This transport has no login and no TLS encryption, so keep it for Mailpit. In production, use `resend` or `ses`, which need only their keys in the environment. The [mail documentation](https://laravel.com/go/docs/mail) explains both.

## The WeeklyDigest mailable

A mailable is a type for one kind of email, like a Mailable class in Laravel PHP. Its `Build` method returns a `mail.Message`. Create `mails/weekly_digest.go`:

```go
package mails

import (
	"go.laravel.com/mail"

	"app/models"
)

// WeeklyDigest lists the top links of the last seven days.
type WeeklyDigest struct {
	Links []models.Link
}

func (m WeeklyDigest) Build() mail.Message {
	return mail.Message{
		Subject: "This week's top links",
		View:    "mails.weekly-digest",
		Data:    m,
	}
}
```

`View` names the template `resources/views/mails/weekly-digest.html`, and `Data: m` passes the mailable itself, so the view reads `.Links`. Create the view:

```html
{{template "mail::layout" .}}

{{define "content"}}
<h1>This week's top links</h1>
<ol>
    {{range .Links}}
        <li><a href="{{.URL}}">{{.Title | default .URL}}</a> ({{.Votes}} votes)</li>
    {{end}}
</ol>
{{template "mail::button" (dict "Label" "See all links" "URL" (route "links.index"))}}
{{end}}
```

`mail::layout` is Laravel's email layout, with a header that shows `APP_NAME`, a footer and inline styles that work in mail clients. You fill its `content` block. `{{.Title | default .URL}}` shows the URL when a link has no title yet. `mail::button` draws a link styled as a button, and `dict` builds the values it needs. Laravel also generates a plain text version of the email from the same view. A mail view renders without a request, because email often goes out from a job or a command. `route` still works, and its URLs start with `APP_URL`.

`mail.To`, which names the recipients, takes any value with a `MailAddress` method. The starter's `User` model does not have one, so open `models/user.go`, import `go.laravel.com/mail` and add the method below. For an address that is not a model, use `mail.Addr("alex@example.com")`.

```go
// MailAddress lets you pass a user to mail.To.
func (u User) MailAddress() mail.Address {
	return mail.Address{Name: u.Name, Email: u.Email}
}
```

## A console command: links:digest

A console command is the Laravel Go version of an Artisan command. Create one; Laravel answers `` Command created at `commands/digest_links.go`. ``:

```bash
laravel make:command links:digest
```

The command adds `&DigestLinks{}` to the `All` list in `commands/commands.go`, so the app knows about it. The new file has a sample `--force` option and prints `Done.`. Replace the file with the real command:

```go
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
```

`Name` is what you type, and `Description` shows in `laravel list`. `Run` gets a `ctx` that carries the app, so queries work as in a handler. `date.Now(ctx)` returns the current time from Laravel's clock, which tests can move. `c` writes the output. `Queue` renders each email now and pushes it onto the queue, encrypted with your `APP_KEY`. A worker sends it and retries up to three times if the mail server fails. `Send` delivers right away and waits for the answer. Use `Queue` in handlers, so the page does not wait for the mail server.

Run the command. The seeder creates Alex and four other users; if you registered more, your number is higher:

```bash
laravel links:digest
```

```text
Queued the digest for 5 users.
```

If `laravel dev` is running, its queue worker sends the emails at once, and each shows as `[queue] laravel.mail.deliver  15.5ms`: queued mail uses one job name for every mailable. Without `laravel dev`, run `laravel queue:work --stop-when-empty` to send them. If Mailpit is not running, the worker logs `dial tcp 127.0.0.1:1025: connect: connection refused` and retries the job later.

## Reading the email in Mailpit

Open http://localhost:8025 to see the five emails, each with the HTML version and a text version. Mailpit also has an API, which is useful in scripts:

```bash
curl -s http://localhost:8025/api/v1/messages | jq -r '.messages[] | [.To[0].Address, .Subject] | @tsv'
```

```text
constance.leuschke@example.com	This week's top links
...
alex@example.com	This week's top links
```

The names come from the factory, so yours differ. Here is the text version of Alex's email, generated from the HTML view:

```text
Links: http://localhost:8000

This week's top links
=====================

1. Consequatur dolorem debitis amet odit ea quibusdam.: https://dolores.example.net (50 votes)
2. Saepe eos optio officia facilis aliquam veniam vero.: https://architecto.example.com (49 votes)
...
5. Corporis saepe odio occaecati sapiente placeat alias.: https://voluptas.example.com (40 votes)

See all links: http://localhost:8000/links

© Links. All rights reserved.
```

## The scheduler

In Laravel PHP you define the schedule in `routes/console.php`. In Laravel Go it is the `Schedule` function in `commands/schedule.go`. The starter runs the sample `inspire` command every hour. Replace that line with the digest:

```go
func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("links:digest").Weekly()
}
```

`Weekly()` means Sunday at midnight. All times are in UTC. To pick another time, use `WeeklyOn(time.Monday, "08:00")`, or `Daily()`, `Hourly()` and the other methods in the [scheduling documentation](https://laravel.com/go/docs/scheduling). `s.Call` runs a Go function instead of a command, and `s.Job` pushes a queued job.

`schedule:list` shows the tasks with their next run time, and `schedule:run` starts every task that is due in the current minute, then exits:

```bash
laravel schedule:list
laravel schedule:run
```

```text
Task          Schedule   Next run (UTC)
links:digest  0 0 * * 0  2026-12-13 00:00:00
No scheduled tasks are due.
```

`0 0 * * 0` is the same schedule as a cron expression. To see a task run without waiting for Sunday, change `Weekly()` to `EveryMinute()` for a moment. Then `laravel schedule:run` prints `links:digest  23.3ms` and the digest goes out. Change it back afterwards.

`laravel dev` does not run the scheduler. In development, run `laravel schedule:work` in a second terminal. It prints `Running scheduled tasks every minute. Press Ctrl+C to stop.` and runs the due tasks at the start of every minute.

On a server you use the built binary, `./app`, instead of `laravel`, and one cron entry that runs the scheduler every minute:

```text
* * * * * cd /path/to/links && ./app schedule:run >> /dev/null 2>&1
```

This is the same single line you add for Laravel PHP, with `./app` in place of `php artisan`. The Deployment chapter shows how to run the scheduler in Docker, where `schedule:work` replaces cron.

## Summary

- Mailpit catches email in development: SMTP on port 1025 and an inbox at http://localhost:8025.
- Laravel Go v0.3.0 has `log`, `resend`, `ses` and `failover` mailers and no SMTP mailer. A transport is any type with a `Send` method, registered with `app.Mailer` in `bootstrap/app.go`.
- A mailable's `Build` returns a `mail.Message` with a view based on `mail::layout`. Add `MailAddress` to `User` so `mail.To(user)` works.
- `mail.To(...).Queue(ctx, ...)` queues the email, and a worker sends it as `laravel.mail.deliver`. `Send` delivers at once.
- `laravel make:command` creates a command and registers it. The schedule lives in `commands/schedule.go`, `schedule:work` runs it in development, and a cron line with `./app schedule:run` runs it in production.

The app now posts links, fetches titles and sends a weekly email, so it is time to check it all automatically in the next chapter, Testing.
