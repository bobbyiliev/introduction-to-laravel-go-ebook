package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addUserIdToLinksTable(ctx context.Context) error {
	return schema.Alter(ctx, "links", func(table *schema.Blueprint) {
		table.ForeignID("user_id").Nullable().Constrained().CascadeOnDelete()
	})
}
