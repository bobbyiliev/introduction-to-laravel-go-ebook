# Go for Laravel Developers

A Laravel Go app is ordinary Go code, so you need to read Go before you build one. This chapter teaches the parts of Go you meet in this book, with small programs you run yourself and the PHP you know next to them. You need Go 1.27 or later; if you have not installed it yet, follow the first steps of the Your First App chapter and come back. For more Go, take the [Tour of Go](https://go.dev/tour/).

## Your first program

Go code lives in a module: a folder with a `go.mod` file that names it. Every Laravel Go app is a module named `app`, so use the same name for a practice folder:

```bash
mkdir go-practice && cd go-practice
go mod init app
```

Go answers `go: creating new go.mod: module app`. Create `main.go`:

```go
package main

import "fmt"

func main() {
	name := "Links"
	votes := 3
	votes++

	fmt.Printf("%s has %d votes\n", name, votes)
}
```

```bash
go run .
```

```text
Links has 4 votes
```

Every file starts with a `package` line, and the package `main` with a function `main` is a program. `import "fmt"` loads the standard formatting package, a bit like a `use` line in PHP. `go run .` compiles the folder and runs the result; there is no interpreter. For the next examples, edit `main.go` and run `go run .` again. When an example shows only functions, keep `package main` and import the packages the text names.

Every value has a type, and a variable keeps its type. `:=` declares a variable and takes its type from the value, so `votes` is an `int`, and `votes = "many"` would not compile. Plain `=` assigns to a variable that already exists. The compiler is strict in other ways too: an unused variable or import stops the build (`declared and not used: votes`).

## Errors instead of exceptions

A function can return several values. A function that can fail returns its result and an `error` last. Import `errors` and `fmt`:

```go
func findTitle(id int) (string, error) {
	if id != 1 {
		return "", errors.New("link not found")
	}
	return "The Go Programming Language", nil
}

func main() {
	title, err := findTitle(1)
	fmt.Println(title, err)

	_, err = findTitle(7)
	fmt.Println(fmt.Errorf("show link 7: %w", err))
}
```

```text
The Go Programming Language <nil>
show link 7: link not found
```

`nil` means "no value", like PHP's `null`, and an `err` that is `nil` means success. `_` throws away a value you do not need. `fmt.Errorf` with `%w` adds context to an error and keeps the original inside it. Go has no exceptions. In PHP you write the happy path and catch problems in a `try` block. In Go you check the error right after each call and return early. Almost every handler in this book has this shape:

```go
form, err := r.Validate[NewLink]()
if err != nil {
	return web.Fail(err)
}
```

`web.Fail` turns the error into the right response: a redirect back to the form with the errors, a 422 JSON response, a 404 or a 500.

## Packages, structs and methods

A package is a folder of `.go` files with the same `package` line. You import your own packages by the module name plus the folder, such as `app/models`. Create `models/link.go`:

```go
package models

import "strings"

type Link struct {
	Title string
	URL   string
	Votes int
}

func (l Link) IsSecure() bool {
	return strings.HasPrefix(l.URL, "https://")
}

func (l *Link) Upvote() {
	l.Votes++
}
```

A struct groups named fields. It is the closest thing Go has to a PHP class, and every Laravel Go model is one. A method is a function with a receiver, the `(l Link)` before its name. The receiver plays the role of `$this`, but you name it yourself, usually with one letter. Replace `main.go`:

```go
package main

import (
	"fmt"

	"app/models"
)

func main() {
	link := models.Link{Title: "Go", URL: "https://go.dev"}
	link.Upvote()
	link.Upvote()

	fmt.Println(link.Votes, link.IsSecure())
}
```

```text
2 true
```

`IsSecure` has a value receiver, `Link`, so it works on a copy. `Upvote` has a pointer receiver, `*Link`, so it changes the original. Remove the `*` from `Upvote` and the program prints `0 true`, because each call changes a copy. Use a pointer receiver when a method changes the struct. You will write `func (f *NewLink) Rules()` the same way.

Names that start with a capital letter (`Link`, `Votes`, `Upvote`) are exported, so other packages can use them. Lowercase names stay inside their package; Go has no `public` or `private` keywords. If `main.go` used `link.votes`, the build would fail with `link.votes undefined (type models.Link has no field or method votes, but does have field Votes)`.

## Pointers, nil and struct tags

A pointer holds the address of a value. `&x` gives the address of `x`, and the type `*T` means "a pointer to a T". A pointer can be `nil`, which is how Laravel Go models a nullable column: a `time.Time` always holds a time, while a `*time.Time` can be `nil` for SQL `NULL`.

Struct tags are the strings in backticks after a field. They do nothing on their own, but packages read them. Here is a shortened `User` model from a new Laravel Go app:

```go
type User struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
}
```

The standard `encoding/json` package, and Inertia props built on it, take each key from the `json` tag. `json:"-"` keeps the password hash out of every response, and a `nil` `EmailVerifiedAt` becomes `"email_verified_at":null`. Check a pointer for `nil` before you read through it: reading through a `nil` pointer stops the program with a panic (`invalid memory address or nil pointer dereference`). Laravel Go turns a panic in a handler into a 500 error page, but it is still a bug.

Tags, a pointer receiver and pointers to fields meet in the validation structs from the Requests and Validation chapter:

```go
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

`&f.Title` is a pointer to the `Title` field. Laravel Go uses it to find the field's `json` name, so a misspelled field is a compile error. `Title` itself is a `*string` because the title is optional: when the form leaves it out or sends it empty, it is `nil`.

## Slices and maps

PHP has one array type for lists and for key-value data. Go has two: a slice is an ordered list, and a map stores values by key. Replace `main.go` with a program that imports only `fmt`:

```go
func main() {
	urls := []string{"https://go.dev", "https://laravel.com"}
	urls = append(urls, "https://www.postgresql.org")
	for i, url := range urls {
		fmt.Println(i, url)
	}
	votes := map[string]int{"https://go.dev": 4}
	votes["https://go.dev"]++
	count, ok := votes["https://example.com"]
	fmt.Println(len(urls), votes["https://go.dev"], count, ok)
}
```

```text
0 https://go.dev
1 https://laravel.com
2 https://www.postgresql.org
3 5 0 false
```

`append` returns the slice with a new item, and `range` loops like `foreach`. A missing map key gives the type's zero value (`0` here), and the second value, `ok`, says whether the key exists. Maps have no fixed order. Queries in Laravel Go return slices, such as `[]models.Link`.

## Generics

A generic function takes a type as a parameter, written in square brackets:

```go
func First[T any](items []T) T {
	return items[0]
}
```

`T` stands for any type, and Go works it out from the argument: `First([]string{"go", "laravel"})` returns the string `"go"`, and `First([]int{4, 9})` returns the int `4`. Laravel Go uses generics so you can say which model or form you mean. `model.Query[models.Link]()` starts a query for links, and its `Get` method returns a `[]models.Link`. `r.Validate[NewLink]()` returns a filled `NewLink`. You never cast results as you might in PHP.

## Interfaces and context.Context

An interface is a list of methods. Any type that has those methods satisfies it; there is no `implements` keyword. The built-in `error` type is an interface with one method, `Error() string`. You rarely write interfaces in this book, but you use one all the time: `context.Context`. A context carries a deadline, a cancel signal and values for one request or job. By convention it is a function's first parameter, named `ctx`. In Laravel Go it also carries your application, which is how a query finds the database. In a handler, the request `r` satisfies `context.Context`, so you pass `r`, as in `model.Query[models.Link]().Get(r)`. A queued job or a console command receives a `ctx` instead, for example in a job's `Handle(ctx context.Context) error` method. Give your own helper functions a `ctx context.Context` parameter, so they work from handlers, jobs and tests. The [context guide](https://laravel.com/go/docs/context) has more.

## Dependencies with go mod tidy

Go modules replace Composer: `go.mod` and `go.sum` play the part of `composer.json` and `composer.lock`. Replace `main.go` with a program that imports `fmt` and `golang.org/x/net/publicsuffix`, a package from outside the standard library:

```go
func main() {
	domain, err := publicsuffix.EffectiveTLDPlusOne("www.postgresql.org")
	fmt.Println(domain, err)
}
```

`go run .` refuses with `no required module provides package golang.org/x/net/publicsuffix`. `go mod tidy` adds every module your code imports to `go.mod` and removes the ones it no longer uses:

```bash
go mod tidy
go run .
```

```text
go: finding module for package golang.org/x/net/publicsuffix
go: downloading golang.org/x/net v0.64.0
go: found golang.org/x/net/publicsuffix in golang.org/x/net v0.64.0
postgresql.org <nil>
```

## Testing with go test

Go has testing built in. A test file ends in `_test.go`, and each test is a function named `TestSomething` that takes a `*testing.T`. Create `models/link_test.go`, then run every test in this folder and the folders below it (`./...`):

```go
package models

import "testing"

func TestUpvote(t *testing.T) {
	link := Link{Title: "Go", URL: "https://go.dev"}
	link.Upvote()

	if link.Votes != 1 {
		t.Errorf("Votes = %d, want 1", link.Votes)
	}
}
```

```bash
go test ./...
```

```text
?   	app	[no test files]
ok  	app/models	0.001s
```

The standard library has no assertion helpers: you compare with `if` and report with `t.Errorf`. When a test fails, the output names the test and the line, for example `link_test.go:10: Votes = 2, want 1`. Add `-v` to list each test, or `-run TestUpvote` to run one. The Testing chapter adds Laravel Go's HTTP and database helpers on top.

## Formatting with gofmt

Go has one official code style, and `gofmt` applies it, so teams do not argue about tabs or spaces. `gofmt -l .` lists the files that need formatting, and `gofmt -w .` rewrites them. Most editors run it when you save, once the Go extension is installed. The Laravel Go docs also suggest `go vet ./...`, which reports code that compiles but is likely wrong.

## Summary

- `go mod init`, `go run .`, `go mod tidy`, `go test ./...` and `gofmt -w .` are the Go commands you use most. A Laravel Go app is always the module `app`.
- Functions return an `error` last; check `if err != nil` after each call instead of catching exceptions.
- Structs hold data, methods with a pointer receiver such as `func (f *NewLink) Rules()` can change it, and capitalized names are exported.
- A pointer can be `nil`, which models a nullable column, and struct tags such as `json:"title"` tell packages how to read a field.
- Slices and maps replace PHP arrays, and generics give typed results from `model.Query[models.Link]()`.
- Pass a `context.Context` first; in a handler, the request `r` is that context.

You can now read the code in a Laravel Go app, and in the next chapter, Your First App, you install the tools and create the Links app.
