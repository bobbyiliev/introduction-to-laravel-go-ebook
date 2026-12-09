package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

// Link makes a link with a random title, URL and vote count, and a user of its own.
var Link = factory.New(func(fake *factory.Faker) models.Link {
	return models.Link{
		Title: new(fake.Sentence()),
		URL:   fake.URL(),
		Votes: int64(fake.Number(0, 50)),
	}
}).For("user", User)
