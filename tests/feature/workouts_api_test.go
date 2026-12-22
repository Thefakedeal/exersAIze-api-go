package feature_test

import (
	"testing"

	"uuid"

	"app/database/factories"
	"app/models"
	"app/tests"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"
)

type workoutIndexResponse struct {
	Data []models.WorkoutResource `json:"data"`
}

type workoutDetailResponse struct {
	Data models.WorkoutResource `json:"data"`
}

func TestWorkoutAPIListsSystemWorkoutsPublicly(t *testing.T) {
	client := tests.New(t)
	client.Seed("workouts")

	client.GetJSON("/api/workouts").AssertOK().AssertJSONMatches(func(j *webtest.JSON) {
		j.Count("data", 3).
			Missing("links").
			Missing("current_page").
			Each("data", func(item *webtest.JSON) {
				item.Equals("is_custom", false).
					Has("exercise_count").
					Has("muscles_worked").
					Missing("exercises").
					Missing("required_equipment").
					Etc()
			}).
			First("data", func(item *webtest.JSON) {
				item.Equals("name", "Full Body").
					Equals("muscles_worked", []string{
						"abs", "chest", "lower_back", "obliques", "quads", "shoulders", "triceps",
					}).
					Etc()
			}).
			Scope("data.1", func(item *webtest.JSON) {
				item.Equals("name", "Leg Day").Etc()
			}).
			Scope("data.2", func(item *webtest.JSON) {
				item.Equals("name", "Push Day").Etc()
			}).
			Etc()
	})
}

// The index returns every system workout at once, so pagination parameters
// must not shrink the list.
func TestWorkoutAPIIndexIgnoresPaginationParameters(t *testing.T) {
	client := tests.New(t)
	client.Seed("workouts")

	body := client.GetJSON("/api/workouts?page=2&per_page=1").
		AssertOK().
		JSON[workoutIndexResponse]()
	if len(body.Data) != 3 {
		t.Fatalf("workouts %d, want every row despite the pagination parameters", len(body.Data))
	}

	want := []string{"Full Body", "Leg Day", "Push Day"}
	for i, name := range want {
		if body.Data[i].Name != name {
			t.Fatalf("workout %d is %q, want %q ordered by name", i, body.Data[i].Name, name)
		}
	}
}

func TestWorkoutAPIShowsOneSystemWorkout(t *testing.T) {
	client := tests.New(t)
	client.Seed("workouts")

	fullBody, err := model.Query[models.Workout]().Where("name", "=", "Full Body").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	body := client.GetJSON("/api/workouts/" + fullBody.ID.String()).
		AssertOK().
		JSON[workoutDetailResponse]()

	if body.Data.ExerciseCount == nil || *body.Data.ExerciseCount != 3 {
		t.Fatalf("exercise count %v, want 3", body.Data.ExerciseCount)
	}

	want := []string{"Bench Press", "Bodyweight Squat", "Plank"}
	if len(body.Data.Exercises) != len(want) {
		t.Fatalf("exercises %d, want %d", len(body.Data.Exercises), len(want))
	}
	for i, name := range want {
		if body.Data.Exercises[i].Name != name {
			t.Fatalf("exercise %d is %q, want %q in catalog order", i, body.Data.Exercises[i].Name, name)
		}
		if body.Data.Exercises[i].Position != i {
			t.Fatalf("exercise %d has position %d, want %d", i, body.Data.Exercises[i].Position, i)
		}
	}

	if len(body.Data.RequiredEquipment) == 0 {
		t.Fatal("required equipment is missing")
	}

	wantMuscles := []models.Muscle{"abs", "chest", "lower_back", "obliques", "quads", "shoulders", "triceps"}
	if len(body.Data.MusclesWorked) != len(wantMuscles) {
		t.Fatalf("muscles worked %v, want %v", body.Data.MusclesWorked, wantMuscles)
	}
	for i, muscle := range wantMuscles {
		if body.Data.MusclesWorked[i] != muscle {
			t.Fatalf("muscles_worked[%d] %q, want %q", i, body.Data.MusclesWorked[i], muscle)
		}
	}
}

func TestWorkoutAPIReturnsNotFoundForACustomWorkout(t *testing.T) {
	client := tests.New(t)
	client.Seed("workouts")

	registered := registerUser(t, client, registration("Jane Doe", "jane@example.com"))
	user := findUser(t, client, registered.User.ID)
	custom := client.Create(factories.Workout.State(factories.CustomWorkout(&user)))

	client.GetJSON("/api/workouts/" + custom.ID.String()).AssertNotFound()
}

func TestWorkoutAPIReturnsNotFoundForUnknownUUID(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/workouts/0199b1e2-4a10-7c33-9a5e-2f8a4e0c9c11").AssertNotFound()
	client.GetJSON("/api/workouts/not-a-uuid").AssertNotFound()
}

func TestWorkoutAPIHasNoWriteRoutes(t *testing.T) {
	client := tests.New(t)
	client.Seed("workouts")

	detail := "/api/workouts/" + seededWorkoutID(t, client).String()
	payload := map[string]any{"name": "Full Body"}

	cases := []struct {
		name     string
		response *webtest.Response
	}{
		{"POST /api/workouts", client.PostJSON("/api/workouts", payload)},
		{"PUT /api/workouts", client.PutJSON("/api/workouts", payload)},
		{"DELETE /api/workouts", client.Delete("/api/workouts")},
		{"POST /api/workouts/{workout}", client.PostJSON(detail, payload)},
		{"PUT /api/workouts/{workout}", client.PutJSON(detail, payload)},
		{"DELETE /api/workouts/{workout}", client.Delete(detail)},
	}

	for _, testCase := range cases {
		if testCase.response.Status != 404 && testCase.response.Status != 405 {
			t.Errorf("%s: status %d, want 404 or 405", testCase.name, testCase.response.Status)
		}
	}

	client.AssertDatabaseCount("workouts", 3)
}

func seededWorkoutID(t *testing.T, client *laraveltest.Client) uuid.UUID {
	t.Helper()

	workout, err := model.Query[models.Workout]().Where("name", "=", "Full Body").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return workout.ID
}
