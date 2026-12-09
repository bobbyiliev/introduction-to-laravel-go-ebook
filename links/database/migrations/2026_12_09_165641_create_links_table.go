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
