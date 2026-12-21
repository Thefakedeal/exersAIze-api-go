package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createWorkoutExerciseTable(ctx context.Context) error {
	return schema.Create(ctx, "workout_exercise", func(table *schema.Blueprint) {
		table.ForeignUUID("workout_id").References("workouts", "id").CascadeOnDelete()
		table.ForeignUUID("exercise_id").References("exercises", "id").CascadeOnDelete()
		table.Integer("position").Default(0)
		table.Integer("target_sets").Nullable()
		table.Integer("target_reps").Nullable()
		table.Integer("rest_duration").Nullable()
		table.Text("notes").Nullable()
		table.Unique("workout_id", "exercise_id")
	})
}
