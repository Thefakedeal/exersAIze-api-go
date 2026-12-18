package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createEquipmentExerciseTable(ctx context.Context) error {
	return schema.Create(ctx, "equipment_exercise", func(table *schema.Blueprint) {
		table.ForeignUUID("exercise_id").References("exercises", "id").CascadeOnDelete()
		table.ForeignID("equipment_id").References("equipment", "id").CascadeOnDelete()
		table.Unique("exercise_id", "equipment_id")
	})
}
