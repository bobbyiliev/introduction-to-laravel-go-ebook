package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/links"
	"app/handlers/registrations"
	"app/handlers/sessions"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Redirect("/", "/links")

	route.Get("/links", links.Index).Name("links.index")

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

	route.Get("/links/{link}", links.Show).Name("links.show")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
