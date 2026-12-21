package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createWorkoutsTable(ctx context.Context) error {
	return schema.Create(ctx, "workouts", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignID("user_id").Nullable().Constrained().CascadeOnDelete()
		table.String("name")
		table.Text("description").Nullable()
		table.String("category").Nullable()
		table.String("difficulty")
		table.Integer("estimated_duration").Nullable()
		table.Text("notes").Nullable()
		table.Unique("user_id", "name")
		table.Timestamps()
	})
}
