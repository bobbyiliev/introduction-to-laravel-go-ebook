# Appendix: Laravel PHP to Laravel Go

This appendix puts the Laravel PHP names you know next to the Laravel Go names used in this book. The right column of each table names the chapter that explains them. The Go names are from Laravel Go v0.3.0, and a later beta may rename some of them.

## The command line

The `laravel` CLI builds your app and runs its commands in development, and the built binary, `./app`, runs the same commands on a server. Laravel Go has three generators; everything else is a Go file you create by hand.

| Laravel PHP | Laravel Go (Your First App, Project Structure and Configuration) |
|-------------|------------|
| `laravel new` and pick PHP | `laravel new links --go` |
| `php artisan serve`, `composer run dev` | `laravel serve`, or `laravel dev` for the server, a queue worker and Vite |
| `php artisan list`, `php artisan help migrate` | `laravel list`, `laravel help migrate` |
| `php artisan migrate` | `laravel migrate`, or `./app migrate --force` on a server |
| `php artisan route:list`, `key:generate` | `laravel route:list`, `laravel key:generate` (`--show` only prints a key) |
| `php artisan queue:work`, `schedule:run` | `./app queue:work`, `./app schedule:run` (`laravel ...` in development) |
| `php artisan tinker` | Not in `laravel list` in v0.3.0 |
| `php artisan down` and `up` | Removed in v0.3.0; take the app offline at your load balancer |
| `config:cache`, `route:cache` | Not needed; the binary reads settings and routes once at startup |
| `make:migration` | `laravel make:migration create_links_table`, which adds it to `All` |
| `make:job` | `laravel make:job FetchTitle`, which adds it to `jobs.All` |
| `make:command` | `laravel make:command links:digest`, which adds it to `commands.All` |
| `make:model`, `make:controller`, `make:request`, `make:policy`, `make:factory`, `make:seeder`, `make:mail`, `make:test` | None; write the file in `models/`, `handlers/`, `policies/`, `database/`, `mails/` or `tests/feature/` |

## Project layout

Go packages sit at the project root, one folder per package, imported as `app/models`, `app/jobs` and so on. Nothing is discovered: jobs, commands, migrations, seeders, workflows and feature flags run only when a list such as `jobs.All` names them.

| Laravel PHP | Laravel Go (Project Structure and Configuration) |
|-------------|------------|
| `artisan`, `public/index.php` | `main.go`, which calls `laravel.Run(bootstrap.Options())` |
| `bootstrap/app.php`, service providers | `bootstrap/app.go`, a `laravel.Options` struct |
| `config/*.php`, `AppServiceProvider` | `.env` and `services/services.go` |
| `app/Http/Controllers`, `app/Http/Requests` | `handlers/links`, `handlers/sessions`, with form structs such as `NewLink` inside |
| `app/Models`, `app/Policies`, `app/Jobs`, `app/Mail` | `models/`, `policies/`, `jobs/`, `mails/` |
| `app/Console/Commands`, `routes/console.php` | `commands/`, `commands/schedule.go` |
| `database/migrations/*.php`, `DatabaseSeeder` | `database/migrations/*.go` in `migrations.All`, seeders in `seeders.All` |
| `resources/views/*.blade.php` | `resources/views/*.html` |
| `tests/Feature` | `tests/feature/*_test.go` |
| `composer.json`, `composer.lock`, `vendor/` | `go.mod`, `go.sum`, Go's shared module cache |

## Routes

| Laravel PHP | Laravel Go (Routing and Handlers) |
|-------------|------------|
| `routes/web.php`, `routes/api.php` | `routes/web.go`, `routes/api.go` (served under `/api`) |
| `Route::get('/links', [LinkController::class, 'index'])->name('links.index')` | `route.Get("/links", links.Index).Name("links.index")` |
| `Route::post`, `put`, `patch`, `delete` | `route.Post`, `Put`, `Patch`, `Delete` |
| `{link}` and `$request->route('link')` | `{link}` and `r.PathValue("link")` or `r.PathInt("link")` |
| `Route::redirect('/', '/links')` | `route.Redirect("/", "/links")` |
| `Route::middleware('auth')->group(...)` | `route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) { ... })` |
| `Route::prefix('admin')->name('admin.')` | `route.Prefix("/admin").Name("admin.")` |
| `route('links.show', $link)` | `urls.Route(r, "links.show", "link", 2)` |

## Handlers and responses

| Laravel PHP | Laravel Go (Routing and Handlers) |
|-------------|------------|
| `public function index(Request $request)` in a controller | `func Index(r *web.Request) *web.Response` in `package links` |
| Constructor injection and facades | `config.From(r)`, `services.From(r)`, and packages such as `model` |
| Route model binding, `Link $link` | `link, err := model.FromRoute[models.Link](r, "link")` |
| `abort(404)`, or an exception | `web.Abort(http.StatusNotFound)`, or `if err != nil { return web.Fail(err) }` |
| `return 'text';`, `response()->json($links)` | `web.Text("...")`, `web.JSON(links)` |
| `view('links.show', ['link' => $link])` | `web.View("links.show", link)` |
| `redirect('/links')`, `back()`, `redirect()->route(...)` | `web.Redirect("/links")`, `web.Back()`, `web.RedirectRoute("links.show", "link", 1)` |
| `response($body, 202)`, `->header(...)` | `.WithStatus(http.StatusAccepted)`, `.WithHeader("Cache-Control", "no-store")` |
| `Inertia::render('Links/Index', [...])` | `inertia.Render("Links/Index", inertia.Props{"links": items})` (Inertia and React) |
| `HandleInertiaRequests::share()` | The `share` function in `bootstrap/app.go` |

## Requests and validation

| Laravel PHP | Laravel Go (Requests and Validation) |
|-------------|------------|
| A `FormRequest` class with `rules()` | A struct such as `NewLink` with `json` tags and `func (f *NewLink) Rules() validation.Rules` |
| `'url' => ['required', 'url', 'max:2048']` | `rule.Field(&f.URL, rule.Required, rule.URL, rule.Max(2048))` |
| `nullable` | A pointer field, such as `Title *string` |
| `email`, `min:8`, `in:a,b`, `confirmed` | `rule.Email`, `rule.Min(8)`, `rule.In("a", "b")`, `rule.Confirmed` |
| `unique:users,email`, `exists:...` | `model.Unique[models.User]()`, `model.Exists` |
| Lowercasing in `prepareForValidation()` | A `transform:"lowercase"` tag |
| `$request->validated()`, a redirect back or a 422 | `form, err := r.Validate[NewLink]()`, then `web.Fail(err)` on error |
| `$request->all()`, `$request->query()` | `r.Bind[NewLink]()` (no rules), `r.Query[Filters]()` |
| `$fillable` | Copy fields from the form struct into the model; never validate into a model |

## Blade and html/template

`.` is the current value, and functions take their arguments after the name, with no operators such as `>`.

| Blade | html/template in Laravel Go (Views and Templates) |
|-------|-----------------------------|
| `{{ $link->title }}` | `{{.Title}}` |
| `{{-- note --}}`, `{!! $html !!}` | `{{/* note */}}`, a `template.HTML` value from the handler |
| `@if ($link->votes > 10)` | `{{if gt .Votes 10}}` ... `{{end}}` |
| `@foreach ($links as $link)` ... `@empty` | `{{range .Links}}` ... `{{else}}` ... `{{end}}` |
| `{{ $link->title ?? $link->url }}` | `{{.Title \| default .URL}}` |
| `@extends('layout')`, `@yield('content')`, `@section('content')` | `{{template "layout" .}}`, `{{block "content" .}}{{end}}`, `{{define "content"}}` ... `{{end}}` |
| `@include('links.card')` | `{{template "links.card" .}}` |
| A `<title>` section | `{{define "head"}}{{head "Top links"}}{{end}}` |
| `{{ route('links.show', $link) }}` | `{{route "links.show" "link" .ID}}` |
| `@csrf`, `@method('DELETE')` | `{{csrfField}}`, `{{methodField "DELETE"}}` |
| `@vite('resources/css/app.css')`, `config('app.name')` | `{{vite "resources/css/app.css"}}`, `{{config.App.Name}}` |
| `old('url')`, `@error('url')` | `{{old "url"}}`, `{{with error "url"}}{{.}}{{end}}` |
| `session('status')` | `{{with session "status"}}{{.}}{{end}}` |
| `@auth` ... `@else` ... `@endauth` | `{{with user}}` ... `{{else}}` ... `{{end}}` |
| `@can('delete', $link)` | `{{if can (deleteLink .)}}`, with `deleteLink` in `ViewFuncs` |
| `@feature('vote_on_details')` | `{{if feature "vote_on_details"}}` (Going Further) |
| `$link->created_at->diffForHumans()` | `{{forHumans .CreatedAt}}` |
| `{{ $links->links() }}` | `{{template "pagination::links" .Links}}` |

## Eloquent, models and the query builder

Pass the request `r` to run a query, or the `ctx` in jobs and commands.

| Laravel PHP | Laravel Go (Models and the Query Builder) |
|-------------|------------|
| `class Link extends Model`, `$table` | `type Link struct { ... }`, and a `TableName()` method if needed |
| `$casts`, nullable and default columns | Typed fields, a pointer such as `*string` for `NULL`, a `db:",default"` tag |
| `belongsTo(User::class)` | `User *User` with the tag `model:"belongs_to"` |
| `Link::query()->get()` | `model.Query[models.Link]().Get(r)` |
| `->where('votes', '>', 40)`, `->whereNull('title')` | `WhereGt("votes", 40)`, `WhereNull("title")` |
| `->orderByDesc('votes')->latest('id')` | `OrderByDesc("votes").Latest("id")` |
| `->first()`, `->count()`, `->exists()` | `First(r)`, `Count(r)`, `Exists(r)` |
| `->with('user')`, `->paginate(20)` | `With("user")`, `Paginate(r, r.Page(20))` |
| `Link::find($id)`, `Link::create([...])` | `model.Find[models.Link](r, id)`, `model.Create(r, &link)` |
| `$link->update(['title' => 'Go'])` | `model.Update(r, &link, db.Values{"title": "Go"})` |
| `$link->increment('votes')`, `$link->delete()` | `model.Increment(r, &link, "votes", 1)`, `model.Delete(r, &link)` |
| `DB::table('links')->sum('votes')`, `->toSql()` | `db.Table("links").Sum[int64](r, "votes")`, `ToSQL(r)` |

## Migrations, seeders and factories

Migrations run forward only. Factories and seeders are Go code you write by hand.

| Laravel PHP | Laravel Go (Database, Migrations and Seeding) |
|-------------|------------|
| A class with `up()` and `down()` | `func createLinksTable(ctx context.Context) error`, with no `down` |
| `Schema::create('links', ...)`, `Schema::table(...)` | `schema.Create(ctx, "links", func(table *schema.Blueprint) { ... })`, `schema.Alter` |
| `$table->id()`, `$table->timestamps()` | `table.ID()`, `table.Timestamps()` |
| `$table->string('title')->nullable()` | `table.String("title").Nullable()` |
| `$table->integer('votes')->default(0)` | `table.Integer("votes").Default(0)` |
| `$table->foreignId('user_id')->constrained()->cascadeOnDelete()` | `table.ForeignID("user_id").Constrained().CascadeOnDelete()` |
| `migrate:rollback` | None; write a new migration, for example with `table.DropColumn("title")` |
| `migrate:fresh --seed`, `migrate:status` | `laravel migrate:fresh --seed`, `laravel migrate:status` |
| A `LinkFactory` with `definition()` | `factory.New(func(fake *factory.Faker) models.Link { ... })` |
| `fake()->sentence()`, `fake()->url()` | `fake.Sentence()`, `fake.URL()`, `fake.Number(0, 50)` |
| `->for(User::factory())`, `->recycle($users)` | `.For("user", User)`, `.Recycle(users)` |
| `Link::factory()->count(30)->create()` | `factories.Link.CreateMany(ctx, 30)` |
| `db:seed --class=LinkSeeder` | `laravel db:seed links` |

## Authentication and authorization

There is no Breeze or Fortify; you write the register, login and logout handlers yourself.

| Laravel PHP | Laravel Go (Authentication and Authorization) |
|-------------|------------|
| `Hash::make($password)` | `hash.Make(r, form.Password)` |
| `Auth::attempt($credentials, $remember)` | `auth.Attempt(r, form.Email, form.Password, form.Remember)` |
| `Auth::login($user)`, `Auth::logout()` | `auth.Login(r, &user, false)`, `auth.Logout(r)` |
| `Auth::user()` | `r.User[models.User]()` behind `auth.Authenticate{}`, or `models.CurrentUser(r)` |
| `redirect()->intended(...)` | `auth.RedirectIntendedRoute("links.index")` |
| `auth` and `guest` middleware | `auth.Authenticate{}` and `auth.RedirectIfAuthenticated{}` |
| A policy method returning `Response::allow()` | `func DeleteLink(link *models.Link) auth.Ability[models.User]` that returns `auth.Allow(...)` |
| `Gate::authorize('delete', $link)` | `auth.Authorize(r, policies.DeleteLink(&link))`, a 403 through `web.Fail` |

## Sessions, flash data and CSRF

| Laravel PHP | Laravel Go (Requests and Validation) |
|-------------|------------|
| `session()->put('theme', 'dark')`, `session('theme')` | `r.Session().Put("theme", "dark")`, `r.Session().Get("theme")` |
| `session()->flash('status', '...')` | `r.Session().Flash("status", "...")` |
| `redirect(...)->with('status', '...')` | `web.RedirectRoute("links.index").With("status", "Link added.")` |
| `@csrf` | `{{csrfField}}` |
| `419 Page Expired` on a token mismatch | `403 Forbidden` with the header `X-CSRF-Error: token-mismatch` |
| No CSRF check on `routes/api.php` | No session and no CSRF check on `routes/api.go` |
| CSRF is skipped while tests run | The test client sends the token for you |

## Queues and jobs

| Laravel PHP | Laravel Go (Queues and Jobs) |
|-------------|------------|
| `public function handle()`, throwing to fail | `func (j FetchTitle) Handle(ctx context.Context) error`, returning an error to fail |
| `SerializesModels` | A `queue:"model"` tag on the model field |
| `$tries`, `$backoff`, `$timeout` | `JobOptions()` returning `queue.Options{Tries: 3, Backoff: ..., Timeout: ...}` |
| `FetchTitle::dispatch($link)` | `queue.Dispatch(r, jobs.FetchTitle{Link: link})` |
| `queue:failed`, `queue:retry all`, `queue:forget`, `queue:flush` | The same commands, run with `laravel` or `./app` |
| `QUEUE_CONNECTION=database`, `redis`, `sync` | The same values; `redis` reads `REDIS_URL` |
| `Http::get($url)->throw()->body()` | `httpclient.EnsureSuccessful().Get(ctx, url)`, then `res.Text()` |

## Mail

Laravel Go v0.3.0 has no SMTP mailer, so the Mail and Scheduling chapter writes a small one for Mailpit.

| Laravel PHP | Laravel Go (Mail and Scheduling) |
|-------------|------------|
| `MAIL_MAILER=smtp` | Not built in; register a transport with `app.Mailer("smtp", mails.SMTP{...})` |
| The `log`, `ses`, `resend` and `failover` mailers | The same names; a new app uses `log` |
| A `Mailable` class with `envelope()` and `content()` | `Build()` returning `mail.Message{Subject: "...", View: "mails.weekly-digest", Data: m}` |
| `<x-mail::message>` | `{{template "mail::layout" .}}` with a `content` block |
| `<x-mail::button>` | `{{template "mail::button" (dict "Label" "See all links" "URL" (route "links.index"))}}` |
| `Mail::to($user)->send(...)`, `->queue(...)` | `mail.To(user).Send(ctx, mails.WeeklyDigest{Links: links})`, `.Queue(ctx, ...)` |
| A user's `email` attribute, or a plain address | A `MailAddress() mail.Address` method on `User`, or `mail.Addr("alex@example.com")` |

## Console commands and scheduling

| Laravel PHP | Laravel Go (Mail and Scheduling) |
|-------------|------------|
| `$signature`, `$description` | `Name()` returning `"links:digest"`, and `Description()` |
| `public function handle()` | `func (cmd *DigestLinks) Run(ctx context.Context, c *console.Console) error` |
| `$this->info('...')`, `now()` | `c.Info("...")`, `date.Now(ctx)` |
| `Schedule::command('links:digest')->weekly()` | `s.Command("links:digest").Weekly()` in `commands/schedule.go` |
| `->weeklyOn(1, '8:00')`, `->daily()`, `->everyMinute()` | `WeeklyOn(time.Monday, "08:00")`, `Daily()`, `EveryMinute()` |
| `Schedule::call(...)`, `Schedule::job(...)` | `s.Call(...)`, `s.Job(...)` |
| `schedule:list`, `schedule:work` | `laravel schedule:list`, `laravel schedule:work` |

## Configuration and .env

| Laravel PHP | Laravel Go (Project Structure and Configuration) |
|-------------|------------|
| `config('app.name')` | `config.From(r).App.Name` |
| `app()->environment('local')` | `config.From(r).App.Env == config.Local` |
| `env('LINKS_PER_PAGE', 20)` in a config file | `env.Int("LINKS_PER_PAGE", 20)` in `services.New` |
| `config('services.links.per_page')` | `services.From(r).LinksPerPage` |
| `DB_CONNECTION`, `DB_HOST`, `DB_DATABASE` | One `DATABASE_URL`, plus the driver in `Drivers` |
| `php artisan serve --port=9000` | `SERVER_PORT=9000`; `SERVER_HOST=0.0.0.0` for outside connections |

## Testing

| Laravel PHP | Laravel Go (Testing) |
|-------------|------------|
| `php artisan test --filter ...` | `go test ./...`, `go test ./tests/feature -run TestTheURLMustBeValid/missing` |
| A Pest `it(...)` with a dataset | `func TestTheURLMustBeValid(t *testing.T)` with a table of cases and `t.Run` |
| `RefreshDatabase`, `$this->actingAs($user)->post(...)` | `client := tests.New(t)` (with `laraveltest.RefreshDatabase`), then `client.ActingAs(&user).Post(...)` |
| `getJson`, `delete` | `client.GetJSON`, `client.Delete` |
| `Link::factory()->create()` | `client.Create(factories.Link)`, `client.CreateMany(2, factories.Link)` |
| `assertOk()`, `assertForbidden()`, `assertRedirect(...)` | `AssertOK()`, `AssertForbidden()`, `AssertRedirect("/links")` |
| `assertInertia(...)`, `assertInvalid(...)` | `AssertInertia("Links/Index")`, `AssertProp(...)`, `AssertInvalidMessage("url", "valid URL")` |
| `assertDatabaseHas`, `assertDatabaseMissing` | `client.AssertDatabaseHas("links", db.Values{...})`, `AssertDatabaseMissing` |
| `Queue::fake()`, `Queue::assertPushed(...)` | `queued := queuetest.New(client)`, `queued.AssertPushed(...)`, `AssertNothingPushed()` |
| `Mail::fake()`, `Mail::assertSent(...)` | `sent := mailtest.New(client)`, `sent.AssertSent(...)`, `AssertQueued(...)` |
| `Http::fake([...])` | `httpclienttest.New(client).Respond("go.dev/*", httpclienttest.Text("..."))` |
| Running a job by hand, `$this->travel(...)` | `client.Attempt(job).AssertSucceeded()`, `client.Travel(3 * 24 * time.Hour)` |

## Deployment

| Laravel PHP | Laravel Go (Deployment) |
|-------------|------------|
| `composer install --no-dev` and `npm run build` | `npm run build` and `go build -o app .` (`GOOS=linux GOARCH=amd64` for another system) |
| Copy the whole project to the server | Copy `app`, `public/` and `storage/` |
| PHP-FPM behind Nginx | `./app` behind Caddy or Nginx, kept running by systemd |
| `migrate --force`, `queue:work`, `queue:restart` | `./app migrate --force`, `./app queue:work`, `./app queue:restart` |
| The `/up` health route | The same, from `Health: "/up"` in `bootstrap/app.go` |
| A PHP Docker image | A three-stage `Dockerfile` with `ENTRYPOINT ["./app"]`, about 44 MB |

## Summary

- `laravel` replaces `php artisan` in development and `./app` replaces it on a server. Only three `make:` commands exist.
- Controllers become handler functions, Form Requests become structs with `Rules()`, Blade becomes `html/template`, and models are structs used through `model.Query`.
- Jobs, commands, migrations and seeders are listed in code, migrations have no `down`, a CSRF mismatch answers 403, and `go test` with `queuetest`, `mailtest` and `httpclienttest` replaces Pest and the `fake()` methods.

The Wrap Up that follows points you to what to learn next.
