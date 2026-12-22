package feature_test

import (
	"fmt"
	"strings"
	"testing"

	"uuid"

	"app/database/factories"
	"app/models"
	"app/tests"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"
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

func TestCustomWorkoutIndexReturnsOnlyTheRequestersRows(t *testing.T) {
	client := tests.New(t)
	api, user := customWorkoutUser(t, client, "Jane Doe", "jane@example.com")

	other := client.Create(factories.User)
	client.Create(factories.Workout.State(factories.CustomWorkout(&user)), func(workout *models.Workout) {
		workout.Name = "My Squat Day"
	})
	client.Create(factories.Workout.State(factories.CustomWorkout(&user)), func(workout *models.Workout) {
		workout.Name = "My Bench Day"
	})
	client.Create(factories.Workout.State(factories.CustomWorkout(&other)), func(workout *models.Workout) {
		workout.Name = "Someone Else's Day"
	})
	client.Create(factories.Workout, func(workout *models.Workout) {
		workout.Name = "System Full Body"
	})

	listed := api.GetJSON("/api/custom-workouts").
		AssertOK().
		AssertJSONMatches(func(j *webtest.JSON) {
			j.Has("data").Missing("links").Missing("current_page").Missing("total").Etc()
		}).
		JSON[workoutIndexResponse]()

	if len(listed.Data) != 2 {
		t.Fatalf("listed %d rows, want only the two owned rows", len(listed.Data))
	}

	want := []string{"My Bench Day", "My Squat Day"}
	for i, name := range want {
		if listed.Data[i].Name != name {
			t.Fatalf("row %d is %q, want %q ordered by name", i, listed.Data[i].Name, name)
		}
		if !listed.Data[i].IsCustom {
			t.Fatalf("row %q is not marked custom", listed.Data[i].Name)
		}
		if listed.Data[i].ExerciseCount == nil {
			t.Fatalf("row %q is missing exercise_count", listed.Data[i].Name)
		}
		if len(listed.Data[i].Exercises) != 0 {
			t.Fatalf("row %q carries %d exercises, want the list to omit them", listed.Data[i].Name, len(listed.Data[i].Exercises))
		}
	}
}

func TestCustomWorkoutIndexIgnoresPaginationParameters(t *testing.T) {
	client := tests.New(t)
	api, user := customWorkoutUser(t, client, "Jane Doe", "jane@example.com")

	client.Create(factories.Workout.State(factories.CustomWorkout(&user)), func(workout *models.Workout) {
		workout.Name = "My Bench Day"
	})
	client.Create(factories.Workout.State(factories.CustomWorkout(&user)), func(workout *models.Workout) {
		workout.Name = "My Squat Day"
	})

	body := api.GetJSON("/api/custom-workouts?page=2&per_page=1").
		AssertOK().
		JSON[workoutIndexResponse]()
	if len(body.Data) != 2 {
		t.Fatalf("workouts %d, want every row despite the pagination parameters", len(body.Data))
	}
}

func TestCustomWorkoutShowReturnsOrderedExercises(t *testing.T) {
	client := tests.New(t)
	api, _ := customWorkoutUser(t, client, "Jane Doe", "jane@example.com")

	barbell := newEquipment(t, client, "Olympic Barbell")
	bench := client.Create(factories.Exercise)
	squat := client.Create(factories.Exercise, func(exercise *models.Exercise) {
		exercise.PrimaryMuscle = models.MuscleQuads
	})
	if _, err := model.Sync(client.Context(), &squat, "equipment", []int64{barbell.ID}); err != nil {
		t.Fatal(err)
	}

	payload := customWorkoutPayload("Push Day")
	payload["exercises"] = []any{
		map[string]any{"exercise_id": squat.ID, "target_sets": 5},
		map[string]any{"exercise_id": bench.ID},
	}
	created := api.PostJSON("/api/custom-workouts", payload).AssertCreated().JSON[workoutDetailResponse]()

	shown := api.GetJSON("/api/custom-workouts/" + created.Data.UUID.String()).
		AssertOK().
		JSON[workoutDetailResponse]()

	if shown.Data.ExerciseCount == nil || *shown.Data.ExerciseCount != 2 {
		t.Fatalf("exercise count %v, want 2", shown.Data.ExerciseCount)
	}
	if len(shown.Data.Exercises) != 2 {
		t.Fatalf("exercises %d, want 2", len(shown.Data.Exercises))
	}
	if shown.Data.Exercises[0].UUID != squat.ID || shown.Data.Exercises[1].UUID != bench.ID {
		t.Fatalf("order %s then %s, want the submitted squat first", shown.Data.Exercises[0].UUID, shown.Data.Exercises[1].UUID)
	}
	if shown.Data.Exercises[0].Position != 0 || shown.Data.Exercises[1].Position != 1 {
		t.Fatalf("positions %d and %d, want 0 and 1", shown.Data.Exercises[0].Position, shown.Data.Exercises[1].Position)
	}
	if len(shown.Data.RequiredEquipment) != 1 || shown.Data.RequiredEquipment[0].ID != barbell.ID {
		t.Fatalf("required equipment %v, want the barbell linked to the squat", shown.Data.RequiredEquipment)
	}
}

func TestCustomWorkoutMemberRoutesHideRecordsTheRequesterDoesNotOwn(t *testing.T) {
	client := tests.New(t)
	api, _ := customWorkoutUser(t, client, "Jane Doe", "jane@example.com")

	other := client.Create(factories.User)
	system := client.Create(factories.Workout, func(workout *models.Workout) {
		workout.Name = "System Full Body"
	})
	theirs := client.Create(factories.Workout.State(factories.CustomWorkout(&other)), func(workout *models.Workout) {
		workout.Name = "Their Day"
	})

	api.GetJSON("/api/custom-workouts/" + system.ID.String()).AssertNotFound()
	api.GetJSON("/api/custom-workouts/" + theirs.ID.String()).AssertNotFound()
	api.GetJSON("/api/custom-workouts/0199b1e2-4a10-7c33-9a5e-2f8a4e0c9c11").AssertNotFound()
	api.GetJSON("/api/custom-workouts/not-a-uuid").AssertNotFound()
}

func TestCustomWorkoutEndpointsRejectBadTokens(t *testing.T) {
	client := tests.New(t)
	registered := registerUser(t, client, registration("Jane Doe", "jane@example.com"))
	created := client.WithToken(registered.Token).
		PostJSON("/api/custom-workouts", customWorkoutPayload("Push Day")).
		AssertCreated().JSON[workoutDetailResponse]()

	detail := "/api/custom-workouts/" + created.Data.UUID.String()
	unauthenticated := map[string]any{"message": "Unauthenticated."}
	id, secret, _ := strings.Cut(registered.Token, "|")

	tokens := map[string]string{
		"missing":      "",
		"malformed":    "not-a-token",
		"unknown id":   "999999|" + secret,
		"empty id":     "|" + secret,
		"wrong secret": id + "|" + strings.Repeat("0", len(secret)),
	}

	for name, token := range tokens {
		t.Run(name, func(t *testing.T) {
			client.WithToken(token).GetJSON("/api/custom-workouts").
				AssertUnauthorized().
				AssertJSON(unauthenticated)
			client.WithToken(token).GetJSON(detail).
				AssertUnauthorized().
				AssertJSON(unauthenticated)
		})
	}

	t.Run("absent", func(t *testing.T) {
		client.GetJSON("/api/custom-workouts").AssertUnauthorized().AssertJSON(unauthenticated)
		client.GetJSON(detail).AssertUnauthorized().AssertJSON(unauthenticated)
	})

	client.AssertDatabaseCount("workouts", 1)
}

func TestCustomWorkoutUpdateReplacesFieldsAndExercises(t *testing.T) {
	client := tests.New(t)
	api, _ := customWorkoutUser(t, client, "Jane Doe", "jane@example.com")

	bench := client.Create(factories.Exercise)
	squat := client.Create(factories.Exercise, func(exercise *models.Exercise) {
		exercise.PrimaryMuscle = models.MuscleQuads
	})
	deadlift := client.Create(factories.Exercise, func(exercise *models.Exercise) {
		exercise.PrimaryMuscle = models.MuscleHamstrings
	})

	payload := customWorkoutPayload("Push Day")
	payload["exercises"] = []any{
		map[string]any{"exercise_id": bench.ID, "target_sets": 4},
		map[string]any{"exercise_id": squat.ID},
	}
	created := api.PostJSON("/api/custom-workouts", payload).AssertCreated().JSON[workoutDetailResponse]()

	update := customWorkoutPayload("Pull Day")
	update["difficulty"] = "advanced"
	update["exercises"] = []any{
		map[string]any{"exercise_id": deadlift.ID},
	}
	updated := api.PutJSON("/api/custom-workouts/"+created.Data.UUID.String(), update).
		AssertOK().
		JSON[workoutDetailResponse]()

	if updated.Data.Name != "Pull Day" {
		t.Fatalf("name %q, want Pull Day", updated.Data.Name)
	}
	if updated.Data.Difficulty != models.WorkoutDifficultyAdvanced {
		t.Fatalf("difficulty %q, want advanced", updated.Data.Difficulty)
	}
	if updated.Data.ExerciseCount == nil || *updated.Data.ExerciseCount != 1 {
		t.Fatalf("exercise count %v, want 1", updated.Data.ExerciseCount)
	}
	if len(updated.Data.Exercises) != 1 || updated.Data.Exercises[0].UUID != deadlift.ID {
		t.Fatalf("exercises %v, want only the deadlift", updated.Data.Exercises)
	}

	client.AssertDatabaseCount("workout_exercise", 1)
}

func TestCustomWorkoutUpdateKeepsItsOwnName(t *testing.T) {
	client := tests.New(t)
	api, _ := customWorkoutUser(t, client, "Jane Doe", "jane@example.com")

	created := api.PostJSON("/api/custom-workouts", customWorkoutPayload("Push Day")).
		AssertCreated().JSON[workoutDetailResponse]()

	api.PutJSON("/api/custom-workouts/"+created.Data.UUID.String(), customWorkoutPayload("Push Day")).
		AssertOK()

	client.AssertDatabaseCount("workouts", 1)
}

func TestCustomWorkoutUpdateRejectsNonOwnedRecords(t *testing.T) {
	client := tests.New(t)
	api, _ := customWorkoutUser(t, client, "Jane Doe", "jane@example.com")

	other := client.Create(factories.User)
	system := client.Create(factories.Workout, func(workout *models.Workout) {
		workout.Name = "System Full Body"
	})
	theirs := client.Create(factories.Workout.State(factories.CustomWorkout(&other)), func(workout *models.Workout) {
		workout.Name = "Their Day"
	})

	update := customWorkoutPayload("Renamed")

	api.PutJSON("/api/custom-workouts/"+system.ID.String(), update).AssertNotFound()
	api.PutJSON("/api/custom-workouts/"+theirs.ID.String(), update).AssertNotFound()

	// The lookup runs before validation, so a broken body cannot probe further.
	api.PutJSON("/api/custom-workouts/"+theirs.ID.String(), map[string]any{}).AssertNotFound()
	api.PutJSON("/api/custom-workouts/0199b1e2-4a10-7c33-9a5e-2f8a4e0c9c11", update).AssertNotFound()

	if found := findWorkout(t, client, system.ID); found.Name != "System Full Body" {
		t.Fatalf("system workout changed to %q", found.Name)
	}
	if found := findWorkout(t, client, theirs.ID); found.Name != "Their Day" {
		t.Fatalf("other user's workout changed to %q", found.Name)
	}
}

func TestCustomWorkoutUpdateClearsTargets(t *testing.T) {
	client := tests.New(t)
	api, _ := customWorkoutUser(t, client, "Jane Doe", "jane@example.com")

	bench := client.Create(factories.Exercise)
	payload := customWorkoutPayload("Push Day")
	payload["exercises"] = []any{
		map[string]any{"exercise_id": bench.ID, "target_sets": 4},
	}
	created := api.PostJSON("/api/custom-workouts", payload).AssertCreated().JSON[workoutDetailResponse]()

	update := customWorkoutPayload("Push Day")
	update["exercises"] = []any{
		map[string]any{"exercise_id": bench.ID},
	}
	updated := api.PutJSON("/api/custom-workouts/"+created.Data.UUID.String(), update).
		AssertOK().
		JSON[workoutDetailResponse]()

	if len(updated.Data.Exercises) != 1 {
		t.Fatalf("exercises %d, want 1", len(updated.Data.Exercises))
	}
	if updated.Data.Exercises[0].TargetSets != nil {
		t.Fatalf("target sets %v, want null in the response", *updated.Data.Exercises[0].TargetSets)
	}

	workout := findWorkout(t, client, created.Data.UUID)
	links, err := model.Related[models.WorkoutExercise](&workout, "exercises").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(links) != 1 {
		t.Fatalf("join rows %d, want 1", len(links))
	}
	if links[0].Join.TargetSets != nil {
		t.Fatalf("stored target sets %d, want NULL", *links[0].Join.TargetSets)
	}
}

func TestCustomWorkoutDeletionCascadesJoinRows(t *testing.T) {
	client := tests.New(t)
	api, _ := customWorkoutUser(t, client, "Jane Doe", "jane@example.com")

	bench := client.Create(factories.Exercise)
	squat := client.Create(factories.Exercise, func(exercise *models.Exercise) {
		exercise.PrimaryMuscle = models.MuscleQuads
	})

	payload := customWorkoutPayload("Push Day")
	payload["exercises"] = []any{
		map[string]any{"exercise_id": bench.ID},
		map[string]any{"exercise_id": squat.ID},
	}
	created := api.PostJSON("/api/custom-workouts", payload).AssertCreated().JSON[workoutDetailResponse]()

	client.AssertDatabaseCount("workout_exercise", 2)

	api.Delete("/api/custom-workouts/" + created.Data.UUID.String()).AssertNoContent()

	client.AssertDatabaseCount("workouts", 0)
	client.AssertDatabaseCount("workout_exercise", 0)
	client.AssertDatabaseCount("exercises", 2)
}

func TestCustomWorkoutDeletionRejectsNonOwnedRecords(t *testing.T) {
	client := tests.New(t)
	api, _ := customWorkoutUser(t, client, "Jane Doe", "jane@example.com")

	other := client.Create(factories.User)
	system := client.Create(factories.Workout, func(workout *models.Workout) {
		workout.Name = "System Full Body"
	})
	theirs := client.Create(factories.Workout.State(factories.CustomWorkout(&other)), func(workout *models.Workout) {
		workout.Name = "Their Day"
	})

	api.Delete("/api/custom-workouts/" + system.ID.String()).AssertNotFound()
	api.Delete("/api/custom-workouts/" + theirs.ID.String()).AssertNotFound()
	api.Delete("/api/custom-workouts/0199b1e2-4a10-7c33-9a5e-2f8a4e0c9c11").AssertNotFound()

	if found := findWorkout(t, client, system.ID); found.Name != "System Full Body" {
		t.Fatalf("system workout changed to %q", found.Name)
	}
	if found := findWorkout(t, client, theirs.ID); found.Name != "Their Day" {
		t.Fatalf("other user's workout changed to %q", found.Name)
	}
}

func TestCustomWorkoutDeletionRequiresAuthentication(t *testing.T) {
	client := tests.New(t)
	registered := registerUser(t, client, registration("Jane Doe", "jane@example.com"))
	created := client.WithToken(registered.Token).
		PostJSON("/api/custom-workouts", customWorkoutPayload("Push Day")).
		AssertCreated().JSON[workoutDetailResponse]()

	detail := "/api/custom-workouts/" + created.Data.UUID.String()
	client.Delete(detail).AssertUnauthorized()

	client.AssertDatabaseCount("workouts", 1)
}
