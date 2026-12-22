package feature_test

import (
	"fmt"
	"testing"

	"uuid"

	"app/database/factories"
	"app/models"
	"app/tests"

	"go.laravel.com/laraveltest"
)

func customWorkoutPayload(name string) map[string]any {
	return map[string]any{
		"name":               name,
		"description":        "My usual session.",
		"category":           "strength",
		"difficulty":         "intermediate",
		"estimated_duration": 45,
		"exercises":          []any{},
	}
}

func customWorkoutUser(t *testing.T, client *laraveltest.Client, name, email string) (*laraveltest.Client, models.User) {
	t.Helper()

	registered := registerUser(t, client, registration(name, email))

	return client.WithToken(registered.Token), findUser(t, client, registered.User.ID)
}

func TestCustomWorkoutLifecycleCreate(t *testing.T) {
	client := tests.New(t)
	api, _ := customWorkoutUser(t, client, "Jane Doe", "jane@example.com")

	bench := client.Create(factories.Exercise)
	squat := client.Create(factories.Exercise, func(exercise *models.Exercise) {
		exercise.PrimaryMuscle = models.MuscleQuads
	})

	payload := customWorkoutPayload("Push Day")
	payload["exercises"] = []any{
		map[string]any{"exercise_id": bench.ID, "target_sets": 4, "target_reps": 10},
		map[string]any{"exercise_id": squat.ID, "rest_duration": 60},
	}

	created := api.PostJSON("/api/custom-workouts", payload).AssertCreated().JSON[workoutDetailResponse]()
	if !created.Data.IsCustom {
		t.Fatal("a created workout is not marked custom")
	}
	if created.Data.ExerciseCount == nil || *created.Data.ExerciseCount != 2 {
		t.Fatalf("exercise count %v, want 2", created.Data.ExerciseCount)
	}
	if len(created.Data.Exercises) != 2 {
		t.Fatalf("exercises %d, want 2", len(created.Data.Exercises))
	}
	if created.Data.Exercises[0].UUID != bench.ID || created.Data.Exercises[1].UUID != squat.ID {
		t.Fatalf("order %s then %s, want the submitted order", created.Data.Exercises[0].UUID, created.Data.Exercises[1].UUID)
	}
	if created.Data.Exercises[0].Position != 0 || created.Data.Exercises[1].Position != 1 {
		t.Fatalf("positions %d and %d, want 0 and 1", created.Data.Exercises[0].Position, created.Data.Exercises[1].Position)
	}
	wantMuscles := []models.Muscle{models.MuscleChest, models.MuscleQuads}
	if len(created.Data.MusclesWorked) != len(wantMuscles) {
		t.Fatalf("muscles worked %v, want %v", created.Data.MusclesWorked, wantMuscles)
	}
	for i, muscle := range wantMuscles {
		if created.Data.MusclesWorked[i] != muscle {
			t.Fatalf("muscles_worked[%d] %q, want %q", i, created.Data.MusclesWorked[i], muscle)
		}
	}
	if created.Data.Exercises[0].TargetSets == nil || *created.Data.Exercises[0].TargetSets != 4 {
		t.Fatalf("first target sets %v, want the submitted 4", created.Data.Exercises[0].TargetSets)
	}
	if created.Data.Exercises[0].TargetReps == nil || *created.Data.Exercises[0].TargetReps != 10 {
		t.Fatalf("first target reps %v, want the submitted 10", created.Data.Exercises[0].TargetReps)
	}
	if created.Data.Exercises[1].RestDuration == nil || *created.Data.Exercises[1].RestDuration != 60 {
		t.Fatalf("second rest duration %v, want the submitted 60", created.Data.Exercises[1].RestDuration)
	}
}

func TestCustomWorkoutStoreTakesOwnershipFromTheToken(t *testing.T) {
	client := tests.New(t)
	api, user := customWorkoutUser(t, client, "Jane Doe", "jane@example.com")

	other := client.Create(factories.User)
	payload := customWorkoutPayload("Push Day")
	payload["user_id"] = other.ID
	payload["uuid"] = "0199b1e2-4a10-7c33-9a5e-2f8a4e0c9c11"

	created := api.PostJSON("/api/custom-workouts", payload).
		AssertCreated().
		AssertJSONMissingPath("data.user_id").
		AssertJSONMissingPath("data.id").
		JSON[workoutDetailResponse]()

	stored := findWorkout(t, client, created.Data.UUID)
	if stored.UserID == nil || *stored.UserID != user.ID {
		t.Fatalf("owner %v, want the token's user %d", stored.UserID, user.ID)
	}
	if stored.ID.String() == payload["uuid"] {
		t.Fatal("a client-supplied uuid was stored")
	}
	if created.Data.UUID != stored.ID {
		t.Fatalf("response uuid %s, want %s", created.Data.UUID, stored.ID)
	}
}

func TestDifferentUsersMayReuseAWorkoutName(t *testing.T) {
	client := tests.New(t)
	jane, _ := customWorkoutUser(t, client, "Jane Doe", "jane@example.com")
	john, _ := customWorkoutUser(t, client, "John Doe", "john@example.com")

	jane.PostJSON("/api/custom-workouts", customWorkoutPayload("Push Day")).AssertCreated()
	john.PostJSON("/api/custom-workouts", customWorkoutPayload("Push Day")).AssertCreated()

	client.AssertDatabaseCount("workouts", 2)
}

func TestOneUserCannotReuseTheirOwnWorkoutName(t *testing.T) {
	client := tests.New(t)
	api, _ := customWorkoutUser(t, client, "Jane Doe", "jane@example.com")

	api.PostJSON("/api/custom-workouts", customWorkoutPayload("Push Day")).AssertCreated()
	api.PostJSON("/api/custom-workouts", customWorkoutPayload("Push Day")).
		AssertUnprocessable().
		AssertInvalid("name")

	client.AssertDatabaseCount("workouts", 1)
}

func TestCustomWorkoutCreationRejectsInvalidExercises(t *testing.T) {
	client := tests.New(t)
	api, _ := customWorkoutUser(t, client, "Jane Doe", "jane@example.com")

	system := client.Create(factories.Exercise)
	other := client.Create(factories.User)
	theirs := client.Create(factories.Exercise.State(factories.Custom(&other)))

	cases := []struct {
		name   string
		field  string
		change func(map[string]any)
	}{
		{"missing name", "name", func(p map[string]any) { delete(p, "name") }},
		{"invalid difficulty", "difficulty", func(p map[string]any) { p["difficulty"] = "impossible" }},
		{"invalid category", "category", func(p map[string]any) { p["category"] = "yoga" }},
		{"missing exercise id", "exercises.0.exercise_id", func(p map[string]any) {
			p["exercises"] = []any{map[string]any{"target_sets": 3}}
		}},
		{"unknown exercise", "exercises.0.exercise_id", func(p map[string]any) {
			p["exercises"] = []any{map[string]any{"exercise_id": uuid.New()}}
		}},
		{"another user's exercise", "exercises.0.exercise_id", func(p map[string]any) {
			p["exercises"] = []any{map[string]any{"exercise_id": theirs.ID}}
		}},
		{"duplicate exercise", "exercises.1.exercise_id", func(p map[string]any) {
			p["exercises"] = []any{
				map[string]any{"exercise_id": system.ID},
				map[string]any{"exercise_id": system.ID},
			}
		}},
		{"negative target sets", "exercises.0.target_sets", func(p map[string]any) {
			p["exercises"] = []any{map[string]any{"exercise_id": system.ID, "target_sets": -1}}
		}},
	}

	for index, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			payload := customWorkoutPayload(fmt.Sprintf("Workout %02d", index))
			testCase.change(payload)

			api.PostJSON("/api/custom-workouts", payload).
				AssertUnprocessable().
				AssertInvalid(testCase.field)
		})
	}

	client.AssertDatabaseCount("workouts", 0)
}
