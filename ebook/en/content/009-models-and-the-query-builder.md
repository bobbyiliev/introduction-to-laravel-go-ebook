# Models and the Query Builder

A model connects a Go struct to a database table, so you can read and write rows without writing SQL. In this chapter the Links pages stop using the list in memory and use the `links` table instead, and you add voting and deleting. You need the Links app from the end of the Database, Migrations and Seeding chapter, with the database container running, the seeded links in the table and `laravel dev` running.

## The Link model

The previous chapter created `models/link.go` so the factory had a type to fill:

```go
type Link struct {
	ID        int64     `json:"id"`
	Title     *string   `json:"title"`
	URL       string    `json:"url"`
	Votes     int64     `json:"votes" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
```

A model is a plain struct with one field per column. It has no base class, and no code is generated. Laravel Go reads the struct and follows a few rules:

- **Table.** The struct name in snake case, made plural: `Link` reads the `links` table. A method `func (Link) TableName() string` picks another table.
- **Columns.** Each field name in snake case: `CreatedAt` is `created_at`, and `URL` is `url`. A `db:"name"` tag picks another column.
- **NULL.** A nullable column uses a pointer. `Title` is a `*string`, and a `nil` title is SQL `NULL`.
- **Defaults.** `db:",default"` marks a column with a database default. When `Votes` is `0`, an insert leaves the column out, PostgreSQL uses its default, and Laravel reads the stored value back into the struct.
- **Timestamps.** Laravel fills `CreatedAt` and `UpdatedAt` on create and refreshes `UpdatedAt` on every update.

The `json` tags only decide how a link looks in JSON responses. Compared with Eloquent, there is no `$fillable`, no `$casts` and no magic attribute: each column is a typed field, and the compiler checks every use of it.

## Reading rows with model.Query

`model.Query[models.Link]()` starts a query for links. You chain clauses on it, and a method that takes a context runs it. Open `handlers/links/links.go`, delete the in-memory `Link` type, the `sample` slice and the `find` helper, and change the imports, `IndexPage` and `Index`:

```go
import (
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// IndexPage is the data the links.index view reads.
type IndexPage struct {
	Links []models.Link
}

func Index(r *web.Request) *web.Response {
	links, err := model.Query[models.Link]().
		OrderByDesc("votes").
		Latest("id").
		Limit(20).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.View("links.index", IndexPage{Links: links})
}
```

`Get(r)` runs the query and returns a `[]models.Link`. You pass the request `r` because it carries the database connection, as the Go for Laravel Developers chapter explained. `OrderByDesc("votes")` puts the most voted links first, and `Latest("id")` breaks ties with the newest link. Give `APIIndex` the same query and return `web.JSON(links)`. In `resources/views/links/index.html`, change the heading "Latest links" to "Top links", in the `head` block and in the `<h1>`.

The query builder has the clauses you know from Eloquent:

| Laravel Go | SQL |
|------------|-----|
| `WhereEq("votes", 0)`, also `WhereNe`, `WhereLt`, `WhereLe`, `WhereGt`, `WhereGe` | `where votes = 0` |
| `Where("title", "like", "%Go%")` | a condition with any operator |
| `WhereNull("title")`, `WhereNotNull("title")` | `is null`, `is not null` |
| `WhereIn("id", []int64{1, 2})` | `in (1, 2)` |
| `OrderBy("title")`, `OrderByDesc("votes")`, `Latest("created_at")` | `order by` |
| `Limit(10)`, `Offset(20)` | `limit`, `offset` |

`Get` returns every matching row, `First(r)` the first one, `Count(r)` a number and `Exists(r)` a `bool`. For example, `model.Query[models.Link]().WhereGt("votes", 40).Count(r)` counts the popular links. `Show` and `Store` still use the old slice, so the app compiles again after the next two sections.

## Finding one link

In Laravel PHP, a route parameter typed as `Link $link` loads the model for you. Laravel Go does the same with `model.FromRoute`. Replace `Show`:

```go
func Show(r *web.Request) *web.Response {
	link, err := model.FromRoute[models.Link](r, "link")
	if err != nil {
		return web.Fail(err)
	}

	return web.View("links.show", link)
}
```

`FromRoute` reads the `{link}` parameter, parses it into the type of the `ID` field and loads the row. When no row matches, or the parameter is not a number, it returns a "not found" error, and `web.Fail` turns that into a 404. When you already have the ID as a number, `model.Find[models.Link](r, id)` loads the row the same way.

## Creating links

`model.Create` inserts a struct and fills in its new ID, its timestamps and its default values. Replace the in-memory code at the end of `Store`:

```go
	link := models.Link{Title: form.Title, URL: form.URL}
	if err := model.Create(r, &link); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("links.index").With("status", "Link added.")
```

You pass `&link`, a pointer, so `Create` can write the new ID into your variable. The handler copies two fields from the validated `NewLink` form into the model. Never validate a request straight into a model struct: a visitor could then set fields the form never showed, such as `votes`. This is how Laravel Go protects you where Laravel PHP uses `$fillable`.

Now the app compiles. Check that the pages work, including a link that does not exist and a path that is not a number:

```bash
for id in 1 999 hello; do curl -s -o /dev/null -w "$id %{http_code}\n" http://127.0.0.1:8000/links/$id; done
```

```text
1 200
999 404
hello 404
```

Submit two links from the form at http://127.0.0.1:8000/links/create, `https://go.dev` without a title and `https://laravel.com` with the title "Laravel". Then look at the table:

```bash
docker exec links-db psql -U postgres links -c "select id, title, url, votes from links order by id desc limit 2"
```

```text
 id |  title  |         url         | votes
----+---------+---------------------+-------
 32 | Laravel | https://laravel.com |     0
 31 |         | https://go.dev      |     0
(2 rows)
```

`NewLink.Title` is a `*string`, so the empty title became `NULL`, and `votes` got its default. The page for link 31 shows the URL as its title, thanks to `default .URL` in the view.

## Seeing the SQL

To see the SQL that Laravel writes, set `LOG_LEVEL=debug` in `.env`. `laravel dev` restarts when `.env` changes, and each query appears in its output. Reload the index page:

```text
[server] time=2026-12-09T17:23:45.951Z level=DEBUG msg=query sql="select \"links\".\"id\", \"links\".\"title\", \"links\".\"url\", \"links\".\"votes\", \"links\".\"created_at\", \"links\".\"updated_at\" from \"links\" order by \"links\".\"votes\" desc, \"links\".\"id\" desc limit 20" duration_ms=4.951 dialect=postgres
```

Laravel also checks every column name against the model. A misspelled column is a bug in your code, so it panics instead of returning an error. With `OrderByDesc("vote")`, the page fails with a 500 error and this message:

```text
model: Link has no column "vote": its columns are id, title, url, votes, created_at, updated_at
```

Never pass a column name that a visitor sent, such as a sort parameter, straight to a query; check it against a list of allowed names first. Set `LOG_LEVEL` back to `info` when you are done.

## Paginating the index

`Limit(20)` hides every link after the twentieth. `Paginate` loads one page of rows and counts the rest. Add `go.laravel.com/pagination` and `app/services` to the imports, then change `IndexPage` and the end of the query in both `Index` and `APIIndex`:

```go
type IndexPage struct {
	Links *pagination.Paginator[models.Link]
}
```

```go
		Latest("id").
		Paginate(r, r.Page(services.From(r).LinksPerPage))
```

`r.Page(20)` reads the `?page=` query parameter and asks for 20 rows per page. The number comes from the `LINKS_PER_PAGE` setting from the Project Structure and Configuration chapter. `Paginate` returns a `*pagination.Paginator[models.Link]`, a generic type that holds one page of links.

In `index.html`, change `{{range .Links}}` to `{{range .Links.Items}}`, which calls the paginator's `Items` method. Then render the page links with the `pagination::links` view that comes with Laravel Go, between the closing `</ul>` and `{{end}}`:

```html
<div class="mt-4">{{template "pagination::links" .Links}}</div>
```

The page links use Tailwind classes that the starter lists in `resources/css/app.css`, so keep the `@source inline(...)` line there. In JSON, a paginator has the same shape as in Laravel PHP: the rows under `data`, next to fields such as `current_page`, `per_page`, `total` and `next_page_url`. With 32 links, `curl -s "http://127.0.0.1:8000/api/links?page=2" | jq .total` prints `32`, and `.from` and `.to` are `21` and `32`.

## Voting and deleting

Two more actions finish the links pages. Add them to `handlers/links/links.go`, above `APIIndex`:

```go
func Vote(r *web.Request) *web.Response {
	link, err := model.FromRoute[models.Link](r, "link")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Increment(r, &link, "votes", 1); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	link, err := model.FromRoute[models.Link](r, "link")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &link); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("links.index").With("status", "Link deleted.")
}
```

`model.Increment` adds to the column in SQL, so two votes at the same moment both count, refreshes `updated_at` and copies the new values into `link`. With `LOG_LEVEL=debug`, the log shows `update "links" set "updated_at" = $1, "votes" = "votes" + $2 where "id" = $3 returning "updated_at", "votes"`. To change other columns, `model.Update(r, &link, db.Values{"title": "Go"})` from `go.laravel.com/db` writes only the columns you name, plus `updated_at`.

Register both routes in `routes/web.go`, under the `links.show` route:

```go
	route.Post("/links/{link}/vote", links.Vote).Name("links.vote")
	route.Delete("/links/{link}", links.Destroy).Name("links.destroy")
```

In `index.html`, give the `<li>` the classes `flex items-center gap-3` and put a vote form in front of the link:

```html
            <form method="POST" action="{{route "links.vote" "link" .ID}}">
                {{csrfField}}
                <button type="submit" class="rounded-md border border-gray-300 px-2 text-sm">▲ {{.Votes}}</button>
            </form>
```

An HTML form can only send GET and POST, so the delete form sends POST with a hidden `_method` field, which `{{methodField "DELETE"}}` adds, like `@method('DELETE')` in Blade. In `resources/views/links/show.html`, replace the votes line:

```html
<p class="mt-2 text-sm text-gray-500">{{.Votes}} votes, added {{forHumans .CreatedAt}}</p>
<form method="POST" action="{{route "links.destroy" "link" .ID}}" class="mt-4">
    {{csrfField}}
    {{methodField "DELETE"}}
    <button type="submit" class="text-sm text-red-600">Delete</button>
</form>
```

`forHumans` prints a time such as "1 minute ago", like Carbon's `diffForHumans`. Open http://127.0.0.1:8000/links and click a vote button: the count goes up by one and you stay on the list. Open the details of the `https://go.dev` link and click **Delete**: you land on the list with "Link deleted.", and `/links/31` now answers 404. For now anyone can vote and delete; the next chapter changes that.

## Queries without a model

Sometimes you want numbers or a few columns, not models. `db.Table` from `go.laravel.com/db` starts a query on a table by name, like `DB::table()` in Laravel PHP:

```go
popular := db.Table("links").WhereGt("votes", 40)

count, err := popular.Count(r)
urls, err := popular.OrderByDesc("votes").Limit(3).Pluck[string](r, "url")
total, err := db.Table("links").Sum[int64](r, "votes")
```

With the seeded data in a test handler, `count` was `7`, `urls` held three URLs such as `https://omnis.example.net`, and `total` was `944`. Your numbers differ, because the factory picks random votes. `Pluck` and `Sum` take the result type in brackets. `popular.ToSQL(r)` returns the SQL without running it: `select * from "links" where "votes" > $1`, with the value `40`. `db.Table` does not check column names or set timestamps, so prefer `model.Query` when a model exists. The [models docs](https://laravel.com/go/docs/models) and the [query builder docs](https://laravel.com/go/docs/queries) list every method.

## Summary

- A model is a struct: field names map to snake case columns, pointers hold `NULL`, `db:",default"` keeps database defaults, and the timestamps fill themselves.
- `model.Query[models.Link]()` builds a query with `WhereEq`, `OrderByDesc`, `Latest`, `Limit` and more. `Get`, `First`, `Count` and `Paginate` run it, with the request as the context.
- `model.FromRoute` loads the model for a route parameter and turns a missing row into a 404.
- `model.Create`, `model.Update`, `model.Increment` and `model.Delete` write rows. Copy validated form fields into the model; never validate into it.
- `Paginate` with `r.Page` gives pages for views, with `pagination::links`, and for JSON.
- `db.Table` runs queries on a table without a model.

Anyone can now vote on and delete any link, and the next chapter, Authentication and Authorization, adds users, logins and rules about who may do what.
