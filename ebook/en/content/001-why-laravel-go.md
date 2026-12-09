# Why Laravel Go

Laravel Go is the Laravel framework written in Go. It keeps the ideas you know from Laravel PHP, such as routes, models, migrations, queues and the `laravel` command, and runs them as a compiled Go program. This chapter explains where Laravel Go comes from, what is the same and what is different, and what you build in this book.

## Three editions of Laravel

In December 2026 the Laravel team released two new editions of the framework:

- **Laravel Rust**, first beta on December 1, 2026.
- **Laravel Go**, first beta on December 2, 2026.

Both are written by Taylor Otwell and the Laravel team, and both are open source under the MIT license, like Laravel PHP. Laravel PHP keeps being developed. In his [letter to the Laravel community](https://laravel.com/blog/a-letter-to-the-laravel-community), Taylor Otwell wrote that Laravel PHP "is not going anywhere, and it is not entering maintenance mode", and that both frameworks will be developed in parallel.

The three editions share the same philosophy and most of the same names, but they are separate frameworks. Laravel Go rebuilds Laravel in the style that Go developers expect, on top of Go's standard `net/http` package.

One `laravel` command creates all three. When you run `laravel new`, it asks which language you want, or you pass a flag:

```bash
laravel new --help
```

```text
Create a Laravel application

Usage: laravel new [OPTIONS] [NAME]

Arguments:
  [NAME]  The application's directory name

Options:
      --php   Use Laravel for PHP without asking
      --rust  Use Laravel for Rust without asking
      --go    Use Laravel for Go without asking
  -h, --help  Print help
...
```

This book uses `laravel new links --go`. The installation steps are in the Your First App chapter.

## Why Go

Go is a compiled, statically typed language made at Google. A few of its properties matter for web applications:

- **One binary.** `go build` turns your whole application, including its migrations and views, into a single file. A server needs that file, your `.env` settings and your built frontend assets. It does not need PHP, PHP-FPM or Composer.
- **Many requests at once.** Each request runs in a goroutine, a lightweight thread managed by Go. While one request waits for the database, the same process keeps serving others.
- **Types checked before the code runs.** The compiler catches a typo in a field name or a wrong argument type before the code reaches production.
- **Fast builds.** Go compiles quickly, so the edit, build and reload loop stays short.

Laravel also has a Rust edition, so you can choose. In the Laravel blog post that [introduced Laravel Go](https://laravel.com/blog/introducing-laravel-for-go), Taylor Otwell describes the trade: compared with Laravel Rust, Laravel Go gives up a little raw top speed and some of Rust's macro syntax, and in return you get much faster compile times, less disk space and simpler syntax. If you have never used either language, Go is the smaller one to learn.

## What stays the same

If you know Laravel PHP, most of the map is familiar:

- Routes live in `routes/web.go` and `routes/api.go`, with names, groups and middleware.
- Handlers play the role of controllers. They live in packages such as `handlers/links`.
- Models map to tables, with a query builder, relationships, eager loading, factories and seeders.
- Validation rules, CSRF protection, sessions, authentication and authorization are built in.
- Queues, jobs, mail, the scheduler and console commands work the way you expect.
- New apps come with Inertia, React, TypeScript, Tailwind and Vite, like the Laravel PHP starter kits.
- The `laravel` command runs the app's commands: `laravel migrate`, `laravel route:list`, `laravel make:migration` and so on, in the same way you use `php artisan`.

A route shows how close the two are. In Laravel PHP:

```php
Route::get('/links', [LinkController::class, 'index'])->name('links.index');
```

In Laravel Go:

```go
route.Get("/links", links.Index).Name("links.index")
```

## What changes

Some things work differently, and you will meet them early:

| Laravel PHP | Laravel Go |
|-------------|------------|
| PHP runs your files on each request | Go compiles the app into one binary; `laravel dev` rebuilds it when you save |
| Blade templates | Go's `html/template`, or React pages through Inertia |
| Facades and a service container find things for you | You pass things in explicitly; shared clients live in `services/services.go` |
| Exceptions with `try` and `catch` | Functions return an `error` value that you check |
| Migrations have `up` and `down` | Migrations run forward only; to undo a change you write a new migration |
| Composer packages | Go modules; PHP packages do not run in Laravel Go |
| `php artisan` | `laravel` in development, and `./app` for the built binary in production |
| Pest or PHPUnit | `go test` |

Laravel Go also asks you to list some things yourself. A new job, console command or event listener goes into a list in your code, because the framework does not scan your folders. The `make` commands add some of these entries for you. The book shows each list when you first need it.

The missing Composer ecosystem is the biggest practical change. Livewire, Filament and the many other PHP packages you may use today do not work here. Laravel Go has many of the same features built in, and the Go ecosystem has its own libraries, but if your project depends on a specific PHP package, check for a Go equivalent first.

## Performance, in Laravel's own numbers

Laravel says that Laravel Go gives "an order-of-magnitude jump in performance over Laravel PHP", and that Laravel Rust runs 18 times faster than Laravel PHP. These are Laravel's own numbers, from its [benchmark post](https://laravel.com/blog/laravel-rust-benchmark) on its own Laravel Cloud platform:

- With traffic rising to 2,000 requests per second, the best 10-second window without errors was 97 requests per second for Laravel PHP, 1,294 for Laravel Go and 1,774 for Laravel Rust.
- At a steady 50 requests per second, response times were similar for all of them. The difference was CPU: about 52 percent for Laravel PHP against single digits for the compiled apps.
- On a laptop, a cold build took about 8.7 seconds for Laravel Go and 19.4 seconds for Laravel Rust. Small rebuilds took about a second for both.

The benchmark apps were small on purpose: two API endpoints that read from a small MySQL database. Your app will give different numbers. Use them as a rough guide to how much less server capacity the same traffic needs.

## Beta status

This book uses Laravel Go v0.3.0. The 0.x versions are betas, and the documentation says it plainly: releases before 1.0 may include breaking changes to APIs and configuration. In practice that means:

- A function or option used in this book may be renamed in a later release.
- Upgrade on purpose, one version at a time, and read the upgrade notes first. The Going Further chapter shows how.
- If a command in the book fails on a newer version, check the [Laravel Go documentation](https://laravel.com/go/docs/installation) for that version.

The documentation for your exact version also ships inside the framework's Go module, so you can read it offline. Once Go has downloaded the framework, the pages are in `$(go env GOMODCACHE)/go.laravel.com@v0.3.0/docs`.

## When to stay on Laravel PHP

Laravel Go is a good fit for new projects where performance, server cost or a single deployable binary matter, and for teams that want to learn Go. Laravel PHP is still the better choice in many cases:

- You have a working Laravel PHP app. Rewriting it costs time and adds risk, and Laravel PHP keeps getting updates.
- Your app depends on PHP packages such as Livewire or Filament.
- Your team knows PHP well and has no time to learn a new language now.
- You need a framework with a stable 1.0 release and years of answers online.
- Your hosting only supports PHP.

You do not have to pick one for everything. You can keep your PHP apps and try Laravel Go on a new, small service first. Learning it with a small project, as this book does, is a good way to decide.

## What you build in this book

You build **Links**, a small link-sharing site, step by step from an empty app to a deployed one:

- Users register, log in and post links to pages they like.
- Logged-in users vote on links.
- When someone posts a link, a queued job fetches the page and saves its title.
- Once a week, a scheduled command emails a digest of the top links.
- Tests check the pages, the forms and who may do what.
- At the end you build the app into one binary and run it with Docker next to PostgreSQL.

![The browser talks to the web server of the Links app, which has the routes, handlers and models, and the same binary also runs a queue worker that fetches page titles and sends email and a scheduler that starts the weekly digest email, all three using PostgreSQL](../assets/images/links-app-overview.png)

Along the way you use the parts of Laravel Go that most apps need: routing, views, validation, migrations, models, authentication, Inertia with React, queues, mail, scheduling and testing. Each chapter starts from the code at the end of the previous one.

You need a computer with macOS, Linux or Windows, a terminal and Docker for the PostgreSQL database. You do not need to know Go yet. You need a little Laravel PHP: if you have written a route, a controller, a Blade view and an Eloquent model, you are ready.

## Summary

- Laravel Go is the Go edition of Laravel, released as a beta on December 2, 2026, one day after Laravel Rust. Laravel PHP keeps being developed.
- Routes, handlers, models, validation, queues, mail and the `laravel` command feel familiar. The app compiles to one binary, uses `html/template` or Inertia instead of Blade, passes dependencies explicitly, returns errors instead of throwing exceptions and runs migrations forward only.
- Laravel reports large speed and CPU gains over Laravel PHP in its own benchmarks. Your results depend on your app.
- Version 0.x is a beta and may change. PHP packages do not run in Laravel Go.
- In this book you build Links, a link-sharing site with votes, a queued job, a weekly email, tests and a Docker deployment.

Before you write Laravel Go code, you need enough Go to read it, and that is what the next chapter, Go for Laravel Developers, teaches.
