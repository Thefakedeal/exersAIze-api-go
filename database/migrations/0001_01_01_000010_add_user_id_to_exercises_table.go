package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addUserIDToExercisesTable makes exercises owned: NULL user_id stays system
// content, a value marks a user's custom exercise. Dropping the global unique
// name index is what lets different owners reuse a name.
func addUserIDToExercisesTable(ctx context.Context) error {
	return schema.Alter(ctx, "exercises", func(table *schema.Blueprint) {
		table.DropUnique("exercises_name_unique")
		table.ForeignID("user_id").Nullable().Constrained().CascadeOnDelete()
		table.Unique("user_id", "name")
	})
}
