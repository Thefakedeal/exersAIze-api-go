package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"uuid"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestWorkoutModelClassifiesSystemAndCustom(t *testing.T) {
	client := tests.New(t)

	system := client.Create(factories.Workout)
	if !system.IsSystem() || system.IsCustom() {
		t.Fatalf("system workout: IsSystem %v, IsCustom %v, want true, false", system.IsSystem(), system.IsCustom())
	}
	if system.Difficulty != models.WorkoutDifficultyIntermediate {
		t.Fatalf("difficulty %q, want intermediate", system.Difficulty)
	}

	persisted, err := model.Find[models.Workout](client.Context(), system.ID)
	if err != nil {
		t.Fatal(err)
	}
	if persisted.Difficulty != models.WorkoutDifficultyIntermediate {
		t.Fatalf("stored difficulty %q, want intermediate", persisted.Difficulty)
	}

	user := client.Create(factories.User)
	custom := client.Create(factories.Workout.State(factories.CustomWorkout(&user)))
	if custom.IsSystem() || !custom.IsCustom() {
		t.Fatalf("custom workout: IsSystem %v, IsCustom %v, want false, true", custom.IsSystem(), custom.IsCustom())
	}
	if custom.UserID == nil || *custom.UserID != user.ID {
		t.Fatalf("user id %v, want %d", custom.UserID, user.ID)
	}
}

func TestWorkoutCategoryVocabulary(t *testing.T) {
	want := []models.WorkoutCategory{
		models.WorkoutCategoryStrength, models.WorkoutCategoryHypertrophy, models.WorkoutCategoryEndurance,
		models.WorkoutCategoryPower, models.WorkoutCategoryCardio, models.WorkoutCategoryMobility,
		models.WorkoutCategoryFlexibility, models.WorkoutCategoryFunctionalFitness, models.WorkoutCategoryRehabilitation,
		models.WorkoutCategoryConditioning, models.WorkoutCategorySportSpecific, models.WorkoutCategoryMixed,
	}

	got := models.WorkoutCategories()
	if len(got) != len(want) {
		t.Fatalf("categories %v, want %d values", got, len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("categories[%d] %q, want %q", i, got[i], want[i])
		}
	}

	if label := models.WorkoutCategoryFunctionalFitness.Label(); label != "Functional Fitness" {
		t.Fatalf("label %q, want Functional Fitness", label)
	}
	if label := models.WorkoutCategorySportSpecific.Label(); label != "Sport Specific" {
		t.Fatalf("label %q, want Sport Specific", label)
	}
}

func TestWorkoutCategoryPersistsAsANullableEnum(t *testing.T) {
	client := tests.New(t)

	hypertrophy := models.WorkoutCategoryHypertrophy
	tagged := client.Create(factories.Workout, func(workout *models.Workout) {
		workout.Category = &hypertrophy
	})
	untagged := client.Create(factories.Workout)

	foundTagged := findWorkout(t, client, tagged.ID)
	if foundTagged.Category == nil || *foundTagged.Category != models.WorkoutCategoryHypertrophy {
		t.Fatalf("category %v, want hypertrophy", foundTagged.Category)
	}

	foundUntagged := findWorkout(t, client, untagged.ID)
	if foundUntagged.Category != nil {
		t.Fatalf("category %v, want unset", *foundUntagged.Category)
	}
}

func findWorkout(t *testing.T, client *laraveltest.Client, id uuid.UUID) models.Workout {
	t.Helper()

	workout, err := model.Find[models.Workout](client.Context(), id)
	if err != nil {
		t.Fatal(err)
	}

	return workout
}

func TestWorkoutExerciseSyncWritesPositionsAndTargets(t *testing.T) {
	client := tests.New(t)

	workout := client.Create(factories.Workout)
	first := client.Create(factories.Exercise)
	second := client.Create(factories.Exercise)

	sets := int64(4)
	reps := int64(12)

	links := map[uuid.UUID]db.Values{
		first.ID: {
			"position":      0,
			"target_sets":   sets,
			"target_reps":   nil,
			"rest_duration": nil,
			"notes":         nil,
		},
		second.ID: {
			"position":      1,
			"target_sets":   nil,
			"target_reps":   reps,
			"rest_duration": nil,
			"notes":         nil,
		},
	}

	if _, err := model.SyncWith(client.Context(), &workout, "exercises", links); err != nil {
		t.Fatal(err)
	}

	loaded, err := model.Related[models.WorkoutExercise](&workout, "exercises").
		OrderBy("workout_exercise.position").
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if len(loaded) != 2 {
		t.Fatalf("exercises %v, want two", loaded)
	}
	if loaded[0].ID != first.ID || loaded[1].ID != second.ID {
		t.Fatalf("order %v and %v, want the first then the second exercise", loaded[0].ID, loaded[1].ID)
	}
	if loaded[0].Join.Position != 0 || loaded[1].Join.Position != 1 {
		t.Fatalf("positions %d and %d, want 0 and 1", loaded[0].Join.Position, loaded[1].Join.Position)
	}
	if loaded[0].Join.TargetSets == nil || *loaded[0].Join.TargetSets != sets {
		t.Fatalf("first target sets %v, want %d", loaded[0].Join.TargetSets, sets)
	}
	if loaded[0].Join.TargetReps != nil {
		t.Fatalf("first target reps %v, want unset", *loaded[0].Join.TargetReps)
	}
	if loaded[1].Join.TargetReps == nil || *loaded[1].Join.TargetReps != reps {
		t.Fatalf("second target reps %v, want %d", loaded[1].Join.TargetReps, reps)
	}
	if loaded[1].Join.TargetSets != nil {
		t.Fatalf("second target sets %v, want cleared", *loaded[1].Join.TargetSets)
	}
}

func TestWorkoutExerciseRejectsDuplicateExercise(t *testing.T) {
	client := tests.New(t)

	workout := client.Create(factories.Workout)
	exercise := client.Create(factories.Exercise)

	if err := model.Attach(client.Context(), &workout, "exercises", exercise.ID); err != nil {
		t.Fatal(err)
	}

	err := model.Attach(client.Context(), &workout, "exercises", exercise.ID)
	if err == nil {
		t.Fatal("attaching the same exercise twice succeeded, want a unique violation")
	}
	if !db.IsUniqueViolation(err) {
		t.Fatalf("error %v, want a unique violation", err)
	}

	client.AssertDatabaseCount("workout_exercise", 1)
}

func TestDeletingAWorkoutCascadesItsJoinRows(t *testing.T) {
	client := tests.New(t)

	workout := client.Create(factories.Workout)
	exercise := client.Create(factories.Exercise)

	if err := model.Attach(client.Context(), &workout, "exercises", exercise.ID); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseCount("workout_exercise", 1)

	if err := model.Delete(client.Context(), &workout); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseCount("workout_exercise", 0)
}

func TestDeletingAnExerciseCascadesItsJoinRows(t *testing.T) {
	client := tests.New(t)

	workout := client.Create(factories.Workout)
	exercise := client.Create(factories.Exercise)

	if err := model.Attach(client.Context(), &workout, "exercises", exercise.ID); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseCount("workout_exercise", 1)

	if err := model.Delete(client.Context(), &exercise); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseCount("workout_exercise", 0)
}
