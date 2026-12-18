package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	permission "github.com/spatie/laravel-permission-go"
	"go.laravel.com/model"

	"app/access"
	"app/database/factories"
	"app/models"
	"app/tests"

	"go.laravel.com/laraveltest"
	"uuid"
)

type exerciseIndexProps struct {
	Data []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"data"`
	Links []struct {
		URL   string `json:"url"`
		Label string `json:"label"`
	} `json:"links"`
	CurrentPage int `json:"current_page"`
	Total       int `json:"total"`
}

func TestGuestsAreRedirectedFromExercisePages(t *testing.T) {
	client := tests.New(t)

	for _, path := range []string{
		"/dashboard/exercises",
		"/dashboard/exercises/create",
		"/dashboard/exercises/not-a-uuid",
		"/dashboard/exercises/not-a-uuid/edit",
	} {
		client.Get(path).AssertRedirect("/login")
	}
}

func TestUsersWithoutExercisePermissionAreForbidden(t *testing.T) {
	client := tests.New(t)
	client.Seed("access")
	user := client.Create(factories.User)
	exercise := client.Create(factories.Exercise)

	client.ActingAs(&user).Get("/dashboard/exercises").AssertForbidden()
	client.ActingAs(&user).Get("/dashboard/exercises/create").AssertForbidden()
	client.ActingAs(&user).From("/dashboard/exercises/create").Post("/dashboard/exercises", exerciseValues("Bench Press")).AssertForbidden()
	client.ActingAs(&user).Get(exercisePath(exercise.ID)).AssertForbidden()
	client.ActingAs(&user).From(exerciseEditPath(exercise.ID)).Put(exercisePath(exercise.ID), exerciseValues("Bench Press")).AssertForbidden()
	client.ActingAs(&user).Delete(exercisePath(exercise.ID)).AssertForbidden()
}

func TestExerciseViewPermissionAllowsReadOnlyPages(t *testing.T) {
	client := tests.New(t)
	client.Seed("access")

	viewer := grantUser(client, access.ExercisesView)
	exercise := client.Create(factories.Exercise)

	index := client.ActingAs(&viewer).Get("/dashboard/exercises").AssertOK().AssertInertia("Exercises/Index")
	index.AssertSee(`"exercises.create":false`).
		AssertSee(`"exercises.update":false`).
		AssertSee(`"exercises.delete":false`)
	client.ActingAs(&viewer).Get(exercisePath(exercise.ID)).AssertOK().AssertInertia("Exercises/Show")

	client.ActingAs(&viewer).Get("/dashboard/exercises/create").AssertForbidden()
	client.ActingAs(&viewer).From("/dashboard/exercises/create").Post("/dashboard/exercises", exerciseValues("Bench Press")).AssertForbidden()
	client.ActingAs(&viewer).From(exerciseEditPath(exercise.ID)).Put(exercisePath(exercise.ID), exerciseValues("Bench Press")).AssertForbidden()
	client.ActingAs(&viewer).Delete(exercisePath(exercise.ID)).AssertForbidden()
}

func TestSuperAdminPassesEveryExerciseRoute(t *testing.T) {
	client := tests.New(t)
	client.Seed("access")

	admin := client.Create(factories.User)
	if err := permission.AssignRole(client.Context(), &admin, permission.Name(access.SuperAdminRole)); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).Get("/dashboard/exercises").AssertOK().AssertInertia("Exercises/Index")
	client.ActingAs(&admin).Get("/dashboard/exercises/create").AssertOK().AssertInertia("Exercises/Create")

	client.ActingAs(&admin).From("/dashboard/exercises/create").Post("/dashboard/exercises", exerciseValues("Bench Press")).AssertRedirect("/dashboard/exercises")

	exercise := findExerciseByName(t, client, "Bench Press")

	client.ActingAs(&admin).Get(exercisePath(exercise.ID)).AssertOK().AssertInertia("Exercises/Show")
	client.ActingAs(&admin).Get(exerciseEditPath(exercise.ID)).AssertOK().AssertInertia("Exercises/Edit")

	renamed := exerciseValues("Incline Bench Press")
	renamed.Set("difficulty", "hard")
	client.ActingAs(&admin).From(exerciseEditPath(exercise.ID)).Put(exercisePath(exercise.ID), renamed).AssertRedirect("/dashboard/exercises")

	if found := findExerciseByName(t, client, "Incline Bench Press"); found.Difficulty != models.DifficultyHard {
		t.Fatalf("difficulty %q, want hard", found.Difficulty)
	}

	client.ActingAs(&admin).Delete(exercisePath(exercise.ID)).AssertRedirect("/dashboard/exercises")
	client.AssertModelMissing(&exercise)
}

func TestUsersCanStoreExercises(t *testing.T) {
	client := tests.New(t)
	client.Seed("access")

	manager := grantUser(client, access.ExercisesView, access.ExercisesCreate)

	barbell := newEquipment(t, client, "Olympic Barbell")

	values := exerciseValues("Bench Press", barbell.ID)
	values.Set("difficulty", "hard")

	client.ActingAs(&manager).From("/dashboard/exercises/create").Post("/dashboard/exercises", values).AssertRedirect("/dashboard/exercises")

	exercise := findExerciseByName(t, client, "Bench Press")
	if exercise.ExerciseType != models.ExerciseTypeWeighted {
		t.Fatalf("exercise type %q, want weighted", exercise.ExerciseType)
	}
	if exercise.Category != models.ExerciseCategoryStrength {
		t.Fatalf("category %q, want strength", exercise.Category)
	}
	if exercise.Difficulty != models.DifficultyHard {
		t.Fatalf("difficulty %q, want hard", exercise.Difficulty)
	}
	if exercise.PrimaryMuscle != models.MuscleChest {
		t.Fatalf("primary muscle %q, want chest", exercise.PrimaryMuscle)
	}
	if exercise.Description == nil || *exercise.Description != "A short description" {
		t.Fatalf("description %v, want the submitted text", exercise.Description)
	}
	if got := exercise.TrackOptions.V; len(got) != 1 || got[0] != "reps" {
		t.Fatalf("track options %v, want [reps]", got)
	}
	if exercise.SecondaryMuscles == nil {
		t.Fatal("secondary muscles are missing")
	}
	if got := exercise.SecondaryMuscles.V; len(got) != 2 {
		t.Fatalf("secondary muscles %v, want triceps and shoulders", got)
	}

	loaded := findExerciseWithEquipment(t, client, exercise.ID)
	if len(loaded.Equipment) != 1 || loaded.Equipment[0].ID != barbell.ID {
		t.Fatalf("equipment %v, want the submitted barbell", loaded.Equipment)
	}

	client.AssertDatabaseCount("exercises", 1)
}

func TestUsersCanUpdateExercises(t *testing.T) {
	client := tests.New(t)
	client.Seed("access")

	manager := grantUser(client, access.ExercisesView, access.ExercisesCreate, access.ExercisesUpdate)

	barbell := newEquipment(t, client, "Olympic Barbell")
	bench := newEquipment(t, client, "Flat Bench")

	client.ActingAs(&manager).From("/dashboard/exercises/create").Post("/dashboard/exercises", exerciseValues("Bench Press", barbell.ID)).AssertRedirect("/dashboard/exercises")

	exercise := findExerciseByName(t, client, "Bench Press")

	values := exerciseValues("Bench Press Renamed", bench.ID)
	values.Set("difficulty", "hard")
	values.Del("secondary_muscles[]")

	client.ActingAs(&manager).From(exerciseEditPath(exercise.ID)).Put(exercisePath(exercise.ID), values).AssertRedirect("/dashboard/exercises")

	updated := findExerciseByID(t, client, exercise.ID)
	if updated.Name != "Bench Press Renamed" {
		t.Fatalf("name %q, want Bench Press Renamed", updated.Name)
	}
	if updated.Difficulty != models.DifficultyHard {
		t.Fatalf("difficulty %q, want hard", updated.Difficulty)
	}
	if updated.SecondaryMuscles != nil {
		t.Fatalf("secondary muscles %v, want cleared", updated.SecondaryMuscles.V)
	}

	loaded := findExerciseWithEquipment(t, client, exercise.ID)
	if len(loaded.Equipment) != 1 || loaded.Equipment[0].ID != bench.ID {
		t.Fatalf("equipment %v, want only the flat bench", loaded.Equipment)
	}

	client.AssertDatabaseCount("equipment_exercise", 1)
}

func TestUsersCanDestroyExercises(t *testing.T) {
	client := tests.New(t)
	client.Seed("access")

	manager := grantUser(client, access.ExercisesView, access.ExercisesCreate, access.ExercisesDelete)

	barbell := newEquipment(t, client, "Olympic Barbell")

	client.ActingAs(&manager).From("/dashboard/exercises/create").Post("/dashboard/exercises", exerciseValues("Bench Press", barbell.ID)).AssertRedirect("/dashboard/exercises")

	exercise := findExerciseByName(t, client, "Bench Press")
	client.AssertDatabaseCount("equipment_exercise", 1)

	client.ActingAs(&manager).Delete(exercisePath(exercise.ID)).AssertRedirect("/dashboard/exercises")
	client.AssertModelMissing(&exercise)
	client.AssertDatabaseCount("equipment_exercise", 0)

	client.ActingAs(&manager).Delete(exercisePath(exercise.ID)).AssertNotFound()
}

func TestDashboardExercisePagesHideCustomExercises(t *testing.T) {
	client := tests.New(t)
	client.Seed("access")

	admin := client.Create(factories.User)
	if err := permission.AssignRole(client.Context(), &admin, permission.Name(access.SuperAdminRole)); err != nil {
		t.Fatal(err)
	}

	owner := client.Create(factories.User)
	custom := client.Create(factories.Exercise.State(factories.Custom(&owner)), func(exercise *models.Exercise) {
		exercise.Name = "My Custom Plank"
	})
	client.Create(factories.Exercise, func(exercise *models.Exercise) {
		exercise.Name = "System Plank"
	})

	index := client.ActingAs(&admin).Get("/dashboard/exercises").AssertOK().AssertInertia("Exercises/Index")
	if names := exerciseNames(index.Prop[exerciseIndexProps]("exercises")); !equalStrings(names, []string{"System Plank"}) {
		t.Fatalf("index rows %v, want only the system exercise", names)
	}

	client.ActingAs(&admin).Get(exercisePath(custom.ID)).AssertNotFound()
	client.ActingAs(&admin).Get(exerciseEditPath(custom.ID)).AssertNotFound()
	client.ActingAs(&admin).From(exerciseEditPath(custom.ID)).
		Put(exercisePath(custom.ID), exerciseValues("Renamed")).
		AssertNotFound()
	client.ActingAs(&admin).Delete(exercisePath(custom.ID)).AssertNotFound()

	if found := findExerciseByID(t, client, custom.ID); found.Name != "My Custom Plank" {
		t.Fatalf("name %q, want the custom exercise untouched", found.Name)
	}
}

func TestExerciseValidationRejectsBadInput(t *testing.T) {
	client := tests.New(t)
	client.Seed("access")

	manager := grantUser(client, access.ExercisesView, access.ExercisesCreate)

	barbell := newEquipment(t, client, "Olympic Barbell")
	client.Create(factories.Exercise, func(exercise *models.Exercise) { exercise.Name = "Taken Name" })

	cases := []struct {
		name   string
		field  string
		change func(url.Values)
	}{
		{"invalid difficulty", "difficulty", func(values url.Values) { values.Set("difficulty", "impossible") }},
		{"invalid type", "exercise_type", func(values url.Values) { values.Set("exercise_type", "isometric") }},
		{"invalid category", "category", func(values url.Values) { values.Set("category", "mobility") }},
		{"invalid primary muscle", "primary_muscle", func(values url.Values) { values.Set("primary_muscle", "neck") }},
		{"invalid track option", "track_options.0", func(values url.Values) { values.Set("track_options[]", "calories") }},
		{"empty track options", "track_options", func(values url.Values) { values.Del("track_options[]") }},
		{"duplicate track options", "track_options.1", func(values url.Values) {
			values.Del("track_options[]")
			values.Add("track_options[]", "reps")
			values.Add("track_options[]", "reps")
		}},
		{"invalid secondary muscle", "secondary_muscles.0", func(values url.Values) { values.Set("secondary_muscles[]", "neck") }},
		{"duplicate secondary muscles", "secondary_muscles.1", func(values url.Values) {
			values.Del("secondary_muscles[]")
			values.Add("secondary_muscles[]", "triceps")
			values.Add("secondary_muscles[]", "triceps")
		}},
		{"unknown equipment", "equipment_ids.0", func(values url.Values) { values.Set("equipment_ids[]", "999999") }},
		{"duplicate equipment", "equipment_ids.1", func(values url.Values) {
			values.Del("equipment_ids[]")
			values.Add("equipment_ids[]", fmt.Sprint(barbell.ID))
			values.Add("equipment_ids[]", fmt.Sprint(barbell.ID))
		}},
		{"duplicate name", "name", func(values url.Values) { values.Set("name", "Taken Name") }},
	}

	for index, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			values := exerciseValues(fmt.Sprintf("Exercise %02d", index), barbell.ID)
			testCase.change(values)

			client.ActingAs(&manager).From("/dashboard/exercises/create").Post("/dashboard/exercises", values).
				AssertRedirectBackWithErrors(testCase.field)
		})
	}

	client.AssertDatabaseCount("exercises", 1)
}

func TestExerciseIndexSearchesFiltersAndPaginates(t *testing.T) {
	client := tests.New(t)
	client.Seed("access")

	viewer := grantUser(client, access.ExercisesView)

	for index := range 16 {
		client.Create(factories.Exercise, func(exercise *models.Exercise) {
			exercise.Name = fmt.Sprintf("Filler %02d", index+1)
		})
	}
	client.Create(factories.Exercise, func(exercise *models.Exercise) {
		exercise.Name = "Bench Press"
		exercise.ExerciseType = models.ExerciseTypeWeighted
		exercise.Difficulty = models.DifficultyMedium
	})
	client.Create(factories.Exercise, func(exercise *models.Exercise) {
		exercise.Name = "Bench Dip"
		exercise.ExerciseType = models.ExerciseTypeBodyweight
		exercise.Difficulty = models.DifficultyHard
	})
	client.Create(factories.Exercise, func(exercise *models.Exercise) {
		exercise.Name = "Treadmill Run"
		exercise.ExerciseType = models.ExerciseTypeBodyweight
		exercise.Category = models.ExerciseCategoryCardio
		exercise.Difficulty = models.DifficultyEasy
	})

	search := client.ActingAs(&viewer).Get("/dashboard/exercises?search=Bench").AssertInertia("Exercises/Index")
	if names := exerciseNames(search.Prop[exerciseIndexProps]("exercises")); !equalStrings(names, []string{"Bench Dip", "Bench Press"}) {
		t.Fatalf("search %v, want the two bench exercises", names)
	}

	byType := client.ActingAs(&viewer).Get("/dashboard/exercises?type=bodyweight")
	if names := exerciseNames(byType.Prop[exerciseIndexProps]("exercises")); !equalStrings(names, []string{"Bench Dip", "Treadmill Run"}) {
		t.Fatalf("type filter %v, want the bodyweight exercises", names)
	}

	byDifficulty := client.ActingAs(&viewer).Get("/dashboard/exercises?difficulty=hard")
	if names := exerciseNames(byDifficulty.Prop[exerciseIndexProps]("exercises")); !equalStrings(names, []string{"Bench Dip"}) {
		t.Fatalf("difficulty filter %v, want the hard exercise", names)
	}

	page := client.ActingAs(&viewer).Get("/dashboard/exercises?search=Filler&page=2").AssertInertia("Exercises/Index")
	paginated := page.Prop[exerciseIndexProps]("exercises")
	if paginated.CurrentPage != 2 {
		t.Fatalf("current page %d, want 2", paginated.CurrentPage)
	}
	if names := exerciseNames(paginated); !equalStrings(names, []string{"Filler 16"}) {
		t.Fatalf("page 2 rows %v, want the sixteenth filler", names)
	}

	keepsFilter := false
	for _, link := range paginated.Links {
		if strings.Contains(link.URL, "search=Filler") {
			keepsFilter = true
		}
	}
	if !keepsFilter {
		t.Fatalf("page links %v drop the search filter", paginated.Links)
	}
}

func TestDashboardGatesExercisesNavByPermission(t *testing.T) {
	client := tests.New(t)
	client.Seed("access")

	plain := client.Create(factories.User)
	client.ActingAs(&plain).Get("/dashboard").AssertSee(`"exercises.view":false`).AssertDontSee(`"exercises.view":true`)

	viewer := grantUser(client, access.ExercisesView)
	client.ActingAs(&viewer).Get("/dashboard").AssertSee(`"exercises.view":true`)
}

func TestExerciseSeederSeedsTheCatalog(t *testing.T) {
	client := tests.New(t)
	client.Seed("exercises")

	exercises := seededExercises(t, client)
	if len(exercises) == 0 {
		t.Fatal("the seeder added no exercises")
	}

	difficulties := map[models.Difficulty]bool{}
	equipped := 0
	for _, exercise := range exercises {
		difficulties[exercise.Difficulty] = true
		if len(exercise.TrackOptions.V) == 0 {
			t.Fatalf("%s tracks nothing", exercise.Name)
		}
		if len(exercise.Equipment) > 0 {
			equipped++
		}
	}
	for _, difficulty := range models.Difficulties() {
		if !difficulties[difficulty] {
			t.Fatalf("no seeded exercise has difficulty %q", difficulty)
		}
	}
	if equipped == 0 {
		t.Fatal("no seeded exercise has equipment")
	}

	client.Seed("exercises")
	if again := seededExercises(t, client); len(again) != len(exercises) {
		t.Fatalf("seeding twice grew the catalog from %d to %d", len(exercises), len(again))
	}
}

func TestExercisesReceiveUniqueVersionSevenUUIDs(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	first := client.Create(factories.Exercise)
	second := client.Create(factories.Exercise)
	custom := client.Create(factories.Exercise.State(factories.Custom(&user)))

	for _, exercise := range []models.Exercise{first, second, custom} {
		if exercise.ID == uuid.Nil() {
			t.Fatal("a new exercise has a zero UUID")
		}
		if version := exercise.ID[6] >> 4; version != 7 {
			t.Fatalf("uuid %s has version %d, want 7", exercise.ID, version)
		}
	}
	if first.ID == second.ID {
		t.Fatalf("both exercises share uuid %s", first.ID)
	}
}

func TestExerciseOwnershipClassification(t *testing.T) {
	client := tests.New(t)

	system := client.Create(factories.Exercise)
	if !system.IsSystem() || system.IsCustom() {
		t.Fatalf("system exercise: IsSystem %v, IsCustom %v, want true, false", system.IsSystem(), system.IsCustom())
	}

	user := client.Create(factories.User)
	custom := client.Create(factories.Exercise.State(factories.Custom(&user)))
	if custom.IsSystem() || !custom.IsCustom() {
		t.Fatalf("custom exercise: IsSystem %v, IsCustom %v, want false, true", custom.IsSystem(), custom.IsCustom())
	}
}

func TestDeletingAUserCascadesToTheirCustomExercises(t *testing.T) {
	client := tests.New(t)

	user := client.Create(factories.User)
	custom := client.Create(factories.Exercise.State(factories.Custom(&user)))
	system := client.Create(factories.Exercise)

	if err := model.Delete(client.Context(), &user); err != nil {
		t.Fatal(err)
	}

	client.AssertModelMissing(&custom)
	client.AssertModelExists(&system)
}

func TestExerciseDifficultyRoundTripsThroughTheDatabase(t *testing.T) {
	client := tests.New(t)

	exercise := client.Create(factories.Exercise, func(exercise *models.Exercise) {
		exercise.Difficulty = models.DifficultyHard
	})

	found, err := model.Find[models.Exercise](client.Context(), exercise.ID)
	if err != nil {
		t.Fatal(err)
	}
	if found.Difficulty != models.DifficultyHard {
		t.Fatalf("difficulty %q, want hard", found.Difficulty)
	}
}

func TestExerciseEquipmentRelationSyncsBothDirections(t *testing.T) {
	client := tests.New(t)

	barbell := newEquipment(t, client, "Olympic Barbell")
	exercise := client.Create(factories.Exercise)

	if err := model.Attach(client.Context(), &exercise, "equipment", barbell.ID); err != nil {
		t.Fatal(err)
	}

	loaded := findExerciseWithEquipment(t, client, exercise.ID)
	if len(loaded.Equipment) != 1 || loaded.Equipment[0].ID != barbell.ID {
		t.Fatalf("equipment %v, want the barbell", loaded.Equipment)
	}

	others, err := model.Related[models.Exercise](&barbell, "exercises").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(others) != 1 || others[0].ID != exercise.ID {
		t.Fatalf("the barbell links %v, want the exercise", others)
	}
}

func exerciseValues(name string, equipmentIDs ...int64) url.Values {
	values := url.Values{
		"name":                {name},
		"description":         {"A short description"},
		"exercise_type":       {"weighted"},
		"category":            {"strength"},
		"difficulty":          {"medium"},
		"track_options[]":     {"reps"},
		"primary_muscle":      {"chest"},
		"secondary_muscles[]": {"triceps", "shoulders"},
	}
	for _, id := range equipmentIDs {
		values.Add("equipment_ids[]", fmt.Sprint(id))
	}

	return values
}

func exercisePath(id uuid.UUID) string {
	return "/dashboard/exercises/" + id.String()
}

func exerciseEditPath(id uuid.UUID) string {
	return exercisePath(id) + "/edit"
}

func newEquipment(t *testing.T, client *laraveltest.Client, name string) models.Equipment {
	t.Helper()

	equipment := models.Equipment{Name: name, Category: models.EquipmentCategoryFreeWeights}
	if err := model.Create(client.Context(), &equipment); err != nil {
		t.Fatal(err)
	}

	return equipment
}

func findExerciseByName(t *testing.T, client *laraveltest.Client, name string) models.Exercise {
	t.Helper()

	exercise, err := model.Query[models.Exercise]().Where("name", "=", name).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return exercise
}

func findExerciseByID(t *testing.T, client *laraveltest.Client, id uuid.UUID) models.Exercise {
	t.Helper()

	exercise, err := model.Find[models.Exercise](client.Context(), id)
	if err != nil {
		t.Fatal(err)
	}

	return exercise
}

func findExerciseWithEquipment(t *testing.T, client *laraveltest.Client, id uuid.UUID) models.Exercise {
	t.Helper()

	exercise, err := model.Query[models.Exercise]().With("equipment").Find(client.Context(), id)
	if err != nil {
		t.Fatal(err)
	}

	return exercise
}

func seededExercises(t *testing.T, client *laraveltest.Client) []models.Exercise {
	t.Helper()

	exercises, err := model.Query[models.Exercise]().With("equipment").OrderBy("name").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return exercises
}

func exerciseNames(props exerciseIndexProps) []string {
	names := make([]string, 0, len(props.Data))
	for _, exercise := range props.Data {
		names = append(names, exercise.Name)
	}

	return names
}

func equalStrings(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}

	return true
}
