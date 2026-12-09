# Routing and Handlers

A route connects a URL to the code that answers it, and a handler is that code. In this chapter you add the first pages of the Links app: a list of links, a page for one link and a small JSON API. You start from the Links app at the end of the Project Structure and Configuration chapter, with `laravel dev` running.

## The route files

Routes live in the `routes` package. Open `routes/web.go`:

```go
package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
```

`Web` is a plain function. Laravel calls it once when the app starts, through `Routes.Web` in `bootstrap/app.go`, and passes it a router, `route`, and your configuration, `cfg`. Each call such as `route.Get` registers one route. The two route files work like they do in Laravel PHP:

- Routes in `routes/web.go` are the pages a browser visits. They run in the `web` middleware group, which adds cookies, a session and CSRF protection.
- Routes in `routes/api.go` are for scripts and other apps. Laravel adds `/api` to the front of every path in this file, the routes keep no session, and errors are always JSON.

The `Fallback` route answers every URL that no other route matches with a 404. The router has one method per HTTP method: `Get`, `Post`, `Put`, `Patch`, `Delete` and `Options`. A `Get` route also answers `HEAD` requests.

## Your first handler

A handler is a function with the signature `func(r *web.Request) *web.Response`: it takes the request and returns a response. Handlers replace controllers. Instead of a class with methods, you write a package of functions under `handlers/`, one package per part of the app. The starter already has `handlers/welcome`, which renders the welcome page.

Until the Database, Migrations and Seeding chapter, the links live in a Go slice in memory. Create `handlers/links/links.go`:

```go
package links

import (
	"fmt"

	"go.laravel.com/web"
)

// Link is one shared link. A database table replaces this list later.
type Link struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
	URL   string `json:"url"`
	Votes int    `json:"votes"`
}

var sample = []Link{
	{ID: 1, Title: "The Go Programming Language", URL: "https://go.dev", Votes: 12},
	{ID: 2, Title: "Laravel", URL: "https://laravel.com", Votes: 9},
	{ID: 3, Title: "PostgreSQL", URL: "https://www.postgresql.org", Votes: 4},
}

func Index(r *web.Request) *web.Response {
	text := ""
	for _, link := range sample {
		text += fmt.Sprintf("%d. %s (%s)\n", link.ID, link.Title, link.URL)
	}

	return web.Text(text)
}
```

The package is named `links` after its folder. `Index` loops over the slice, builds a line of text for each link with `fmt.Sprintf`, and returns it with `web.Text`, which sends plain text with a `200 OK` status. The Views and Templates chapter replaces the text with HTML pages.

Now point a route at the handler. In `routes/web.go`, import the package and add the route under the welcome route:

```go
	"app/handlers/links"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)

	route.Get("/links", links.Index).Name("links.index")
```

You pass the function itself, `links.Index`, without calling it. Compare it with Laravel PHP, where you write `Route::get('/links', [LinkController::class, 'index'])`. When you save, `laravel dev` rebuilds the app and restarts the server. Ask for the page:

```bash
curl -s http://127.0.0.1:8000/links
```

```text
1. The Go Programming Language (https://go.dev)
2. Laravel (https://laravel.com)
3. PostgreSQL (https://www.postgresql.org)
```

If the code does not compile, the `[server]` lines in the `laravel dev` output show the Go error with its file and line, and the old version keeps running.

## Route parameters

To capture part of the path, put a parameter name in braces, as in Laravel PHP. The handler reads it with `r.PathValue("link")`, which returns a string, or with `r.PathInt("link")`, which returns an `int64` and an error when the segment is not a number.

Add `"net/http"` to the imports in `handlers/links/links.go`, under `"fmt"`, then add a `find` helper and a `Show` handler:

```go
// find returns the link with the given ID, or nil.
func find(id int64) *Link {
	for i := range sample {
		if sample[i].ID == id {
			return &sample[i]
		}
	}

	return nil
}

func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("link")
	if err != nil {
		return web.Fail(err)
	}

	link := find(id)
	if link == nil {
		return web.Abort(http.StatusNotFound)
	}

	return web.Text(fmt.Sprintf("%s\n%s\n%d votes\n", link.Title, link.URL, link.Votes))
}
```

`find` returns a pointer to a `Link`, so it can return `nil` when no link has that ID. `Show` uses the two ways a handler stops early:

- `web.Fail(err)` turns an error into the right error response. A `PathInt` error becomes a 404, a validation error becomes a redirect or a 422, and an unknown error becomes a 500.
- `web.Abort(status)` answers with a status you choose. `http.StatusNotFound` is the constant for 404 from Go's `net/http` package.

Register the route in `routes/web.go`, under the index route:

```go
	route.Get("/links/{link}", links.Show).Name("links.show")
```

Try a link that exists, one that does not, and a path that is not a number:

```bash
curl -s http://127.0.0.1:8000/links/2
curl -s -i http://127.0.0.1:8000/links/99 | head -1
curl -s -i http://127.0.0.1:8000/links/abc | head -1
```

```text
Laravel
https://laravel.com
9 votes
HTTP/1.1 404 Not Found
HTTP/1.1 404 Not Found
```

A browser gets the starter's error page with the 404. A client that asks for JSON with `-H "Accept: application/json"` gets `{"message":"Not Found"}` instead. Laravel picks the format for you.

To refuse a value before the handler runs, add a constraint: `route.Get("/links/{link}", links.Show).Where("link", routing.Number)` answers 404 for `/links/abc` without calling `Show`. The [routing docs](https://laravel.com/go/docs/routing) list the other constraints and optional parameters such as `{year?}`.

## Named routes and URLs

`.Name("links.show")` gives the route a name, like `->name('links.show')` in Laravel PHP. Other code builds the URL from the name and the parameters, so you can change the path later without changing every link. In a handler, `urls.Route` from the `go.laravel.com/urls` package returns the URL:

```go
url, err := urls.Route(r, "links.show", "link", 2)
```

The parameters come after the name as pairs of a name and a value. For a request to `127.0.0.1:8000`, `url` is `http://127.0.0.1:8000/links/2`, because Laravel builds the URL from the host of the request. In a template you write `{{route "links.show" "link" 2}}`, which you use in the next chapter.

## JSON and the API routes

`web.JSON` encodes any value as JSON and sets the `Content-Type` header. A struct is encoded by its `json` tags, which is why `Link` has them. Add an API handler at the end of `handlers/links/links.go`:

```go
// APIIndex returns the links as JSON for the API.
func APIIndex(r *web.Request) *web.Response {
	return web.JSON(sample)
}
```

Open `routes/api.go`, add `"app/handlers/links"` to the imports, and register the route under the starter's `/version` route:

```go
	route.Get("/version", version)
	route.Get("/links", links.APIIndex).Name("api.links.index")
```

The path in the file is `/links`, and Laravel serves it at `/api/links`. The name starts with `api.` because `links.index` already belongs to the web page. Route names must be unique: with a duplicate name the app refuses to start, and the `laravel dev` output names the file and line, for example `routes/web.go:19: GET /dup: the name "links.index" already belongs to GET /links`.

```bash
curl -s http://127.0.0.1:8000/api/links
```

```text
[{"id":1,"title":"The Go Programming Language","url":"https://go.dev","votes":12},{"id":2,"title":"Laravel","url":"https://laravel.com","votes":9},{"id":3,"title":"PostgreSQL","url":"https://www.postgresql.org","votes":4}]
```

An unknown API path such as `/api/nope` answers `{"message":"Not Found"}`, because errors on API routes are always JSON.

## Other responses

Every handler returns a `*web.Response`, and the `web` package has one function for each kind. These are the ones you use most in this book:

| Function | What it sends |
|----------|---------------|
| `web.Text("...")` | Plain text |
| `web.JSON(value)` | JSON, from struct tags |
| `web.View("links.index", data)` | An HTML page from a template (next chapter) |
| `web.Redirect("/links")` | A 302 redirect to a path or URL |
| `web.RedirectRoute("links.show", "link", 1)` | A redirect to a named route |
| `web.Back()` | A redirect to the previous page |
| `web.Abort(http.StatusForbidden)` | An error response with that status |
| `web.Fail(err)` | The right error response for `err` |

You can change any response before you return it: `WithStatus(http.StatusAccepted)` sets the status code and `WithHeader` adds a header. A route that only redirects does not need a handler: `route.Redirect("/old", "/new")` registers a 302 redirect, and `route.PermanentRedirect` a 301. The [responses docs](https://laravel.com/go/docs/responses) cover files, downloads and streams.

## Route groups and prefixes

When routes share a path prefix, a name prefix or middleware, ask the router for a new router with those settings. `Prefix`, `Name` and `Middleware` each return one, and you register routes on it. For example, an admin area for the links could look like this in `routes/web.go`:

```go
admin := route.Prefix("/admin").Name("admin.")
admin.Get("/links", links.Index).Name("links.index")
```

This route answers at `/admin/links` and is named `admin.links.index`. The original `route` does not change. To indent the routes under their settings, `Group` takes a function that receives the new router. The Links app has no admin area, so do not add this example. The Authentication and Authorization chapter uses a group with middleware, so that only logged-in users may post links.

## Listing your routes

`laravel route:list` prints every route with its method, path, name and handler, like `php artisan route:list`:

```bash
laravel route:list
```

```text
Method        URI                               Name             Handler
GET|HEAD      /up                                                health check
GET|HEAD      /                                                  welcome.Show
GET|HEAD      /links                            links.index      links.Index
GET|HEAD      /links/{link}                     links.show       links.Show
GET|HEAD      /api/version                                       routes.version
GET|HEAD      /api/links                        api.links.index  links.APIIndex
POST          /broadcasting/auth                                 routing.(*Channels).Authorize
GET|HEAD|PUT  /storage/private/local/{path...}  storage.local    go.laravel.com.mountedDisk.serve
GET|HEAD|PUT  /storage/{path...}                storage.public   go.laravel.com.mountedDisk.serve
GET|HEAD      /{fallback...}                                     Closure
GET|HEAD      /api/{fallback...}                                 go.laravel.com.notFound
```

Besides your routes, you see the ones the framework adds: the `/up` health check, broadcasting, file storage and the two fallbacks. `{path...}` is a wildcard parameter that captures the rest of the path, slashes included. Filter the list with `--name=links`, `--path=api` or `--method=POST`, and add `-v` to show each route's middleware. When two routes match the same path, Laravel picks the most specific one, not the first one you registered. A fixed segment such as `/links/create` wins over `/links/{link}`, which matters in the next chapter.

## Summary

- Web routes go in `routes/web.go` and get sessions and CSRF protection. API routes go in `routes/api.go`, live under `/api` and answer errors in JSON.
- A handler is a function `func(r *web.Request) *web.Response`, kept in a package under `handlers/`.
- Read route parameters with `r.PathValue` or `r.PathInt`, and stop early with `web.Fail(err)` or `web.Abort(status)`.
- Name routes with `.Name(...)` and build their URLs with `urls.Route` or `web.RedirectRoute`.
- `Prefix`, `Name` and `Middleware` return a router for a group of routes.
- `laravel route:list` shows every route.

Plain text is fine for a test, but a real site needs HTML pages, and the next chapter, Views and Templates, turns these handlers into pages.
