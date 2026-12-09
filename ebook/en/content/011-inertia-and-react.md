# Inertia and React

Inertia lets a handler render a React page instead of an HTML template, without a separate JSON API. In this chapter the links list becomes a React page, and voting no longer reloads the whole page. You start from the Links app at the end of the Authentication and Authorization chapter, with `laravel dev` running. You need to know a little React and TypeScript to follow the page code.

## How Inertia works

With Inertia, your routes and handlers stay on the server. A handler loads data and returns `inertia.Render("Links/Index", props)`, where `Links/Index` names a React component in `resources/js/pages/Links/Index.tsx`, and the props become that component's arguments.

The first visit gets a full HTML page with the props inside it as JSON. React then takes over in the browser. When the user clicks an Inertia `<Link>`, Inertia sends the request with an `X-Inertia: true` header, and the handler answers with JSON only: the component name and the new props. React swaps the page without a reload. It feels like a single-page app, but you keep server-side routing, sessions, validation and redirects. The PHP and Go editions of Laravel work the same way here, and the React side is the same Inertia you may know from the Laravel PHP starter kits.

![The first visit to /links gets a full HTML page from the root view app.html with the page JSON inside, and a later click on an Inertia Link sends X-Inertia: true to the same handler and gets only JSON with the component name and props](../assets/images/inertia-request-flow.png)

## The starter's React setup

A new Laravel Go app comes with Inertia, React, TypeScript, Tailwind and Vite. You have used parts of it already:

- `resources/js/app.tsx` starts Inertia with `createInertiaApp`. It finds page components in `resources/js/pages`.
- `resources/views/app.html` is the root view, the HTML template for the first visit. `{{vite ...}}` loads the scripts, and `{{.Body}}` is where the page goes.
- `bootstrap/app.go` adds `inertia.Middleware` to the `web` group. Its `share` function returns props that every page gets, such as the app's `name` and the flashed `status`.
- `laravel dev` runs the Vite dev server next to the app, so changes to `.tsx` files show up in the browser at once.

The links page needs to know who is logged in, so share the user with every page. In `bootstrap/app.go`, add `auth.user` to `share`:

```go
func share(r *web.Request) (inertia.Props, error) {
	return inertia.Props{
		"name":      config.From(r).App.Name,
		"status":    r.Session().Get("status"),
		"auth.user": models.CurrentUser(r),
	}, nil
}
```

A key with a dot creates a nested prop, so pages read `auth.user`. `models.CurrentUser(r)` returns the logged-in user, or `nil` for a guest, which arrives as `null`.

## Rendering a page with props

Open `handlers/links/links.go` and add `go.laravel.com/inertia` to the imports. A first try could pass the paginator of models straight to the page:

```go
	return inertia.Render("Links/Index", inertia.Props{"links": links})
```

It works, and that is the problem. Props are sent to the browser, and anyone can read them in the page source. Because `Index` loads each link's user with `With("user")`, every link would carry its author's whole `User` model:

```text
  "user": {
    "id": 5,
    "name": "Mario Hettinger",
    "email": "maurine.bartell@example.net",
    "email_verified_at": "2026-12-09T17:28:54.168486Z",
    ...
  }
```

The `json:"-"` tag hides the password hash, but the email address of every poster would be on the public links page. Send only what the page shows. Replace `IndexPage` with a struct for one item of the list:

```go
// LinkItem is what the Links/Index page receives for each link.
// Props end up in the page, so send only what the page shows.
type LinkItem struct {
	ID     int64   `json:"id"`
	Title  *string `json:"title"`
	URL    string  `json:"url"`
	Votes  int64   `json:"votes"`
	Author string  `json:"author"`
}
```

Then change the end of `Index`:

```go
	items := links.Map(func(link models.Link) LinkItem {
		item := LinkItem{ID: link.ID, Title: link.Title, URL: link.URL, Votes: link.Votes}
		if link.User != nil {
			item.Author = link.User.Name
		}

		return item
	})

	return inertia.Render("Links/Index", inertia.Props{"links": items})
```

`links.Map` returns a new paginator with each link replaced by a `LinkItem`, and keeps the page numbers and URLs. Remove `go.laravel.com/pagination` from the imports. The `links.index` template is no longer used, so delete `resources/views/links/index.html`.

## The React page

Create `resources/js/pages/Links/Index.tsx`. The top of the file describes the props in TypeScript:

```tsx
import { Head, Link, usePage } from '@inertiajs/react';

interface LinkItem {
    id: number;
    title: string | null;
    url: string;
    votes: number;
    author: string;
}

interface Props {
    links: {
        data: LinkItem[];
        prev_page_url: string | null;
        next_page_url: string | null;
    };
}

type Shared = {
    name: string;
    status: string | null;
    auth: { user: { name: string } | null };
};
```

`LinkItem` matches the Go struct's `json` tags, and `Props` lists the paginator fields the page uses. The shared props come from `usePage<Shared>().props`. Declare `Shared` with `type`, not `interface`. `usePage` needs a type that fits Inertia's `PageProps`, and a TypeScript interface does not, so `npm run check`, which checks formatting, lint and types, fails:

```text
x typescript(TS2344): Type 'Shared' does not satisfy the constraint 'PageProps'.
  |   Index signature for type 'string' is missing in type 'Shared'.
```

The component follows, under the types:

```tsx
export default function Index({ links }: Props) {
    const { name, status, auth } = usePage<Shared>().props;

    return (
        <div className="min-h-screen bg-gray-50 text-gray-900">
            <Head title="Top links" />

            <nav className="mx-auto flex max-w-2xl items-center justify-between p-4">
                <span className="text-lg font-semibold">{name}</span>
                <div className="flex items-center gap-3 text-sm">
                    {auth.user ? (
                        <>
                            <span>{auth.user.name}</span>
                            <a href="/links/create" className="rounded-md bg-gray-900 px-3 py-1.5 text-white">
                                Submit a link
                            </a>
                        </>
                    ) : (
                        <>
                            <a href="/login">Log in</a>
                            <a href="/register">Register</a>
                        </>
                    )}
                </div>
            </nav>

            <main className="mx-auto max-w-2xl p-4">
                {status && <p className="mb-4 rounded-md bg-green-100 p-3 text-green-800">{status}</p>}

                <h1 className="mb-4 text-2xl font-semibold">Top links</h1>
                <ul className="space-y-3">
                    {links.data.map((link) => (
                        <li
                            key={link.id}
                            className="flex items-center gap-3 rounded-md border border-gray-200 bg-white p-3"
                        >
                            {auth.user ? (
                                <Link
                                    href={`/links/${link.id}/vote`}
                                    method="post"
                                    as="button"
                                    preserveScroll
                                    className="rounded-md border border-gray-300 px-2 text-sm"
                                >
                                    ▲ {link.votes}
                                </Link>
                            ) : (
                                <a href="/login" className="rounded-md border border-gray-300 px-2 text-sm">
                                    ▲ {link.votes}
                                </a>
                            )}
                            <div>
                                <a href={link.url} className="font-medium">
                                    {link.title ?? link.url}
                                </a>
                                <p className="text-sm text-gray-500">
                                    {link.author && `by ${link.author} · `}
                                    <a href={`/links/${link.id}`}>details</a>
                                </p>
                            </div>
                        </li>
                    ))}
                </ul>

                <div className="mt-4 flex justify-between text-sm">
                    {links.prev_page_url ? <Link href={links.prev_page_url}>« Previous</Link> : <span />}
                    {links.next_page_url && <Link href={links.next_page_url}>Next »</Link>}
                </div>
            </main>
        </div>
    );
}
```

The `<nav>` and the list copy the markup of the old template. This page has no Log out button; the template pages, such as a link's details, still have one. `npm run check:fix` formats the file if your editor does not.

The vote button is an Inertia `<Link>` with `method="post"` and `as="button"`. Inertia posts to the same `links.vote` route as before, with the CSRF token from the `XSRF-TOKEN` cookie, follows the redirect from `web.Back()` and updates the page in place. `preserveScroll` keeps the scroll position. A guest sees a plain link to the login page instead. Previous and Next are Inertia links too, because they lead to the same Inertia page.

The details link and "Submit a link" stay plain `<a>` tags, because those pages are still `html/template` views. An Inertia `<Link>` expects an Inertia response; pointing it at a template page shows that HTML in a modal box instead of opening the page.

Open http://127.0.0.1:8000/links, log in and vote. The count changes without a full reload, and the browser tab shows "Top links", which `<Head>` sets.

## Building for production

`laravel dev` serves the scripts from the Vite dev server. For production, build them once:

```bash
npm run build
```

```text
...
public/build/manifest.json                          1.35 kB │ gzip:   0.35 kB
public/build/assets/app-4ZuH8w0_.css                8.82 kB │ gzip:   2.74 kB
public/build/assets/Index-BrrioDWT.js               2.10 kB │ gzip:   0.81 kB
public/build/assets/app-cMx7rZiA.js               358.66 kB │ gzip: 111.79 kB

✓ built in 126ms
```

Vite writes the files and a `manifest.json` to `public/build`, which `.gitignore` keeps out of git. The root view's `{{vite ...}}` reads the manifest to find the file names, and Laravel hashes it into the asset version. The Deployment chapter builds the assets in a Docker image. `laravel dev` keeps using the Vite dev server after a build.

## Looking at the JSON

You can ask for the page as Inertia does. Once `public/build` exists, the request must carry the current asset version. Without the right `X-Inertia-Version` header, the server answers `409 Conflict` with an `X-Inertia-Location` header, which tells the browser to reload the page; this is how users with old assets open get the new ones after a deploy. Read the version from a first visit, then send it:

```bash
curl -s http://127.0.0.1:8000/links | grep -o '"version":"[^"]*"'
curl -s -H "X-Inertia: true" -H "X-Inertia-Version: 6a24ef04db6ab37f" http://127.0.0.1:8000/links | jq -c "{component, user: .props.auth.user, first: .props.links.data[0]}"
```

```text
"version":"6a24ef04db6ab37f"
{"component":"Links/Index","user":null,"first":{"id":21,"title":"Non dicta iure necessitatibus eum dolorem sit aperiam eaque.","url":"https://nostrum.example.net","votes":46,"author":"Mario Hettinger"}}
```

Use your own version. Before you have run `npm run build` even once, the version is empty and `-H "X-Inertia: true"` alone works. Each link now has five fields, and no email address. The full props also hold the shared `name`, `status` and `auth`, and an `errors` object.

## Forms and validation errors

The create form stays an HTML template in this book, but Inertia handles forms in the same way. Inertia's `<Form>` component, or the `useForm` hook, posts to your handler without a reload. The handler does not change: `r.Validate` fails, and `web.Fail` redirects back. For an Inertia request, the next page gets the messages in its `errors` prop. For example, an Inertia post to `/links` with the URL `not a url` from the links page redirects back, and the next page has:

```json
{"url":"The url field must be a valid URL."}
```

In React, `<Form action="/links" method="post">` gives you `errors.url` to show under the field. The [Inertia docs](https://laravel.com/go/docs/inertia) show full form examples.

## Templates or Inertia

The Links app now uses both. Neither is better in general:

- Use `html/template` views for simple pages: forms, content pages and pages that work without JavaScript. They need no JavaScript build and are quick to write.
- Use Inertia with React for interactive pages, where parts of the page change without a reload, or where you want a component library and TypeScript checks.

Many apps use templates for a few pages, such as login, and Inertia for the rest. Links between the two kinds are normal `<a>` tags.

## Summary

- Inertia renders React pages from Go handlers with `inertia.Render("Links/Index", props)`; the first visit gets HTML, and later visits get JSON.
- `share` in `bootstrap/app.go` adds props to every page, such as `auth.user`.
- Props are public. Map models to small structs such as `LinkItem`, so the page gets no email addresses or other private fields.
- In React, read page props as arguments and shared props with `usePage<Shared>()`, where `Shared` is a `type`, not an `interface`.
- An Inertia `<Link method="post" as="button">` votes without a reload; links to template pages stay `<a>` tags.
- Validation errors arrive in the `errors` prop. `npm run build` writes the production assets, and Inertia requests need the matching `X-Inertia-Version`.

Fetching a page title when someone posts a link should not slow down the request, and the next chapter, Queues and Jobs, moves that work to a background worker.
