package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMachinesTable(ctx context.Context) error {
	return schema.Create(ctx, "machines", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Unique()
		table.Text("description").Nullable()
		table.Timestamps()
	})
}
