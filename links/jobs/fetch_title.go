package jobs

import (
	"context"
	"html"
	"regexp"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclient"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/models"
)

// FetchTitle downloads a link's page and saves its <title> as the link's title.
type FetchTitle struct {
	Link models.Link `queue:"model"`
}

func (FetchTitle) JobOptions() queue.Options {
	return queue.Options{
		Tries:   3,
		Backoff: []time.Duration{5 * time.Second},
		Timeout: 30 * time.Second,
	}
}

var titleTag = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)

func (j FetchTitle) Handle(ctx context.Context) error {
	res, err := httpclient.EnsureSuccessful().Get(ctx, j.Link.URL)
	if err != nil {
		return err
	}

	match := titleTag.FindStringSubmatch(res.Text())
	if match == nil {
		return nil
	}

	title := strings.TrimSpace(html.UnescapeString(match[1]))

	return model.Update(ctx, &j.Link, db.Values{"title": title})
}
