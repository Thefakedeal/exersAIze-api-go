package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "0001_01_01_000003_create_personal_access_tokens_table", Run: createPersonalAccessTokensTable},
	{Name: "0001_01_01_000004_create_machines_table", Run: createMachinesTable},
	{Name: "0001_01_01_000005_add_category_to_machines_table", Run: addCategoryToMachinesTable},
	{Name: "0001_01_01_000006_rename_machines_table_to_equipment", Run: renameMachinesTableToEquipment},
	{Name: "0001_01_01_000007_rename_machines_permissions", Run: renameMachinesPermissions},
	{Name: "0001_01_01_000008_create_exercises_table", Run: createExercisesTable},
	{Name: "0001_01_01_000009_create_equipment_exercise_table", Run: createEquipmentExerciseTable},
	{Name: "0001_01_01_000010_add_user_id_to_exercises_table", Run: addUserIDToExercisesTable},
	{Name: "0001_01_01_000011_create_workouts_table", Run: createWorkoutsTable},
	{Name: "0001_01_01_000012_create_workout_exercise_table", Run: createWorkoutExerciseTable},
}
