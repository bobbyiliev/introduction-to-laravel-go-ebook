# Project Structure and Configuration

Before you write your own code, you need to know where it goes and how the app reads its settings. This chapter walks through the `links` folder, compares it with a Laravel PHP app, and adds the first two settings of the Links app. It starts from the app you created in the Your First App chapter, with the `links-db` container and `laravel dev` running.

## The folders

A Laravel Go app keeps its Go packages at the root of the project, where a Laravel PHP app has an `app/` folder. Each folder is one package, imported by the module name `app` plus the folder, such as `app/models`:

| Path | What it holds | In Laravel PHP |
|------|---------------|----------------|
| `main.go` | The program's entry point | `public/index.php`, `artisan` |
| `bootstrap/app.go` | The app's options: routes, middleware, database drivers, lists of migrations, jobs and commands | `bootstrap/app.php`, service providers |
| `routes/` | `web.go`, `api.go` and `channels.go` | `routes/web.php`, `api.php`, `channels.php` |
| `handlers/` | One package per resource, starting with `handlers/welcome` | `app/Http/Controllers` |
| `models/` | Model structs, starting with `models/user.go` | `app/Models` |
| `services/` | Your own settings and shared clients | `config/*.php`, `AppServiceProvider` |
| `commands/` | Console commands and the schedule | `app/Console`, `routes/console.php` |
| `jobs/`, `events/`, `listeners/` | Queued jobs, events and listeners | `app/Jobs`, `app/Events`, `app/Listeners` |
| `database/` | Migrations, seeders and factories, all in Go | `database/` |
| `resources/` | React pages in `js/pages`, `html/template` views in `views`, CSS | `resources/` |
| `public/`, `storage/` | Static files; files the app writes, such as logs | `public/`, `storage/` |
| `tests/` | `tests.go` and feature tests in `tests/feature` | `tests/` |
| `go.mod`, `go.sum` | The module `app` and its dependencies | `composer.json`, `composer.lock` |
| `.env`, `.env.example` | Your settings | `.env`, `.env.example` |

Three things are missing compared with Laravel PHP. There is no `config/` folder: settings come from `.env`, and the rare setting that needs code goes into `bootstrap/app.go`. There is no `vendor/` folder: Go keeps downloaded modules in a shared cache outside the project. And there is no automatic discovery. Laravel Go runs only the jobs, commands, listeners and migrations that a list in your code names, such as `jobs.All` in `jobs/jobs.go` or `commands.All` in `commands/commands.go`. The `make:job`, `make:command` and `make:migration` commands add new entries to these lists for you, and the book shows each list when you first need it.

## main.go and bootstrap/app.go

`main.go` is short:

```go
package main

import (
	laravel "go.laravel.com"

	"app/bootstrap"
)

func main() {
	laravel.Run(bootstrap.Options())
}
```

`laravel "go.laravel.com"` imports the framework's root package under the name `laravel`. `laravel.Run` builds the app from the options and then does one of two things: with no arguments it serves HTTP requests, and with a command name, such as `migrate`, it runs that console command. That is why the compiled binary is also your CLI: `./app migrate` in production does what `laravel migrate` does in development.

The options come from `bootstrap/app.go`. Here is its `Options` function, without the imports:

```go
func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Views: resources.Views,

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}
```

`laravel.Options` is a struct, and each field tells the framework about one part of your app: the route files and the `/up` health route, extra middleware for web routes (session login and Inertia), the views, the PostgreSQL driver, and the lists of migrations, seeders, commands, listeners and jobs. `Services` points at the function that builds your own services, which you use later in this chapter. In Laravel PHP, service providers and `bootstrap/app.php` share this work. Here it is one function you can read from top to bottom.

## The request lifecycle in short

A Laravel PHP app boots for every request. A Laravel Go app is built once, when the binary starts, and then serves many requests at the same time. At startup, `laravel.Run` reads `.env` and the environment into a typed `config.Config` struct, registers everything that `bootstrap.Options()` lists, and stops with a list of every problem it finds, such as an invalid setting. Then it calls `services.New` once and starts the HTTP server on `127.0.0.1:8000`.

For each request, the kernel wraps the standard `*http.Request` in a `*web.Request` and answers `/up` right away. Other requests pass the global middleware, the router finds the route, the `web` middleware group handles cookies, the session, CSRF and Inertia, and finally your handler returns a `*web.Response`. The response goes back out through the same middleware. The [request lifecycle guide](https://laravel.com/go/docs/lifecycle) has the details.

<!-- diagram: request-lifecycle: a request enters the kernel (health route /up answered here), passes the global middleware, the router and the web middleware group (cookies, session, CSRF, Inertia), reaches the handler, and the response travels back out through the same middleware -->

## Settings in .env

Laravel Go reads its settings from environment variables and from the `.env` file in the project root. A variable set in the real environment, for example by your server or your shell, wins over the same name in `.env`. The settings you change most:

| Variable | Default when unset | What it sets |
|----------|--------------------|--------------|
| `APP_NAME` | `Laravel` | The app's name |
| `APP_ENV` | `production` | The environment: `local`, `testing`, `staging` or `production` |
| `APP_DEBUG` | `false` | Whether error pages show details |
| `APP_URL` | `http://localhost` | The URL the app is served at |
| `APP_KEY` | none | The encryption key for cookies and sessions |
| `DATABASE_URL` | none | The database connection |
| `SERVER_PORT` | `8000` | The port the server listens on |

The new app's `.env` sets `APP_ENV=local`, `APP_DEBUG=true` and `APP_URL=http://localhost:8000`. Give the app its name. Open `.env` and change the first line:

```env
APP_NAME=Links
```

Make the same change in `.env.example`. That file is committed, so other developers and your future self can see which variables the app needs. With `laravel dev` running, saving `.env` restarts the server and the queue worker, and the terminal shows `[server] .env has changed`.

Your code reads a setting with `config.From`, passing the request `r` (or a `ctx` in a job or command). The `share` function at the bottom of `bootstrap/app.go` already does this, to send the app's name to every Inertia page:

```go
func share(r *web.Request) (inertia.Props, error) {
	return inertia.Props{
		"name":   config.From(r).App.Name,
		"status": r.Session().Get("status"),
	}, nil
}
```

`config.From(r)` returns the typed configuration, so `App.Name` is a struct field, and a typo such as `App.Nmae` does not compile. In Laravel PHP you would write `config('app.name')`. Ask the welcome page for its Inertia data as JSON to see the new name (`jq` formats the output; leave it out if you do not have it):

```bash
curl -s -H "X-Inertia: true" http://127.0.0.1:8000/ | jq -c .props
```

```text
{"errors":{},"head":["<title data-inertia=\"title\">Links</title>"],"laravelVersion":"0.3.0","name":"Links","status":null}
```

### APP_ENV and APP_DEBUG

`APP_ENV` tells the app where it runs. When it is not set, the app runs as `production`, so a server without a `.env` file is careful by default. For example, `migrate` asks for confirmation in production. Try it for one command, and press Enter to keep the default answer, `No`:

```bash
APP_ENV=production laravel migrate
```

```text
▲ The application is in production.
› Are you sure you want to run this command?
  No
● Command cancelled.
```

Without a terminal, such as in a deploy script, it stops with the same message. The `--force` flag skips the question, as you will do in the Deployment chapter. To check the environment in your own code, compare it with the constants in the `config` package:

```go
if config.From(r).App.Env == config.Local {
	// only on your machine
}
```

`APP_DEBUG=true` shows the error message and stack trace on error pages and reloads views without a restart. Always set it to `false` in production.

### APP_KEY and key:generate

`APP_KEY` encrypts cookies and sessions. `laravel new` already set one in your `.env`. When you clone the project on another machine, there is no `.env`, because Git ignores it. `key:generate` then creates `.env` from `.env.example` and writes a new random key:

```bash
laravel key:generate
```

```text
Application key set.
```

On a project that already has a key, it refuses and tells you about `--force`, because a new key logs out every user and makes encrypted data unreadable. Keep the key secret, and never commit `.env`.

## Your own settings in services/services.go

Settings for your own features live in `services/services.go`. In Laravel PHP you would add a file to `config/` and read it with `config()`. In Laravel Go you add a field to the `Services` struct and fill it in `New`, which Laravel calls once at startup with the environment.

The links index page will show 20 links per page. Make that number a setting. Open `services/services.go` and change the struct and `New`:

```go
type Services struct {
	// LinksPerPage is how many links the index page shows.
	LinksPerPage int
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		LinksPerPage: env.Int("LINKS_PER_PAGE", 20),
	}
}
```

`env.Int` reads the variable as a number and falls back to `20` when it is missing or empty. The `env` value also has `String`, `Bool`, `List` and `Require`, for a variable the app cannot start without. Leave the `From` function below as it is. Then add the variable under `APP_URL` in both `.env` and `.env.example`:

```env
LINKS_PER_PAGE=20
```

When you save, `laravel dev` rebuilds the app (`[server] services/services.go has changed`). A handler reads the value with `services.From(r).LinksPerPage`, as the Models and the Query Builder chapter does. Laravel checks every setting at startup. Set a wrong value for one command to see it:

```bash
LINKS_PER_PAGE=many laravel inspire
```

```text
config: LINKS_PER_PAGE is set to "many", which isn't a whole number
```

The app refuses to start, so a typo in production fails right away instead of later in a request. The variable from the shell also won over the `20` in `.env`. Without it, `laravel inspire` prints a quote from the starter's example command.

Every request, job and command shares the one `Services` value, so keep only shared things there: settings, and later API clients that are safe to use from many goroutines. Values for one request, such as the logged-in user, never go into it. The [services guide](https://laravel.com/go/docs/services) covers larger apps.

## Files for AI coding tools

Every new app includes instructions for AI coding agents. `AGENTS.md` describes the folders, the commands to test and check the code, and the conventions of a Laravel Go app. `CLAUDE.md` contains one line, `@AGENTS.md`, so tools that read either file get the same text. `.agents/skills/` holds eight skills that an agent loads when it works on one area, such as `database-and-models` or `testing-laravel-go-apps`.

The skills tell agents to read the documentation for your installed version instead of guessing. A script prints where that documentation is:

```bash
.agents/skills/writing-laravel-go-apps/scripts/docs-path.sh
```

```text
/go/pkg/mod/go.laravel.com@v0.3.0/docs
```

Your path differs, but the folder holds the same Markdown guides as the website. If you use an AI tool, add notes about your own app to `AGENTS.md` as it grows. If you do not, these files do no harm.

## The commands your app has

`laravel list` shows every console command of your app:

```bash
laravel list
```

```text
Laravel for Go

Usage: app [OPTIONS] <COMMAND>
...
  migrate               Run the pending migrations
  serve                 Serve the application
...
 make
  make:command          Create a command
  make:job              Create a queued job
  make:migration        Create a migration
...
 route
  route:list            List registered routes
...
```

The usage line says `app`, because these commands belong to your app's binary, and the `laravel` CLI builds and runs it for you. `laravel help key:generate` shows the options of one command. If the CLI is not installed, `go run . list` works too.

Coming from Artisan, notice the short `make` group. There is no `make:model`, `make:controller` or `make:test`: you create models, handlers and tests as plain Go files, and the following chapters show each one. `laravel dev` and `laravel new` are not in the list, because they belong to the CLI itself.

## Summary

- Go packages sit at the project root: `routes`, `handlers`, `models`, `services`, `commands`, `jobs`. There is no `config/` or `vendor/` folder and no automatic discovery.
- `main.go` calls `laravel.Run(bootstrap.Options())`, which serves HTTP or runs a command. `bootstrap/app.go` lists everything the app uses.
- The app is built once at startup and checks every setting before it serves a request.
- Settings come from `.env` and the environment; read them with `config.From(r)`. `APP_ENV` defaults to `production`, and `key:generate` creates `.env` and `APP_KEY` on a fresh clone.
- Your own settings go into `services/services.go`; Links now has `APP_NAME=Links` and `LINKS_PER_PAGE`.
- `AGENTS.md`, `CLAUDE.md` and `.agents/skills/` guide AI coding tools, and `laravel list` shows your app's commands.

You know where code goes, and in the next chapter, Routing and Handlers, you write the first routes and handlers of the Links app.
