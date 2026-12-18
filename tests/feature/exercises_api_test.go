package feature_test

import (
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"

	"go.laravel.com/webtest"
)

type exerciseIndexResponse struct {
	Data []models.ExerciseResource `json:"data"`
}

type exerciseDetailResponse struct {
	Data models.ExerciseResource `json:"data"`
}

func TestExerciseAPIListsEveryExerciseWithoutAuthentication(t *testing.T) {
	client := tests.New(t)

	client.Create(factories.Exercise, func(exercise *models.Exercise) { exercise.Name = "Squat" })
	client.Create(factories.Exercise, func(exercise *models.Exercise) { exercise.Name = "Bench Press" })
	client.Create(factories.Exercise, func(exercise *models.Exercise) { exercise.Name = "Plank" })

	body := client.GetJSON("/api/exercises?page=2&per_page=1").AssertOK().JSON[exerciseIndexResponse]()

	if len(body.Data) != 3 {
		t.Fatalf("exercises %d, want every row despite the pagination parameters", len(body.Data))
	}

	want := []string{"Bench Press", "Plank", "Squat"}
	for i, name := range want {
		if body.Data[i].Name != name {
			t.Fatalf("exercise %d is %q, want %q ordered by name", i, body.Data[i].Name, name)
		}
	}
}

func TestExerciseAPIResourcesExposeUUIDAndEquipment(t *testing.T) {
	client := tests.New(t)

	barbell := newEquipment(t, client, "Olympic Barbell")
	equipped := client.Create(factories.Exercise, func(exercise *models.Exercise) { exercise.Name = "Bench Press" })
	client.Create(factories.Exercise, func(exercise *models.Exercise) { exercise.Name = "Plank" })

	if err := model.Attach(client.Context(), &equipped, "equipment", barbell.ID); err != nil {
		t.Fatal(err)
	}

	client.GetJSON("/api/exercises").AssertOK().AssertJSONMatches(func(j *webtest.JSON) {
		j.Count("data", 2).
			First("data", func(item *webtest.JSON) {
				item.Has("uuid").
					Equals("name", "Bench Press").
					Equals("difficulty", string(models.DifficultyMedium)).
					Count("equipment", 1).
					First("equipment", func(entry *webtest.JSON) {
						entry.Has("id").Equals("name", "Olympic Barbell").Etc()
					}).
					Missing("id").
					Missing("user_id").
					Etc()
			}).
			Scope("data.1", func(item *webtest.JSON) {
				item.Equals("name", "Plank").Count("equipment", 0).Etc()
			})
	})
}

func TestExerciseAPIShowsOneExercise(t *testing.T) {
	client := tests.New(t)

	exercise := client.Create(factories.Exercise, func(exercise *models.Exercise) { exercise.Name = "Plank" })

	body := client.GetJSON("/api/exercises/" + exercise.ID.String()).AssertOK().JSON[exerciseDetailResponse]()
	if body.Data.Name != "Plank" {
		t.Fatalf("exercise %q, want Plank", body.Data.Name)
	}
	if body.Data.UUID != exercise.ID {
		t.Fatalf("uuid %s, want %s", body.Data.UUID, exercise.ID)
	}

	client.GetJSON("/api/exercises/0199b1e2-4a10-7c33-9a5e-2f8a4e0c9c11").AssertNotFound()
	client.GetJSON("/api/exercises/not-a-uuid").AssertNotFound()
}

func TestExerciseAPIShowsSystemExercisesOnly(t *testing.T) {
	client := tests.New(t)

	user := client.Create(factories.User)
	system := client.Create(factories.Exercise, func(exercise *models.Exercise) { exercise.Name = "Plank" })
	client.Create(factories.Exercise.State(factories.Custom(&user)), func(exercise *models.Exercise) {
		exercise.Name = "My Plank"
	})

	body := client.GetJSON("/api/exercises").AssertOK().JSON[exerciseIndexResponse]()
	if len(body.Data) != 1 || body.Data[0].UUID != system.ID {
		t.Fatalf("listed %d exercises, want only the system row", len(body.Data))
	}
	if body.Data[0].IsCustom {
		t.Fatal("the system exercise is marked custom")
	}

	client.GetJSON("/api/exercises/"+system.ID.String()).
		AssertOK().
		AssertJSONPath("data.is_custom", false)
}

func TestExerciseAPIReturnsNotFoundForACustomExercise(t *testing.T) {
	client := tests.New(t)

	user := client.Create(factories.User)
	custom := client.Create(factories.Exercise.State(factories.Custom(&user)))

	client.GetJSON("/api/exercises/" + custom.ID.String()).AssertNotFound()
	client.AssertDatabaseCount("exercises", 1)
}

func TestExerciseAPIHasNoWriteRoutes(t *testing.T) {
	client := tests.New(t)

	exercise := client.Create(factories.Exercise)
	detail := "/api/exercises/" + exercise.ID.String()
	payload := map[string]any{"name": "Bench Press"}

	cases := []struct {
		name     string
		response *webtest.Response
	}{
		{"POST /api/exercises", client.PostJSON("/api/exercises", payload)},
		{"PUT /api/exercises", client.PutJSON("/api/exercises", payload)},
		{"DELETE /api/exercises", client.Delete("/api/exercises")},
		{"POST /api/exercises/{exercise}", client.PostJSON(detail, payload)},
		{"PUT /api/exercises/{exercise}", client.PutJSON(detail, payload)},
		{"DELETE /api/exercises/{exercise}", client.Delete(detail)},
	}

	for _, testCase := range cases {
		if testCase.response.Status != 404 && testCase.response.Status != 405 {
			t.Errorf("%s: status %d, want 404 or 405", testCase.name, testCase.response.Status)
		}
	}

	client.AssertDatabaseCount("exercises", 1)
}
