package feature_test

import (
	"testing"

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
