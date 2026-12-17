package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addCategoryToMachinesTable(ctx context.Context) error {
	return schema.Alter(ctx, "machines", func(table *schema.Blueprint) {
		table.String("category").Default("machines")
	})
}
