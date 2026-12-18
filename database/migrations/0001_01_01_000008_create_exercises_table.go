package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createExercisesTable(ctx context.Context) error {
	return schema.Create(ctx, "exercises", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("name").Unique()
		table.Text("description").Nullable()
		table.String("exercise_type").Index()
		table.String("category")
		table.String("difficulty").Index()
		table.JSON("track_options")
		table.String("primary_muscle")
		table.JSON("secondary_muscles").Nullable()
		table.Timestamps()
	})
}
