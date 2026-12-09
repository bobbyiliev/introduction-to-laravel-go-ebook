# Authentication and Authorization

Authentication answers "who is this visitor", and authorization answers "may this user do this". In this chapter visitors register and log in, only logged-in users can post and vote, every link belongs to the user who posted it, and only that user can delete it. You start from the Links app at the end of the Models and the Query Builder chapter, with `laravel dev` running.

A new Laravel Go app already has the lower layers: the `User` model in `models/user.go`, the `users` table, and the `auth.Session[models.User]{}` middleware in `bootstrap/app.go`, which finds the logged-in user on each request. There is no Breeze or Fortify. You write the register, login and logout handlers and their views yourself. The new files in this chapter import several packages; the text names them, and your editor's Go extension adds the import lines when you save.

## Links belong to users

Start with the data. Each link needs a `user_id` column, so create a migration:

```bash
laravel make:migration add_user_id_to_links_table
```

The command prints ``Migration created at `database/migrations/2026_12_09_165954_add_user_id_to_links_table.go`.``, with your own date and time, and adds the migration to `All`. Because the name ends with `_to_links_table`, the generated function calls `schema.Alter` on `links` instead of creating a table, as `php artisan make:migration` does. Add the column inside the callback:

```go
func addUserIdToLinksTable(ctx context.Context) error {
	return schema.Alter(ctx, "links", func(table *schema.Blueprint) {
		table.ForeignID("user_id").Nullable().Constrained().CascadeOnDelete()
	})
}
```

`ForeignID` adds a `bigint` column, `Constrained` adds a foreign key to `users.id`, and `CascadeOnDelete` deletes a user's links with the user. The column is nullable because the table already holds links without a user. In `models/link.go`, add the key under `ID` and the relationship at the end:

```go
	UserID    *int64    `json:"user_id"`
	// ... Title, URL, Votes, CreatedAt and UpdatedAt stay the same

	User *User `json:"user,omitzero" model:"belongs_to"`
```

`UserID` is a pointer because the column is nullable. `User` is not a column: the `model:"belongs_to"` tag makes it a relationship, like `belongsTo(User::class)` in Eloquent. The foreign key is the relationship's name plus `_id`, so `User` uses `user_id`. The field stays `nil` until you load it, and `omitzero` leaves it out of JSON while it is `nil`.

The seeded data needs owners too. In `database/factories/link.go`, end the factory with `.For("user", User)` after the closing `})`, so each link the factory makes gets a user of its own. Then replace the starter's `database` seeder, which created a "Test User". In `database/seeders/seeders.go`, delete the `database` function and the imports it used, and change its entry in `All` to `{Name: "users", Run: users}`, before the `links` entry.

Create `database/seeders/users.go` in `package seeders`, importing `context`, `app/database/factories` and `app/models`:

```go
// users creates Alex Doe (password "password") and four other users.
func users(ctx context.Context) error {
	_, err := factories.User.Create(ctx, func(user *models.User) {
		user.Name = "Alex Doe"
		user.Email = "alex@example.com"
	})
	if err != nil {
		return err
	}

	_, err = factories.User.CreateMany(ctx, 4)

	return err
}
```

The user factory gives every user the password `password`. In `database/seeders/links.go`, load those users first with `users, err := model.Query[models.User]().Get(ctx)`, check `err`, and create the links with `factories.Link.Recycle(users).CreateMany(ctx, 30)`. `Recycle` makes the factory pick the owners from those users instead of making 30 new users. Add `go.laravel.com/model` and `app/models` to the imports.

A plain `laravel migrate` would add the column but leave `user_id` empty on every existing link, and nobody could delete those links. Start over with fresh data instead:

```bash
laravel migrate:fresh --seed
```

```text
...
Migrating `2026_12_09_165954_add_user_id_to_links_table`...
5 migrations ran.
users  191.4ms
links  5.3ms
Database seeded.
```

## Registering

Create `handlers/registrations/registrations.go`, in `package registrations`. It imports `go.laravel.com/auth`, `go.laravel.com/hash`, `go.laravel.com/model`, `go.laravel.com/validation`, `go.laravel.com/validation/rule`, `go.laravel.com/web` and `app/models`:

```go
// NewUser is the input of the registration form.
type NewUser struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *NewUser) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, model.Unique[models.User]()),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewUser]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{Name: form.Name, Email: form.Email, Password: hashed}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}

	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("links.index").With("status", "Welcome, "+user.Name+".")
}
```

`transform:"lowercase"` lowercases the email before the rules run, because PostgreSQL compares text case by case. `model.Unique[models.User]()` checks that no user has the email yet, `rule.Confirmed` compares the password with the `password_confirmation` field, and `hash.Password` rejects a password too long for bcrypt. `hash.Make` hashes the password with bcrypt and the `BCRYPT_ROUNDS` from `.env`, so the plain password never reaches the database. `auth.Login` logs the new user in; the last argument says whether to remember them. Add a `Create` handler that returns `web.View("auth.register", nil)` for the form.

## Logging in and out

A login creates a session and a logout destroys it, so these handlers go in `handlers/sessions/sessions.go`, in `package sessions`, as in the Laravel Go docs. It imports `auth`, `validation`, `validation/rule` and `web` from `go.laravel.com`:

```go
// Credentials is the input of the login form.
type Credentials struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *Credentials) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Credentials]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Attempt(r, form.Email, form.Password, form.Remember); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntendedRoute("links.index")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("links.index")
}
```

`auth.Attempt` finds the user by email, checks the password against the hash and logs the user in, like `Auth::attempt()`. A wrong email or password becomes a validation error on the `email` field: "These credentials do not match our records." With `Remember` checked, the user also gets a `remember_web` cookie. `auth.RedirectIntendedRoute` sends the user to the page they wanted before they had to log in, or else to `links.index`. `auth.Logout` clears the session and gives it a new ID. `Create` returns `web.View("auth.login", nil)`, as in the registrations package.

The views are forms like the "new link" form from the Views and Templates chapter. Create `resources/views/auth/login.html` with the title "Log in", a form that posts to `{{route "login"}}` with `{{csrfField}}`, an `email` field with `{{old "email"}}` and `{{error "email"}}`, a `password` field with its error, and a "Remember me" checkbox named `remember` with the value `1`.

Create `resources/views/auth/register.html` the same way, posting to `{{route "register"}}`, with `name`, `email`, `password` and `password_confirmation` fields and no checkbox. The complete files are in the `links` folder of the [book's repository](https://github.com/bobbyiliev/introduction-to-laravel-go-ebook), under `resources/views/auth`.

## Protecting routes

Middleware on route groups decides who may reach each route. Open `routes/web.go`, import `go.laravel.com/auth`, `app/handlers/registrations` and `app/handlers/sessions`, and put the routes in two groups between the `links.index` and `links.show` routes:

```go
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/register", registrations.Create).Name("register")
		route.Post("/register", registrations.Store)
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/links/create", links.Create).Name("links.create")
		route.Post("/links", links.Store).Name("links.store")
		route.Post("/links/{link}/vote", links.Vote).Name("links.vote")
		route.Delete("/links/{link}", links.Destroy).Name("links.destroy")
		route.Post("/logout", sessions.Destroy).Name("logout")
	})
```

`auth.Authenticate{}` is the `auth` middleware of Laravel PHP. It sends a guest to the route named `login`, so that name is required, and gives a client that wants JSON a 401. `auth.RedirectIfAuthenticated{}` is `guest`: it sends a logged-in user away from the login and register pages, to `/`, which redirects to `/links`. Ask for the create page as a guest, once as a browser and once as a JSON client:

```bash
curl -s -i http://127.0.0.1:8000/links/create | grep Location
curl -s -H "Accept: application/json" http://127.0.0.1:8000/links/create
```

```text
Location: http://127.0.0.1:8000/login
{"message":"Unauthenticated."}
```

Behind `Authenticate`, `r.User[models.User]()` returns the logged-in user and is never `nil`. In `handlers/links/links.go`, make `Store` save the poster's ID:

```go
	user := r.User[models.User]()

	link := models.Link{UserID: &user.ID, Title: form.Title, URL: form.URL}
```

In a view, the `user` function returns the logged-in user, or nothing for a guest. In `resources/views/layout.html`, replace the "Submit a link" button in the `<nav>`:

```html
            <div class="flex items-center gap-3 text-sm">
                {{with user}}
                    <span>{{.Name}}</span>
                    <form method="POST" action="{{route "logout"}}">
                        {{csrfField}}
                        <button type="submit">Log out</button>
                    </form>
                    <a href="{{route "links.create"}}" class="rounded-md bg-gray-900 px-3 py-1.5 text-white">Submit a link</a>
                {{else}}
                    <a href="{{route "login"}}">Log in</a>
                    <a href="{{route "register"}}">Register</a>
                {{end}}
            </div>
```

## Eager loading the author

To show who posted each link, add `With("user")` to the `Index` query, before `OrderByDesc`. As in Eloquent, Laravel then loads the users of all the links on the page in one more query (`where "users"."id" in (...)`), instead of one query per link. Then, in `resources/views/links/index.html`, put `{{with .User}}by {{.Name}} · {{end}}` in front of the details link.

The string is the relationship's name, the field name in snake case: `"user"`, not the Go field name `"User"`. The compiler cannot check it. With `With("User")` the app builds, and the page fails with a 500 error: `model: Link has no relationship "User": its relationships are user`.

## A policy for deleting

Any logged-in user may still delete any link. A policy is a function that returns an `auth.Ability`, which decides for one user. Create `policies/link.go`, in `package policies`, importing `context`, `go.laravel.com/auth` and `app/models`:

```go
// DeleteLink allows only the user who posted the link to delete it.
func DeleteLink(link *models.Link) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(link.UserID != nil && *link.UserID == user.ID)
	}
}
```

`auth.Allow` returns `nil` for true and a denial for false. Guests are denied before the function runs, so `user` is never `nil`, and there is nothing to register. In `Destroy`, check the ability after `FromRoute`, and add `go.laravel.com/auth` and `app/policies` to the imports:

```go
	if err := auth.Authorize(r, policies.DeleteLink(&link)); err != nil {
		return web.Fail(err)
	}
```

Like `Gate::authorize()`, `auth.Authorize` returns a denial, and `web.Fail` answers 403 with "This action is unauthorized."

The Delete button should only appear for the owner. A view can only call the functions you give it, so add one in `bootstrap/app.go`. Import `context`, `html/template` and `app/policies`, add `ViewFuncs: viewFuncs,` under `Views: resources.Views,`, and add the function at the end of the file:

```go
// viewFuncs adds our own functions to every view.
func viewFuncs(ctx context.Context) template.FuncMap {
	return template.FuncMap{
		"deleteLink": func(link models.Link) auth.Ability[models.User] {
			return policies.DeleteLink(&link)
		},
	}
}
```

A view holds values, not pointers, so the function takes a `models.Link` and passes its address. In `resources/views/links/show.html`, wrap the delete form in `{{if can (deleteLink .)}}` and `{{end}}`, like `@can` in Blade. Without the `ViewFuncs` entry, the page fails with `function "deleteLink" not defined`. Hiding the button does not protect the route; the `auth.Authorize` call does.

To try it all, open http://127.0.0.1:8000/links/create as a guest, and you land on the login form. Log in as `Alex@Example.com` with the password `password`: the email is lowercased, and you return to the create form. Delete a link that Alex posted and you see "Link deleted."; on other users' links there is no Delete button, and a delete request sent anyway gets `403 Forbidden`. Log out and register with Alex's email and the password `short`, and the form shows "The email has already been taken." and "The password field must be at least 8 characters.". Register as "Sam Roe" with a longer password, and you are logged in with "Welcome, Sam Roe.". The `users` table stores the password as a bcrypt hash that starts with `$2y$12$`. The [authentication docs](https://laravel.com/go/docs/authentication) cover rate limiting and password resets, and the [authorization docs](https://laravel.com/go/docs/authorization) cover more policy patterns.

## Summary

- The starter has the `User` model and the `auth.Session` middleware; you write the register, login and logout handlers.
- `hash.Make` hashes passwords, `auth.Attempt` checks a password and logs in, `auth.Login` logs in a user you have, and `auth.Logout` logs out.
- `auth.Authenticate{}` and `auth.RedirectIfAuthenticated{}` protect route groups. `r.User[models.User]()` and the view function `user` return the current user.
- A `model:"belongs_to"` field defines a relationship, and `With("user")` loads it by its lowercase name.
- A policy returns an `auth.Ability`. `auth.Authorize` enforces it, and `can` in a view needs a `ViewFuncs` entry.

Every vote still reloads the whole page, and the next chapter, Inertia and React, turns the links list into a React page.
