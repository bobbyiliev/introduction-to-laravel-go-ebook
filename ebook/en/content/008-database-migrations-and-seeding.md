# Database, Migrations and Seeding

So far the links live in a Go slice and disappear on every restart. In this chapter you create a `links` table with a migration and fill it with test data from a factory and a seeder. The pages switch to the database in the next chapter. You need the `links-db` PostgreSQL container from the Your First App chapter running, and the app at the end of the Requests and Validation chapter.

## The database connection

Laravel Go reads the connection from one line in `.env`, which you set in the Your First App chapter: `DATABASE_URL=postgres://postgres:secret@127.0.0.1:5432/links`. The scheme at the start of the URL picks the driver. Each driver is a Go package, and only the drivers in the `Drivers` list in `bootstrap/app.go` are compiled into your app. A new app lists `postgres.Driver`, and the same options pass your migrations (`migrations.All`) and seeders (`seeders.All`) to Laravel. Three databases are supported:

| Database | Package and driver | Example URL |
|----------|--------------------|-------------|
| PostgreSQL | `go.laravel.com/db/postgres`, `postgres.Driver` | `postgres://postgres:secret@127.0.0.1:5432/links` |
| MySQL or MariaDB | `go.laravel.com/db/mysql`, `mysql.Driver` | `mysql://...` or `mariadb://...` |
| SQLite | `go.laravel.com/db/sqlite`, `sqlite.Driver` | `sqlite:storage/database.sqlite` |

To switch, put the other driver in the `Drivers` list and change `DATABASE_URL`. The SQLite driver is written in Go, so it needs no C compiler, which makes it a good fit for small apps. This book stays on PostgreSQL. The [database docs](https://laravel.com/go/docs/database) cover read replicas and more than one connection.

## Creating a migration

A migration is a Go function that changes the schema. Generate one for the `links` table:

```bash
laravel make:migration create_links_table
```

```text
Migration created at `database/migrations/2026_12_09_172814_create_links_table.go`.
```

The name starts with the current time in UTC, so your file has a different name. Because the name starts with `create_` and ends with `_table`, the command guessed the table and wrote a function `createLinksTable` that creates `links` with an `id` and timestamps. The command also added a line to the `All` list in `database/migrations/migrations.go`:

```go
var All = []db.Migration{
	// ...
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_09_172814_create_links_table", Run: createLinksTable},
}
```

Go cannot look for functions in a folder while the program runs, so the app needs this list. `make:migration` adds each new migration to it. A migration file you create by hand is not run until you add it to `All` yourself, and `migrate:status` warns about it with a line such as ``The migration in `database/migrations/2026_12_09_180000_add_example.go` isn't in `All`, so `migrate` doesn't run it.`` There is no `make:model`, `make:factory` or `make:seeder` in this version. The only generators are `make:migration`, `make:job` and `make:command`, so you write the model, factory and seeder files by hand below.

## The schema builder

Open the new migration file and add the columns for a link:

```go
package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createLinksTable(ctx context.Context) error {
	return schema.Create(ctx, "links", func(table *schema.Blueprint) {
		table.ID()
		table.String("title").Nullable()
		table.String("url").Length(2048)
		table.Integer("votes").Default(0)
		table.Timestamps()
	})
}
```

Instead of a class with `up()` and `down()` methods as in Laravel PHP, a migration is one function that takes a context and returns an error. `schema.Create` works like `Schema::create`, and `table` is the blueprint you add columns to. Most column names are the same too, and the [schema docs](https://laravel.com/go/docs/schema) list them all:

- `ID()` is an auto-incrementing `bigint` primary key named `id`.
- `String` is a `varchar` of 255 characters. The URL gets `.Length(2048)` to match the `rule.Max(2048)` from the `NewLink` form.
- Columns are `NOT NULL` unless you add `.Nullable()`. The title is optional in the form, so it may be `NULL`.
- `.Default(0)` gives new links zero votes.
- `Timestamps()` adds nullable `created_at` and `updated_at` columns.

## Running migrations

`migrate:status` lists each migration and whether it has run:

```bash
laravel migrate:status
```

```text
Migration                             Batch  Status
0001_01_01_000000_create_users_table  1      ran
0001_01_01_000001_create_cache_table  1      ran
0001_01_01_000002_create_jobs_table   1      ran
2026_12_09_172814_create_links_table         pending
```

Run the pending one. The `laravel` command builds your app first, so the new file is included:

```bash
laravel migrate
```

```text
Migrating `2026_12_09_172814_create_links_table`...
1 migration ran.
```

Run `laravel migrate:status` again and the new migration shows `2      ran`: it ran in the second batch. Look at the table with `psql` inside the database container:

```bash
docker exec -it links-db psql -U postgres links
```

```text
links=# \d links
                                          Table "public.links"
   Column   |              Type              | Collation | Nullable |              Default
------------+--------------------------------+-----------+----------+-----------------------------------
 id         | bigint                         |           | not null | nextval('links_id_seq'::regclass)
 title      | character varying(255)         |           |          |
 url        | character varying(2048)        |           | not null |
 votes      | integer                        |           | not null | 0
 created_at | timestamp(6) without time zone |           |          |
 updated_at | timestamp(6) without time zone |           |          |
Indexes:
    "links_pkey" PRIMARY KEY, btree (id)
```

Type `\q` to leave `psql`.

## Forward-only migrations

Laravel Go migrations have no `down` function and there is no `migrate:rollback`. To change or undo a table in an app that is already deployed, write a new migration, for example one that calls `schema.Alter` and `table.DropColumn`. Laravel records each migration's `Name` in the `migrations` table, so never edit or rename a migration that has run anywhere else: an edited one does not run again, and a renamed one runs a second time.

On your own machine, before you share a migration, you can edit it and rebuild the whole database with `laravel migrate:fresh`, which drops every table and runs all migrations from the start. It deletes all data, so only use it on a development database. With `APP_ENV=local` it does not ask for confirmation. In production, `migrate` and `migrate:fresh` ask first, and a deploy script passes `--force`, as the Deployment chapter shows.

## A model for the factory

A factory builds rows from a Go type, so the `links` table needs a model first. A model in Laravel Go is a plain struct, with one field per column. Create `models/link.go`:

```go
package models

import "time"

type Link struct {
	ID        int64     `json:"id"`
	Title     *string   `json:"title"`
	URL       string    `json:"url"`
	Votes     int64     `json:"votes" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
```

Laravel finds the table from the struct name (`Link` is `links`) and each column from the field name (`CreatedAt` is `created_at`). `Title` is a `*string` because the column may be `NULL`. The `db:",default"` tag tells Laravel to leave `votes` out of an insert when it is zero, so the database default applies. The Models and the Query Builder chapter explains models and their tags in full. This `Link` is a different type from the in-memory `links.Link` in the handlers, which stays until that chapter.

## A factory

A factory gives each column a fake default value, for seeders and tests. Create `database/factories/link.go`:

```go
package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

// Link makes a link with a random title, URL and vote count.
var Link = factory.New(func(fake *factory.Faker) models.Link {
	return models.Link{
		Title: new(fake.Sentence()),
		URL:   fake.URL(),
		Votes: int64(fake.Number(0, 50)),
	}
})
```

`factory.New` takes a function that returns a new `models.Link`, and `fake` generates the values. The ID and the timestamps are left out, because the database and Laravel fill them in. `new(fake.Sentence())` makes a pointer to the sentence, which `Title` needs. This form of `new`, with a value instead of a type, arrived in Go 1.26; the starter's `database/factories/user.go` uses it too. `fake.URL()` returns addresses at `example.com`, `example.org` and `example.net`, which are reserved for examples.

## A seeder

A seeder is a function that writes rows. Create `database/seeders/links.go`:

```go
package seeders

import (
	"context"

	"app/database/factories"
)

func links(ctx context.Context) error {
	_, err := factories.Link.CreateMany(ctx, 30)

	return err
}
```

`CreateMany` inserts 30 links and returns them, which this seeder does not need. Like migrations, seeders are listed in code. Open `database/seeders/seeders.go` and add the seeder to `All`, after the starter's `database` seeder:

```go
var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
	{Name: "links", Run: links},
}
```

`laravel db:seed` runs every seeder in the list, in order:

```bash
laravel db:seed
```

```text
database  200.2ms
links  0.9ms
Database seeded.
```

The starter's `database` seeder created a user called `Test User`, and `links` created 30 links.

## Seeding again

Run `laravel db:seed` a second time and it fails:

```text
database failed  202.4ms
ERROR: duplicate key value violates unique constraint "users_email_unique" (SQLSTATE 23505) (SQL: insert into "users" ("created_at", "email", "email_verified_at", "name", "password", "remember_token", "updated_at") values ($1, $2, $3, $4, $5, $6, $7) returning "id", "name", "email", "email_verified_at", "password", "remember_token", "created_at", "updated_at")
```

The starter's seeder creates `test@example.com` every time, and the `email` column is unique. The whole `db:seed` run is one transaction, so the failed run wrote no links either. This book avoids the problem in two ways. To add more links, run only the `links` seeder by its name: `laravel db:seed links`. To start over, rebuild and seed the database in one command:

```bash
laravel migrate:fresh --seed
```

```text
Dropping all tables...
Migrating `0001_01_01_000000_create_users_table`...
Migrating `0001_01_01_000001_create_cache_table`...
Migrating `0001_01_01_000002_create_jobs_table`...
Migrating `2026_12_09_172814_create_links_table`...
4 migrations ran.
database  193.0ms
links  1.8ms
Database seeded.
```

The Authentication and Authorization chapter replaces the starter's seeder with one that creates the user Alex Doe.

![The laravel make:migration command writes a new migration file and adds it to All in migrations.go, laravel migrate runs the pending entries in migrations.All and records each name in the migrations table, and laravel db:seed runs the seeders in seeders.All, which use factories.Link to insert rows into the links table](../assets/images/migrate-and-seed.png)

Check the rows in `psql`. Your titles and URLs are different, because the faker picks random values:

```bash
docker exec -it links-db psql -U postgres links -c "select id, title, url, votes from links order by id limit 5"
```

```text
 id |                                    title                                     |             url             | votes
----+------------------------------------------------------------------------------+-----------------------------+-------
  1 | Inventore numquam ea assumenda fugiat harum consequatur occaecati esse amet. | https://dolore.example.net  |    24
  2 | Sunt voluptates harum facere vero eum.                                       | https://ducimus.example.org |    36
  3 | Quis sequi commodi explicabo.                                                | https://error.example.com   |    12
  4 | Quae repellat minus iste rerum dolorem inventore et.                         | https://porro.example.net   |    45
  5 | Numquam sit sapiente ipsa voluptatibus eius nostrum ipsa.                    | https://sunt.example.org    |    37
(5 rows)
```

The pages at `/links` still show the three links from the slice. That changes in the next chapter.

## Summary

- `DATABASE_URL` picks the database, and `Drivers` in `bootstrap/app.go` lists the drivers compiled into the app.
- `laravel make:migration create_links_table` writes a migration function and adds it to `All` in `database/migrations/migrations.go`. A file you write by hand must be added there yourself.
- The schema builder (`ID`, `String`, `Integer`, `Nullable`, `Default`, `Timestamps`) describes the table. `migrate` runs pending migrations and `migrate:status` shows them.
- Migrations only run forward. Write a new migration to change a table, and use `migrate:fresh` only on your development database.
- Models, factories and seeders are written by hand. Seeders go in `All` in `database/seeders/seeders.go`.
- The starter's seeder fails when it runs twice, so use `db:seed links` or `migrate:fresh --seed`.

The table is full of links, and in the next chapter, Models and the Query Builder, the pages read and write them through the `Link` model.
