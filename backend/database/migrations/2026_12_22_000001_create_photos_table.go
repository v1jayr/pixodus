package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPhotosTable(ctx context.Context) error {
	return schema.Create(ctx, "photos", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("sha256")
		table.Timestamps()

		table.Unique("user_id", "sha256")
	})
}
