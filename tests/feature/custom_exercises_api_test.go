package feature_test

import (
	"fmt"
	"strings"
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"

	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"
)

type customExerciseResponse struct {
	Data models.ExerciseResource `json:"data"`
}

type customExerciseIndexResponse struct {
	Data        []models.ExerciseResource `json:"data"`
	CurrentPage int                       `json:"current_page"`
	Total       int                       `json:"total"`
}

func customExercisePayload(name string) map[string]any {
	return map[string]any{
		"name":              name,
		"description":       "My preferred variation.",
		"exercise_type":     "weighted",
		"category":          "strength",
		"difficulty":        "hard",
		"track_options":     []string{"reps"},
		"primary_muscle":    "chest",
		"secondary_muscles": []string{"triceps"},
	}
}

func customExerciseUser(t *testing.T, client *laraveltest.Client, name, email string) (*laraveltest.Client, models.User) {
	t.Helper()

	registered := registerUser(t, client, registration(name, email))

	return client.WithToken(registered.Token), findUser(t, client, registered.User.ID)
}

func TestCustomExerciseLifecycleOverTheBearerAPI(t *testing.T) {
	client := tests.New(t)
	api, user := customExerciseUser(t, client, "Jane Doe", "jane@example.com")

	barbell := newEquipment(t, client, "Olympic Barbell")
	payload := customExercisePayload("My Bench Press")
	payload["equipment"] = []int64{barbell.ID}

	created := api.PostJSON("/api/custom-exercises", payload).AssertCreated().JSON[customExerciseResponse]()
	if created.Data.Name != "My Bench Press" {
		t.Fatalf("name %q, want My Bench Press", created.Data.Name)
	}
	if !created.Data.IsCustom {
		t.Fatal("a created exercise is not marked custom")
	}
	if created.Data.Difficulty != models.DifficultyHard {
		t.Fatalf("difficulty %q, want hard", created.Data.Difficulty)
	}
	if len(created.Data.Equipment) != 1 || created.Data.Equipment[0].Name != "Olympic Barbell" {
		t.Fatalf("equipment %v, want the submitted barbell", created.Data.Equipment)
	}

	listed := api.GetJSON("/api/custom-exercises").AssertOK().JSON[customExerciseIndexResponse]()
	if listed.Total != 1 || len(listed.Data) != 1 {
		t.Fatalf("listed %d rows of %d total, want one", len(listed.Data), listed.Total)
	}
	if listed.Data[0].UUID != created.Data.UUID {
		t.Fatalf("listed uuid %s, want %s", listed.Data[0].UUID, created.Data.UUID)
	}

	shown := api.GetJSON("/api/custom-exercises/" + created.Data.UUID.String()).AssertOK().JSON[customExerciseResponse]()
	if shown.Data.Name != "My Bench Press" || !shown.Data.IsCustom {
		t.Fatalf("shown %+v, want the custom exercise", shown.Data)
	}

	update := customExercisePayload("My Bench Press Renamed")
	update["difficulty"] = "easy"
	updated := api.PutJSON("/api/custom-exercises/"+created.Data.UUID.String(), update).
		AssertOK().JSON[customExerciseResponse]()
	if updated.Data.Name != "My Bench Press Renamed" || updated.Data.Difficulty != models.DifficultyEasy {
		t.Fatalf("updated %+v, want the renamed easy exercise", updated.Data)
	}
	if !updated.Data.IsCustom {
		t.Fatal("an updated exercise lost its custom flag")
	}

	stored := findExerciseByID(t, client, created.Data.UUID)
	if stored.UserID == nil || *stored.UserID != user.ID {
		t.Fatalf("owner %v, want user %d", stored.UserID, user.ID)
	}

	api.Delete("/api/custom-exercises/" + created.Data.UUID.String()).AssertNoContent()
	api.GetJSON("/api/custom-exercises/" + created.Data.UUID.String()).AssertNotFound()
}

func TestCustomExerciseStoreTakesOwnershipFromTheToken(t *testing.T) {
	client := tests.New(t)
	api, user := customExerciseUser(t, client, "Jane Doe", "jane@example.com")

	other := client.Create(factories.User)
	payload := customExercisePayload("My Bench Press")
	payload["user_id"] = other.ID
	payload["uuid"] = "0199b1e2-4a10-7c33-9a5e-2f8a4e0c9c11"

	created := api.PostJSON("/api/custom-exercises", payload).
		AssertCreated().
		AssertJSONMissingPath("data.user_id").
		AssertJSONMissingPath("data.id").
		JSON[customExerciseResponse]()

	stored := findExerciseByID(t, client, created.Data.UUID)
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

func TestDifferentUsersMayReuseACustomExerciseName(t *testing.T) {
	client := tests.New(t)
	jane, _ := customExerciseUser(t, client, "Jane Doe", "jane@example.com")
	john, _ := customExerciseUser(t, client, "John Doe", "john@example.com")

	jane.PostJSON("/api/custom-exercises", customExercisePayload("Shared Name")).AssertCreated()
	john.PostJSON("/api/custom-exercises", customExercisePayload("Shared Name")).AssertCreated()

	client.AssertDatabaseCount("exercises", 2)
}

func TestOneUserCannotReuseTheirOwnCustomExerciseName(t *testing.T) {
	client := tests.New(t)
	api, _ := customExerciseUser(t, client, "Jane Doe", "jane@example.com")

	api.PostJSON("/api/custom-exercises", customExercisePayload("My Bench Press")).AssertCreated()
	api.PostJSON("/api/custom-exercises", customExercisePayload("My Bench Press")).
		AssertUnprocessable().
		AssertInvalid("name")

	client.AssertDatabaseCount("exercises", 1)
}

func TestCustomExerciseIndexReturnsOnlyTheRequestersRows(t *testing.T) {
	client := tests.New(t)
	api, user := customExerciseUser(t, client, "Jane Doe", "jane@example.com")

	other := client.Create(factories.User)
	client.Create(factories.Exercise.State(factories.Custom(&other)), func(exercise *models.Exercise) {
		exercise.Name = "Someone Else's Squat"
	})
	client.Create(factories.Exercise.State(factories.Custom(&user)), func(exercise *models.Exercise) {
		exercise.Name = "My Squat"
	})
	client.Create(factories.Exercise.State(factories.Custom(&user)), func(exercise *models.Exercise) {
		exercise.Name = "My Bench Press"
	})
	client.Create(factories.Exercise, func(exercise *models.Exercise) {
		exercise.Name = "System Plank"
	})

	listed := api.GetJSON("/api/custom-exercises").
		AssertOK().
		AssertJSONPath("current_page", 1).
		AssertJSONPath("total", 2).
		JSON[customExerciseIndexResponse]()
	if len(listed.Data) != 2 {
		t.Fatalf("listed %d rows, want only the two owned rows", len(listed.Data))
	}

	want := []string{"My Bench Press", "My Squat"}
	for i, name := range want {
		if listed.Data[i].Name != name {
			t.Fatalf("row %d is %q, want %q ordered by name", i, listed.Data[i].Name, name)
		}
		if !listed.Data[i].IsCustom {
			t.Fatalf("row %q is not marked custom", listed.Data[i].Name)
		}
	}
}

func TestCustomExerciseMemberRoutesHideRecordsTheRequesterDoesNotOwn(t *testing.T) {
	client := tests.New(t)
	api, _ := customExerciseUser(t, client, "Jane Doe", "jane@example.com")

	other := client.Create(factories.User)
	theirs := client.Create(factories.Exercise.State(factories.Custom(&other)), func(exercise *models.Exercise) {
		exercise.Name = "Their Bench Press"
	})
	path := "/api/custom-exercises/" + theirs.ID.String()

	api.GetJSON(path).AssertNotFound()
	api.PutJSON(path, customExercisePayload("Renamed")).AssertNotFound()
	api.Delete(path).AssertNotFound()

	// The lookup runs before validation, so a broken body cannot probe further.
	api.PutJSON(path, map[string]any{}).AssertNotFound()
	api.GetJSON("/api/custom-exercises/not-a-uuid").AssertNotFound()

	unchanged := findExerciseByID(t, client, theirs.ID)
	if unchanged.Name != "Their Bench Press" {
		t.Fatalf("name %q, want the record untouched after a failed delete", unchanged.Name)
	}
}

func TestSystemExercisesAreInvisibleOnEveryCustomEndpoint(t *testing.T) {
	client := tests.New(t)
	api, _ := customExerciseUser(t, client, "Jane Doe", "jane@example.com")

	system := client.Create(factories.Exercise, func(exercise *models.Exercise) {
		exercise.Name = "System Plank"
	})
	path := "/api/custom-exercises/" + system.ID.String()

	api.GetJSON(path).AssertNotFound()
	api.PutJSON(path, customExercisePayload("Renamed")).AssertNotFound()
	api.Delete(path).AssertNotFound()

	if found := findExerciseByID(t, client, system.ID); found.Name != "System Plank" || found.UserID != nil {
		t.Fatalf("system exercise changed to %q owned by %v", found.Name, found.UserID)
	}
}

func TestDeletingACustomExerciseRemovesItsEquipmentRows(t *testing.T) {
	client := tests.New(t)
	api, _ := customExerciseUser(t, client, "Jane Doe", "jane@example.com")

	barbell := newEquipment(t, client, "Olympic Barbell")
	payload := customExercisePayload("My Bench Press")
	payload["equipment"] = []int64{barbell.ID}

	created := api.PostJSON("/api/custom-exercises", payload).AssertCreated().JSON[customExerciseResponse]()
	client.AssertDatabaseCount("equipment_exercise", 1)

	api.Delete("/api/custom-exercises/" + created.Data.UUID.String()).AssertNoContent()

	client.AssertDatabaseCount("exercises", 0)
	client.AssertDatabaseCount("equipment_exercise", 0)
}

func TestCustomExerciseEndpointsRejectBadTokens(t *testing.T) {
	client := tests.New(t)
	registered := registerUser(t, client, registration("Jane Doe", "jane@example.com"))
	created := client.WithToken(registered.Token).
		PostJSON("/api/custom-exercises", customExercisePayload("My Bench Press")).
		AssertCreated().JSON[customExerciseResponse]()

	detail := "/api/custom-exercises/" + created.Data.UUID.String()
	unauthenticated := map[string]any{"message": "Unauthenticated."}
	id, secret, _ := strings.Cut(registered.Token, "|")

	requests := func(token string) []struct {
		route    string
		response *webtest.Response
	} {
		return []struct {
			route    string
			response *webtest.Response
		}{
			{"index", client.WithToken(token).GetJSON("/api/custom-exercises")},
			{"store", client.WithToken(token).PostJSON("/api/custom-exercises", customExercisePayload("Another"))},
			{"show", client.WithToken(token).GetJSON(detail)},
			{"update", client.WithToken(token).PutJSON(detail, customExercisePayload("Renamed"))},
			{"delete", client.WithToken(token).Delete(detail)},
		}
	}

	tokens := map[string]string{
		"missing":      "",
		"malformed":    "not-a-token",
		"unknown id":   "999999|" + secret,
		"empty id":     "|" + secret,
		"wrong secret": id + "|" + strings.Repeat("0", len(secret)),
	}

	for name, token := range tokens {
		t.Run(name, func(t *testing.T) {
			for _, request := range requests(token) {
				request.response.AssertUnauthorized().AssertJSON(unauthenticated)
			}
		})
	}

	t.Run("absent", func(t *testing.T) {
		client.GetJSON("/api/custom-exercises").AssertUnauthorized().AssertJSON(unauthenticated)
		client.PostJSON("/api/custom-exercises", customExercisePayload("Another")).AssertUnauthorized()
		client.GetJSON(detail).AssertUnauthorized()
		client.PutJSON(detail, customExercisePayload("Renamed")).AssertUnauthorized()
		client.Delete(detail).AssertUnauthorized()
	})

	client.AssertDatabaseCount("exercises", 1)
}

func TestCustomExerciseValidationRejectsBadInput(t *testing.T) {
	client := tests.New(t)
	api, _ := customExerciseUser(t, client, "Jane Doe", "jane@example.com")

	barbell := newEquipment(t, client, "Olympic Barbell")
	api.PostJSON("/api/custom-exercises", customExercisePayload("Taken Name")).AssertCreated()

	cases := []struct {
		name   string
		field  string
		change func(map[string]any)
	}{
		{"invalid difficulty", "difficulty", func(p map[string]any) { p["difficulty"] = "impossible" }},
		{"invalid exercise type", "exercise_type", func(p map[string]any) { p["exercise_type"] = "isometric" }},
		{"invalid category", "category", func(p map[string]any) { p["category"] = "mobility" }},
		{"invalid primary muscle", "primary_muscle", func(p map[string]any) { p["primary_muscle"] = "neck" }},
		{"invalid track option", "track_options.0", func(p map[string]any) { p["track_options"] = []string{"calories"} }},
		{"empty track options", "track_options", func(p map[string]any) { delete(p, "track_options") }},
		{"duplicate track options", "track_options.1", func(p map[string]any) {
			p["track_options"] = []string{"reps", "reps"}
		}},
		{"invalid secondary muscle", "secondary_muscles.0", func(p map[string]any) {
			p["secondary_muscles"] = []string{"neck"}
		}},
		{"duplicate secondary muscles", "secondary_muscles.1", func(p map[string]any) {
			p["secondary_muscles"] = []string{"triceps", "triceps"}
		}},
		{"unknown equipment", "equipment.0", func(p map[string]any) { p["equipment"] = []int64{999999} }},
		{"duplicate equipment", "equipment.1", func(p map[string]any) {
			p["equipment"] = []int64{barbell.ID, barbell.ID}
		}},
		{"duplicate name", "name", func(p map[string]any) { p["name"] = "Taken Name" }},
	}

	for index, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			payload := customExercisePayload(fmt.Sprintf("Exercise %02d", index))
			testCase.change(payload)

			api.PostJSON("/api/custom-exercises", payload).
				AssertUnprocessable().
				AssertInvalid(testCase.field)
		})
	}
}
