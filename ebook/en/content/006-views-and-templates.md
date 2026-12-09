# Views and Templates

Views turn your data into HTML pages. Laravel Go has no Blade: views are written with Go's own `html/template` package, plus a few Laravel helpers. In this chapter you replace the plain text from the last chapter with real pages for the Links app: a layout, the list of links, a page for one link and a form to submit a new one. You start from the app at the end of the Routing and Handlers chapter, with `laravel dev` running.

## html/template next to Blade

A view is an `.html` file in `resources/views`. Everything between `{{` and `}}` is a template action. Most Blade ideas have a direct match:

| Blade | html/template in Laravel Go |
|-------|-----------------------------|
| `{{ $link->title }}` | `{{.Title}}` |
| `@foreach ($links as $link)` ... `@empty` | `{{range .Links}}` ... `{{else}}` ... `{{end}}` |
| `@if ($link->votes > 10)` | `{{if gt .Votes 10}}` ... `{{end}}` |
| `@extends('layout')` and `@yield('content')` | `{{template "layout" .}}` and `{{block "content" .}}{{end}}` |
| `@section('content')` | `{{define "content"}}` ... `{{end}}` |
| `@include('links.card')` | `{{template "links.card" .}}` |
| `{{ route('links.show', $link) }}` | `{{route "links.show" "link" .ID}}` |
| `@csrf` | `{{csrfField}}` |
| `@vite('resources/css/app.css')` | `{{vite "resources/css/app.css"}}` |
| `{{-- comment --}}` | `{{/* comment */}}` |

The dot, `.`, is the current value. At the top of a view it is the data the handler passed. Inside `range` it is the current item, and `$` still means the top-level data. Functions take their arguments after the name, separated by spaces, so `gt .Votes 10` means "votes greater than 10". There are no operators such as `>` or `==`.

A handler renders a view with `web.View`, giving the view's name and its data. Dots in the name are folders, so `links.index` is the file `resources/views/links/index.html`.

## A layout

Every page shares the same outer HTML, so start with a layout. Create `resources/views/layout.html`:

```html
<!DOCTYPE html>
<html lang="en">
    <head>
        <meta charset="utf-8">
        <meta name="viewport" content="width=device-width, initial-scale=1">
        {{block "head" .}}{{head}}{{end}}
        {{vite "resources/css/app.css"}}
    </head>
    <body class="bg-gray-50 text-gray-900">
        <nav class="mx-auto flex max-w-2xl items-center justify-between p-4">
            <a href="{{route "links.index"}}" class="text-lg font-semibold">{{config.App.Name}}</a>
            <a href="{{route "links.create"}}" class="rounded-md bg-gray-900 px-3 py-1.5 text-sm text-white">Submit a link</a>
        </nav>
        <main class="mx-auto max-w-2xl p-4">
            {{block "content" .}}{{end}}
        </main>
    </body>
</html>
```

The Laravel helpers in it:

- `{{block "content" .}}{{end}}` marks a place that each page fills, like `@yield`. The text between the two tags is the default.
- `{{head}}` writes the `<title>` tag. Wrapping it in a `head` block lets each page pass its own title.
- `{{vite "resources/css/app.css"}}` writes the tags for your CSS, from the Vite dev server while `laravel dev` runs and from the built files in production.
- `{{route "links.index"}}` builds the URL of a named route, and `{{config.App.Name}}` reads `APP_NAME` from `.env`.

Do not name the layout `app.html`. That file already exists: it is the root view for the starter's Inertia pages.

## The links index page

A view receives one value. To pass more than one thing, pass a struct, so the compiler checks the fields for you. Open `handlers/links/links.go`, remove `"fmt"` from the imports, and replace `Index`:

```go
// IndexPage is the data the links.index view reads.
type IndexPage struct {
	Links []Link
}

func Index(r *web.Request) *web.Response {
	return web.View("links.index", IndexPage{Links: sample})
}
```

Create `resources/views/links/index.html`:

```html
{{template "layout" .}}

{{define "head"}}{{head "Latest links"}}{{end}}

{{define "content"}}
<h1 class="mb-4 text-2xl font-semibold">Latest links</h1>
<ul class="space-y-3">
    {{range .Links}}
        <li class="rounded-md border border-gray-200 bg-white p-3">
            <a href="{{.URL}}" class="font-medium">{{.Title}}</a>
            <p class="text-sm text-gray-500">
                {{.Votes}} votes · <a href="{{route "links.show" "link" .ID}}">details</a>
            </p>
        </li>
    {{else}}
        <li>No links yet.</li>
    {{end}}
</ul>
{{end}}
```

The first line renders the layout with this page's data. The `define` blocks fill the layout's `head` and `content` blocks. `range` loops over `.Links`, and its `else` part shows when the slice is empty. Inside the loop, `.URL` and `.ID` belong to the current link, and `route` takes the parameters as a name and a value.

The layout links to `links.create`, which does not exist yet. If you load `/links` now, the page fails with a 500. A client that asks for JSON shows the message on one line:

```bash
curl -s -H "Accept: application/json" http://127.0.0.1:8000/links
```

```text
{"message":"template: layout:12:23: executing \"layout\" at <route \"links.create\">: error calling route: urls: no route is named \"links.create\"","error":"template.ExecError"}
```

A view fails the same way when it reads a field that does not exist, such as `{{.Titel}}`. In debug mode the browser shows this message on the error page, and `laravel dev` logs it. A broken link is an error you see right away, not a dead link on your site.

## The show page and the form

Change the end of `Show` to render a view, and add a `Create` handler under it:

```go
	return web.View("links.show", link)
}

func Create(r *web.Request) *web.Response {
	return web.View("links.create", nil)
}
```

`Create` passes `nil` because the form needs no data. Create `resources/views/links/show.html`:

```html
{{template "layout" .}}

{{define "head"}}{{head .Title}}{{end}}

{{define "content"}}
<h1 class="mb-2 text-2xl font-semibold">{{.Title}}</h1>
<p><a href="{{.URL}}" class="text-blue-700 underline">{{.URL}}</a></p>
<p class="mt-2 text-sm text-gray-500">{{.Votes}} votes</p>
{{end}}
```

Create `resources/views/links/create.html`:

```html
{{template "layout" .}}

{{define "head"}}{{head "Submit a link"}}{{end}}

{{define "content"}}
<h1 class="mb-4 text-2xl font-semibold">Submit a link</h1>
<form method="POST" action="/links" class="space-y-4">
    {{csrfField}}
    <div>
        <label for="url" class="block text-sm font-medium">URL</label>
        <input id="url" name="url" type="url" class="w-full rounded-md border border-gray-300 p-2">
    </div>
    <div>
        <label for="title" class="block text-sm font-medium">Title (optional)</label>
        <input id="title" name="title" class="w-full rounded-md border border-gray-300 p-2">
    </div>
    <button type="submit" class="rounded-md bg-gray-900 px-3 py-1.5 text-white">Submit</button>
</form>
{{end}}
```

`{{csrfField}}` is the `@csrf` of Laravel Go. Every form that posts to a web route needs it, and it renders a hidden input such as `<input type="hidden" name="_token" value="wOmMziHNozl4axZ21fYmZRV1qlnHztEIo0kWnskB" autocomplete="off">`. The form posts to a plain `/links` for now. The `links.store` route arrives in the next chapter, and `{{route "links.store"}}` would fail the render until then. Submitting the form gives `405 Method Not Allowed` until you add that route.

Two more helpers decide what to show. `if` renders its body when a value is not empty: not `false`, `0`, `""`, a nil pointer or an empty slice. `with` does the same and also sets `.` to the value inside its body:

```html
{{if gt .Votes 10}}<span>Popular</span>{{end}}
{{with .Title}}<h1>{{.}}</h1>{{else}}<h1>Untitled</h1>{{end}}
```

## Routes and the home page

Open `routes/web.go`. The app no longer needs the starter's welcome page, so make `/` redirect to the list, remove the `app/handlers/welcome` import, and add the form route:

```go
	"app/handlers/links"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Redirect("/", "/links")

	route.Get("/links", links.Index).Name("links.index")
	route.Get("/links/create", links.Create).Name("links.create")
	route.Get("/links/{link}", links.Show).Name("links.show")
```

`/links/create` also matches `/links/{link}`, but Laravel picks the most specific route, so the fixed segment wins whatever the order. Now delete the welcome handler, its React page and its test, which would fail once `/` redirects:

```bash
rm -r handlers/welcome resources/js/welcome
rm resources/js/pages/Welcome.tsx tests/feature/welcome_test.go
```

Check the redirect:

```bash
curl -s -i http://127.0.0.1:8000/ | head -3
```

```text
HTTP/1.1 302 Found
Content-Length: 0
Location: /links
```

Open http://127.0.0.1:8000 in your browser. It lands on the list of links. Part of the HTML that `curl -s http://127.0.0.1:8000/links` returns:

```html
        <title>Latest links · Links</title>
...
            <a href="http://127.0.0.1:8000/links" class="text-lg font-semibold">Links</a>
...
        <li class="rounded-md border border-gray-200 bg-white p-3">
            <a href="https://go.dev" class="font-medium">The Go Programming Language</a>
            <p class="text-sm text-gray-500">
                12 votes · <a href="http://127.0.0.1:8000/links/1">details</a>
            </p>
        </li>
```

`{{head "Latest links"}}` adds the app name to the title. `route` builds full URLs from the host of the request. In debug mode Laravel reads views from disk on every change, so saving a view needs no restart, and the browser page reloads by itself.

![The links.Index handler renders links/index.html with web.View and an IndexPage, index.html renders layout.html and its define blocks fill the layout's head and content blocks, and the result is one HTML page](../assets/images/view-rendering.png)

## Escaping

`html/template` escapes every value for the place it appears, like `{{ }}` in Blade. To see it, add a fourth link with a hostile title and URL to `sample` for a moment:

```go
	{ID: 4, Title: "<script>alert(1)</script>", URL: "javascript:alert(1)"},
```

The list now renders it as harmless text:

```html
            <a href="#ZgotmplZ" class="font-medium">&lt;script&gt;alert(1)&lt;/script&gt;</a>
```

The title is escaped, and the `javascript:` URL becomes `#ZgotmplZ`, a marker that goes nowhere. Remove the fourth link again. There is no `{!! !!}`: to print HTML that you trust, the handler passes it as a `template.HTML` value. `html/template` also removes HTML comments, so `<!-- ... -->` never reaches the browser; use `{{/* ... */}}` for notes.

## Partials

To reuse a piece of markup, put it in its own view and include it with `template`, giving it the data it needs. For example, a `resources/views/links/card.html` file could hold one list item:

```html
<li class="rounded-md border border-gray-200 bg-white p-3">
    <a href="{{.URL}}" class="font-medium">{{.Title}}</a>
</li>
```

The index page would then include it with `{{template "links.card" .}}` inside the `range`. To pass several values, build a map with `dict`, as in `(dict "Link" . "Compact" true)`. The Links app keeps the list item in `index.html`, so do not add this file. The [templates docs](https://laravel.com/go/docs/templates) cover components and the other helpers.

## Styles, Vite and static files

The views use Tailwind CSS classes, like the starter's React pages. Tailwind reads your files to find the class names it must generate. The starter's `resources/css/app.css` lists the React folder with `@source`, so add the views folder under it:

```css
@source '../js';
@source '../views';
```

Tailwind v4 also scans project files on its own, so in this version the classes appear even without the line, but listing the folder makes the setup clear and keeps working if that scanning is turned off. If a template page shows up without styles, check this line first.

While `laravel dev` runs, Vite serves the CSS and updates it when you save. For production, `npm run build` writes versioned files to `public/build`, and `{{vite}}` points to them. Files in `public` are served as they are, at the same path: the starter's `public/favicon.ico` answers at `/favicon.ico`. Put images and other files that need no build step there.

## Summary

- Views are `html/template` files in `resources/views`. `web.View("links.index", data)` renders `resources/views/links/index.html`.
- Pass a struct with exported fields, and read them with `{{.Field}}`. `range`, `if` and `with` control what renders, and `.` is the current value.
- A layout marks places with `block`; a page calls `{{template "layout" .}}` and fills them with `define`. `template` also includes partials.
- `route`, `config`, `head`, `vite` and `csrfField` are Laravel's helpers. A missing route or field fails the render with a 500.
- Values are escaped for HTML, attributes and URLs.
- Add `@source '../views';` to `resources/css/app.css` so Tailwind scans the views.

The form is ready but nothing receives it yet. In the next chapter, Requests and Validation, you read and check what the user submits.
