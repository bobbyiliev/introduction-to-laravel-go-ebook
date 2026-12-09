package links

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/jobs"
	"app/models"
	"app/policies"
	"app/services"
)

// LinkItem is what the Links/Index page receives for each link.
// Props end up in the page, so send only what the page shows.
type LinkItem struct {
	ID     int64   `json:"id"`
	Title  *string `json:"title"`
	URL    string  `json:"url"`
	Votes  int64   `json:"votes"`
	Author string  `json:"author"`
}

func Index(r *web.Request) *web.Response {
	links, err := model.Query[models.Link]().
		With("user").
		OrderByDesc("votes").
		Latest("id").
		Paginate(r, r.Page(services.From(r).LinksPerPage))
	if err != nil {
		return web.Fail(err)
	}

	items := links.Map(func(link models.Link) LinkItem {
		item := LinkItem{ID: link.ID, Title: link.Title, URL: link.URL, Votes: link.Votes}
		if link.User != nil {
			item.Author = link.User.Name
		}

		return item
	})

	return inertia.Render("Links/Index", inertia.Props{"links": items})
}

func Show(r *web.Request) *web.Response {
	link, err := model.FromRoute[models.Link](r, "link")
	if err != nil {
		return web.Fail(err)
	}

	return web.View("links.show", link)
}

func Create(r *web.Request) *web.Response {
	return web.View("links.create", nil)
}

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

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewLink]()
	if err != nil {
		return web.Fail(err)
	}

	user := r.User[models.User]()

	link := models.Link{UserID: &user.ID, Title: form.Title, URL: form.URL}
	if err := model.Create(r, &link); err != nil {
		return web.Fail(err)
	}

	if link.Title == nil {
		if _, err := queue.Dispatch(r, jobs.FetchTitle{Link: link}); err != nil {
			return web.Fail(err)
		}
	}

	return web.RedirectRoute("links.index").With("status", "Link added.")
}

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

	if err := auth.Authorize(r, policies.DeleteLink(&link)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &link); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("links.index").With("status", "Link deleted.")
}

// APIIndex returns one page of links as JSON for the API.
func APIIndex(r *web.Request) *web.Response {
	links, err := model.Query[models.Link]().
		OrderByDesc("votes").
		Latest("id").
		Paginate(r, r.Page(services.From(r).LinksPerPage))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(links)
}
