# Requests and Validation

Every form needs the same steps: read what the user sent, check it, and either save it or send the user back with errors. Laravel Go does this with a Go struct that lists the fields and their rules, much like a Form Request in Laravel PHP. In this chapter the "Submit a link" form from the Views and Templates chapter starts to work. You start from the app at the end of that chapter, with `laravel dev` running.

## Reading input

The request `r` gives you several ways to read what the client sent:

| Call | What it reads |
|------|---------------|
| `r.PathValue("link")`, `r.PathInt("link")` | A route parameter |
| `r.Query[Filters]()` | The query string, into a struct |
| `r.Bind[NewLink]()` | The body (a form or JSON), into a struct, without rules |
| `r.Validate[NewLink]()` | The body, into a struct, checked against its rules |
| `r.Header.Get("User-Agent")` | A header |

All the struct-based calls read only the fields that the struct names, using their `json` tags. A form field named `url` fills the field tagged `json:"url"`, so the same struct works for an HTML form and a JSON body. Because `r` embeds Go's `*http.Request`, standard methods such as `r.FormValue` also work, but they do not send errors back to the user. Use `r.Validate` for forms.

## A struct with rules

Describe the form as a struct. Open `handlers/links/links.go`, add two imports, and add a `NewLink` type under the `Create` handler:

```go
import (
	"net/http"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)
```

```go
// NewLink is the input of the "submit a link" form.
type NewLink struct {
	Title *string `json:"title"`
	URL   string  `json:"url"`
}

func (f *NewLink) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Max(255)),
		rule.Field(&f.URL, rule.Required, rule.URL, rule.Max(2048)),
	)
}
```

The `Rules` method plays the role of `rules()` in a Laravel PHP Form Request. `validation.For` connects the rules to the struct, and each `rule.Field` takes a pointer to one field and its rules, checked in order. A misspelled field name does not compile, unlike a misspelled string key in PHP.

The title is optional, so it has no `rule.Required`. Laravel's default middleware trims every string and turns an empty input into `null`, and the `Max` rule skips a missing value. The field is a pointer, `*string`, so an empty title becomes `nil` rather than `""`. That matches a nullable database column, which the next chapter creates.

The rules you use most live in the `rule` package: `Required`, `Max`, `Min`, `Email`, `URL`, `In("a", "b")` and many more. The [validation docs](https://laravel.com/go/docs/validation) list them all, including `model.Unique` and `model.Exists` for database checks.

## The Store handler

Add a `Store` handler under the `Rules` method:

```go
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewLink]()
	if err != nil {
		return web.Fail(err)
	}

	// Kept in memory until the database arrives.
	link := Link{ID: int64(len(sample) + 1), URL: form.URL}
	if form.Title != nil {
		link.Title = *form.Title
	}
	sample = append(sample, link)

	return web.RedirectRoute("links.index").With("status", "Link added.")
}
```

`r.Validate[NewLink]()` fills a `NewLink` from the request and checks it. The type in square brackets is a generic type parameter, which the Go for Laravel Developers chapter explains. When the input is invalid, `web.Fail(err)` sends the right response, and the rest of the handler never runs.

The new link goes into the `sample` slice. `*form.Title` reads the string the pointer points to, which is only safe after the `nil` check. This storage is temporary: air restarts the app every time you save a `.go` file, which empties the slice, and the slice is not safe when two requests change it at the same time. The next chapters move the links into PostgreSQL.

`.With("status", "Link added.")` flashes a value to the session. Like `->with()` in Laravel PHP, it is there for the next request only.

Register the route in `routes/web.go`, under `links.create`:

```go
	route.Post("/links", links.Store).Name("links.store")
```

## Errors and old input in the form

When a browser form fails validation, Laravel redirects back to the previous page and puts the errors and the submitted input in the session. The view reads them with two helpers: `error` returns a field's first message, and `old` returns what the user typed.

Open `resources/views/links/create.html`. Point the form at the new named route and change the two inputs:

```html
<form method="POST" action="{{route "links.store"}}" class="space-y-4">
    {{csrfField}}
    <div>
        <label for="url" class="block text-sm font-medium">URL</label>
        <input id="url" name="url" value="{{old "url"}}" class="w-full rounded-md border border-gray-300 p-2">
        {{with error "url"}}<p class="text-sm text-red-600">{{.}}</p>{{end}}
    </div>
    <div>
        <label for="title" class="block text-sm font-medium">Title (optional)</label>
        <input id="title" name="title" value="{{old "title"}}" class="w-full rounded-md border border-gray-300 p-2">
        {{with error "title"}}<p class="text-sm text-red-600">{{.}}</p>{{end}}
    </div>
```

`with` skips the paragraph when there is no error. The URL input also loses `type="url"`. With it, the browser blocks a bad URL before the server sees it, and you would not see the server's message. Keep the browser checks in a real app if you like, but never rely on them alone.

To show the flashed status, open `resources/views/layout.html` and add a message at the top of `<main>`:

```html
        <main class="mx-auto max-w-2xl p-4">
            {{with session "status"}}
                <p class="mb-4 rounded-md bg-green-100 p-3 text-green-800">{{.}}</p>
            {{end}}
            {{block "content" .}}{{end}}
        </main>
```

Open http://127.0.0.1:8000/links/create, type `not a url` and submit. The server answers `302` with `Location: http://127.0.0.1:8000/links/create`, and the form comes back with your input and the message:

```html
        <input id="url" name="url" value="not a url" class="w-full rounded-md border border-gray-300 p-2">
        <p class="text-sm text-red-600">The url field must be a valid URL.</p>
```

Now submit `https://go.dev/blog` with an empty title. You land on the list, with the status message on top and the new link at the bottom:

```html
                <p class="mb-4 rounded-md bg-green-100 p-3 text-green-800">Link added.</p>
...
            <a href="https://go.dev/blog" class="font-medium"></a>
            <p class="text-sm text-gray-500">
                0 votes · <a href="http://127.0.0.1:8000/links/4">details</a>
```

Reload the page and the message is gone, because flashed data lasts for one request. The link text is empty, though, because the link has no title. Show the URL instead with the `default` function. In `resources/views/links/index.html`:

```html
            <a href="{{.URL}}" class="font-medium">{{.Title | default .URL}}</a>
```

The `|` passes the title as the last argument of `default`, which returns `.URL` when the title is empty. Do the same in `resources/views/links/show.html`, for the title tag and the heading:

```html
{{define "head"}}{{head (.Title | default .URL)}}{{end}}

{{define "content"}}
<h1 class="mb-2 text-2xl font-semibold">{{.Title | default .URL}}</h1>
```

The list now shows `https://go.dev/blog` as the link text, and its page has the title `https://go.dev/blog · Links`.

![A POST to /links passes the CSRF check, which answers 403 without a token, and then r.Validate, which sends invalid browser input back to the form with errors and old input, gives a JSON client a 422 with the errors, and saves valid input and redirects to the list with a flash message](../assets/images/validation-flow.png)

## CSRF protection

Every `POST`, `PUT`, `PATCH` and `DELETE` request to a web route passes the CSRF middleware first. The `{{csrfField}}` in the form sends the token, so the form works. A request without it is refused. Laravel PHP answers `419` here; Laravel Go answers `403 Forbidden` and adds an `X-CSRF-Error` header:

```bash
curl -s -i -H "Accept: application/json" -d "url=nope" http://127.0.0.1:8000/links
```

```text
HTTP/1.1 403 Forbidden
Content-Length: 34
Content-Type: application/json
...
X-Csrf-Error: token-mismatch
...

{"message":"CSRF token mismatch."}
```

If a form of yours ever answers with a 403 page, look for this header first: the form is probably missing `{{csrfField}}`. API routes in `routes/api.go` have no session and no CSRF check.

## JSON clients get a 422

A client that asks for JSON gets the errors as JSON with the status `422 Unprocessable Entity`, instead of a redirect. To see it with curl, you have to get past the CSRF check first. The middleware lets a request through without a token when its `Sec-Fetch-Site` header is `same-origin`. Browsers set this header themselves on requests from your own pages over HTTPS, and a page on another site cannot fake it. curl sends what you tell it, so add the header by hand:

```bash
curl -s -i -H "Accept: application/json" -H "Sec-Fetch-Site: same-origin" -d "url=nope" http://127.0.0.1:8000/links
```

```text
HTTP/1.1 422 Unprocessable Entity
Content-Length: 104
Content-Type: application/json
...

{"message":"The url field must be a valid URL.","errors":{"url":["The url field must be a valid URL."]}}
```

The body has a `message` with the first error and an `errors` object with every field's messages, the same format as Laravel PHP. With several errors, the message counts the others:

```bash
curl -s -H "Accept: application/json" -H "Sec-Fetch-Site: same-origin" \
  -d "url=nope" -d "title=$(printf 'x%.0s' $(seq 300))" http://127.0.0.1:8000/links
```

```text
{"message":"The title field must not be greater than 255 characters. (and 1 more error)","errors":{"title":["The title field must not be greater than 255 characters."],"url":["The url field must be a valid URL."]}}
```

The order of the keys in the JSON can change between runs. A JSON client should read the keys by name. Only use `Sec-Fetch-Site` like this for testing on your own machine: a real API client should call routes in `routes/api.go`, which need no CSRF token.

## Summary

- Read input into structs: `r.Query` for the query string, `r.Bind` for a body without rules, and `r.Validate` for a body with rules.
- A form struct has `json` tags and a `Rules()` method built with `validation.For` and `rule.Field`. Use a pointer such as `*string` for an optional field.
- Pass the error from `r.Validate` to `web.Fail`. A browser goes back to the form, and a JSON client gets a 422 with the errors.
- In a view, `error` shows a field's message and `old` refills the input. `web.RedirectRoute(...).With("status", ...)` flashes a message that `session` reads.
- A missing CSRF token gives `403` with an `X-CSRF-Error: token-mismatch` header, not `419`.

New links still disappear when the app restarts. In the next chapter, Database, Migrations and Seeding, you create the `links` table and fill it with test data.
