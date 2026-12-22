package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	permission "github.com/spatie/laravel-permission-go"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"uuid"

	"app/access"
	"app/database/factories"
	"app/models"
	"app/tests"
)

type workoutIndexProps struct {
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

type workoutDetailProps struct {
	UUID      string `json:"uuid"`
	Name      string `json:"name"`
	Exercises []struct {
		UUID     string `json:"uuid"`
		Name     string `json:"name"`
		Position int    `json:"position"`
	} `json:"exercises"`
}

type workoutFormViewProps struct {
	Name        string   `json:"name"`
	ExerciseIDs []string `json:"exercise_ids"`
}

type exerciseOptionRow struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func TestGuestsAreRedirectedFromWorkoutPages(t *testing.T) {
	client := tests.New(t)

	for _, path := range []string{
		"/dashboard/workouts",
		"/dashboard/workouts/create",
		"/dashboard/workouts/not-a-uuid",
		"/dashboard/workouts/not-a-uuid/edit",
	} {
		client.Get(path).AssertRedirect("/login")
	}
}

func TestUsersWithoutWorkoutPermissionAreForbidden(t *testing.T) {
	client := tests.New(t)
	client.Seed("access")
	user := client.Create(factories.User)
	workout := client.Create(factories.Workout)
	exercise := client.Create(factories.Exercise)

	client.ActingAs(&user).Get("/dashboard/workouts").AssertForbidden()
	client.ActingAs(&user).Get("/dashboard/workouts/create").AssertForbidden()
	client.ActingAs(&user).From("/dashboard/workouts/create").Post("/dashboard/workouts", workoutValues("Bench Day")).AssertForbidden()
	client.ActingAs(&user).Get(workoutPath(workout.ID)).AssertForbidden()
	client.ActingAs(&user).From(workoutEditPath(workout.ID)).Put(workoutPath(workout.ID), workoutValues("Bench Day")).AssertForbidden()
	client.ActingAs(&user).Delete(workoutPath(workout.ID)).AssertForbidden()
	client.ActingAs(&user).From(workoutExercisesPath(workout.ID)).
		Post(workoutExercisesPath(workout.ID), url.Values{"exercise_ids[]": {exercise.ID.String()}}).
		AssertForbidden()
	client.ActingAs(&user).Delete(workoutExercisePath(workout.ID, exercise.ID)).AssertForbidden()
	client.ActingAs(&user).From(workoutExercisesPath(workout.ID)).
		Put(workoutExercisesPath(workout.ID), url.Values{"exercise_ids[]": {exercise.ID.String()}}).
		AssertForbidden()
}

func TestWorkoutViewPermissionAllowsReadOnlyPages(t *testing.T) {
	client := tests.New(t)
	client.Seed("access")

	viewer := grantUser(client, access.WorkoutsView)
	workout := client.Create(factories.Workout)
	exercise := client.Create(factories.Exercise)

	index := client.ActingAs(&viewer).Get("/dashboard/workouts").AssertOK().AssertInertia("Workouts/Index")
	index.AssertSee(`"workouts.create":false`).
		AssertSee(`"workouts.update":false`).
		AssertSee(`"workouts.delete":false`)
	client.ActingAs(&viewer).Get(workoutPath(workout.ID)).AssertOK().AssertInertia("Workouts/Show")

	client.ActingAs(&viewer).Get("/dashboard/workouts/create").AssertForbidden()
	client.ActingAs(&viewer).From("/dashboard/workouts/create").Post("/dashboard/workouts", workoutValues("Bench Day")).AssertForbidden()
	client.ActingAs(&viewer).From(workoutEditPath(workout.ID)).Put(workoutPath(workout.ID), workoutValues("Bench Day")).AssertForbidden()
	client.ActingAs(&viewer).Delete(workoutPath(workout.ID)).AssertForbidden()
	client.ActingAs(&viewer).Post(workoutExercisesPath(workout.ID), url.Values{"exercise_ids[]": {exercise.ID.String()}}).AssertForbidden()
	client.ActingAs(&viewer).Delete(workoutExercisePath(workout.ID, exercise.ID)).AssertForbidden()
	client.ActingAs(&viewer).Put(workoutExercisesPath(workout.ID), url.Values{"exercise_ids[]": {exercise.ID.String()}}).AssertForbidden()
}

func TestSuperAdminPassesEveryWorkoutRoute(t *testing.T) {
	client := tests.New(t)
	client.Seed("access")

	admin := client.Create(factories.User)
	if err := permission.AssignRole(client.Context(), &admin, permission.Name(access.SuperAdminRole)); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).Get("/dashboard/workouts").AssertOK().AssertInertia("Workouts/Index")
	client.ActingAs(&admin).Get("/dashboard/workouts/create").AssertOK().AssertInertia("Workouts/Create")

	client.ActingAs(&admin).From("/dashboard/workouts/create").Post("/dashboard/workouts", workoutValues("Bench Day")).AssertRedirect("/dashboard/workouts")

	workout := findWorkoutByName(t, client, "Bench Day")

	client.ActingAs(&admin).Get(workoutPath(workout.ID)).AssertOK().AssertInertia("Workouts/Show")
	client.ActingAs(&admin).Get(workoutEditPath(workout.ID)).AssertOK().AssertInertia("Workouts/Edit")

	client.ActingAs(&admin).From(workoutEditPath(workout.ID)).
		Put(workoutPath(workout.ID), workoutValues("Incline Bench Day")).
		AssertRedirect("/dashboard/workouts")

	if found := findWorkoutByName(t, client, "Incline Bench Day"); found.Difficulty != models.WorkoutDifficultyIntermediate {
		t.Fatalf("difficulty %q, want intermediate", found.Difficulty)
	}

	client.ActingAs(&admin).Delete(workoutPath(workout.ID)).AssertRedirect("/dashboard/workouts")
	client.AssertModelMissing(&workout)
}

func TestUsersCanStoreWorkouts(t *testing.T) {
	client := tests.New(t)
	client.Seed("access")

	manager := grantUser(client, access.WorkoutsView, access.WorkoutsCreate)

	client.ActingAs(&manager).From("/dashboard/workouts/create").Post("/dashboard/workouts", workoutValues("Push Day")).AssertRedirect("/dashboard/workouts")

	workout := findWorkoutByName(t, client, "Push Day")
	if workout.UserID != nil {
		t.Fatalf("user id %v, want nil for a system workout", workout.UserID)
	}
	if workout.Description == nil || *workout.Description != "A short description" {
		t.Fatalf("description %v, want the submitted text", workout.Description)
	}
	if workout.Category == nil || *workout.Category != models.WorkoutCategoryStrength {
		t.Fatalf("category %v, want strength", workout.Category)
	}
	if workout.Difficulty != models.WorkoutDifficultyIntermediate {
		t.Fatalf("difficulty %q, want intermediate", workout.Difficulty)
	}
	if workout.EstimatedDuration == nil || *workout.EstimatedDuration != 45 {
		t.Fatalf("estimated duration %v, want 45", workout.EstimatedDuration)
	}
	if workout.Notes == nil || *workout.Notes != "Keep it tight" {
		t.Fatalf("notes %v, want the submitted text", workout.Notes)
	}

	client.AssertDatabaseCount("workouts", 1)
}

func TestUsersCanUpdateWorkouts(t *testing.T) {
	client := tests.New(t)
	client.Seed("access")

	manager := grantUser(client, access.WorkoutsView, access.WorkoutsUpdate)
	workout := client.Create(factories.Workout)

	values := workoutValues("Renamed Day")
	values.Set("difficulty", "advanced")

	client.ActingAs(&manager).From(workoutEditPath(workout.ID)).
		Put(workoutPath(workout.ID), values).
		AssertRedirect("/dashboard/workouts")

	updated := findWorkout(t, client, workout.ID)
	if updated.Name != "Renamed Day" {
		t.Fatalf("name %q, want Renamed Day", updated.Name)
	}
	if updated.Difficulty != models.WorkoutDifficultyAdvanced {
		t.Fatalf("difficulty %q, want advanced", updated.Difficulty)
	}
	if updated.Description == nil || *updated.Description != "A short description" {
		t.Fatalf("description %v, want the submitted text", updated.Description)
	}
}

func TestUsersCanStoreWorkoutsWithExercises(t *testing.T) {
	client := tests.New(t)
	client.Seed("access")

	manager := grantUser(client, access.WorkoutsView, access.WorkoutsCreate)

	bench := client.Create(factories.Exercise, func(exercise *models.Exercise) { exercise.Name = "Bench Press" })
	plank := client.Create(factories.Exercise, func(exercise *models.Exercise) { exercise.Name = "Plank" })

	values := workoutValues("Full Body")
	values.Add("exercise_ids[]", plank.ID.String())
	values.Add("exercise_ids[]", bench.ID.String())

	client.ActingAs(&manager).From("/dashboard/workouts/create").Post("/dashboard/workouts", values).AssertRedirect("/dashboard/workouts")

	workout := findWorkoutByName(t, client, "Full Body")
	assertWorkoutOrder(t, client, &workout, "Plank", "Bench Press")
	client.AssertDatabaseCount("workout_exercise", 2)
}

func TestUsersCanUpdateWorkoutExercises(t *testing.T) {
	client := tests.New(t)
	client.Seed("access")

	manager := grantUser(client, access.WorkoutsView, access.WorkoutsUpdate)

	workout := client.Create(factories.Workout)
	first := client.Create(factories.Exercise, func(exercise *models.Exercise) { exercise.Name = "Bench Press" })
	second := client.Create(factories.Exercise, func(exercise *models.Exercise) { exercise.Name = "Plank" })
	third := client.Create(factories.Exercise, func(exercise *models.Exercise) { exercise.Name = "Cable Row" })
	fourth := client.Create(factories.Exercise, func(exercise *models.Exercise) { exercise.Name = "Lat Pulldown" })

	sets := int64(4)
	if _, err := model.SyncWith(client.Context(), &workout, "exercises", map[uuid.UUID]db.Values{
		first.ID:  {"position": 0, "target_sets": nil, "target_reps": nil},
		second.ID: {"position": 1, "target_sets": sets, "target_reps": nil},
		third.ID:  {"position": 2, "target_sets": nil, "target_reps": nil},
	}); err != nil {
		t.Fatal(err)
	}

	edit := client.ActingAs(&manager).Get(workoutEditPath(workout.ID)).AssertInertia("Workouts/Edit")
	started := edit.Prop[workoutFormViewProps]("workout")
	if started.Name != workout.Name {
		t.Fatalf("edit form name %q, want %q", started.Name, workout.Name)
	}
	if !equalStrings(started.ExerciseIDs, []string{first.ID.String(), second.ID.String(), third.ID.String()}) {
		t.Fatalf("edit form starts from %v, want the stored order", started.ExerciseIDs)
	}

	// Drop the first exercise, append the fourth, and lead with the third.
	values := workoutValues(workout.Name)
	values.Add("exercise_ids[]", third.ID.String())
	values.Add("exercise_ids[]", second.ID.String())
	values.Add("exercise_ids[]", fourth.ID.String())

	client.ActingAs(&manager).From(workoutEditPath(workout.ID)).
		Put(workoutPath(workout.ID), values).
		AssertRedirect("/dashboard/workouts")

	assertWorkoutOrder(t, client, &workout, "Cable Row", "Plank", "Lat Pulldown")
	client.AssertDatabaseCount("workout_exercise", 3)

	loaded, err := model.Related[models.WorkoutExercise](&workout, "exercises").
		OrderBy("workout_exercise.position").
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	targets := map[uuid.UUID]*int64{}
	for _, item := range loaded {
		targets[item.ID] = item.Join.TargetSets
	}
	if targets[second.ID] == nil || *targets[second.ID] != sets {
		t.Fatalf("plank target sets %v, want %d to survive the update", targets[second.ID], sets)
	}
	if _, removed := targets[first.ID]; removed {
		t.Fatal("the removed exercise is still assigned")
	}
}

func TestWorkoutFormRejectsInvalidExerciseIDs(t *testing.T) {
	client := tests.New(t)
	client.Seed("access")

	manager := grantUser(client, access.WorkoutsView, access.WorkoutsCreate, access.WorkoutsUpdate)

	existing := client.Create(factories.Workout, func(workout *models.Workout) { workout.Name = "Taken Name" })
	bench := client.Create(factories.Exercise, func(exercise *models.Exercise) { exercise.Name = "Bench Press" })
	owner := client.Create(factories.User)
	private := client.Create(factories.Exercise.State(factories.Custom(&owner)), func(exercise *models.Exercise) {
		exercise.Name = "Private Row"
	})

	// The form only ever offers system exercises, so a private one can't be picked.
	create := client.ActingAs(&manager).Get("/dashboard/workouts/create").AssertInertia("Workouts/Create")
	offered := create.Prop[[]exerciseOptionRow]("exercise_options")
	names := make([]string, 0, len(offered))
	for _, option := range offered {
		names = append(names, option.Name)
	}
	if !equalStrings(names, []string{"Bench Press"}) {
		t.Fatalf("form options %v, want only the system exercise", names)
	}

	cases := []struct {
		name   string
		change func(url.Values)
	}{
		{"duplicate id", func(values url.Values) {
			values.Add("exercise_ids[]", bench.ID.String())
			values.Add("exercise_ids[]", bench.ID.String())
		}},
		{"unknown id", func(values url.Values) { values.Add("exercise_ids[]", uuid.New().String()) }},
		{"custom exercise", func(values url.Values) { values.Add("exercise_ids[]", private.ID.String()) }},
	}

	for index, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			values := workoutValues(fmt.Sprintf("Workout %02d", index))
			testCase.change(values)

			client.ActingAs(&manager).From("/dashboard/workouts/create").Post("/dashboard/workouts", values).
				AssertRedirectBackWithErrors("exercise_ids")
		})
	}

	update := workoutValues(existing.Name)
	update.Add("exercise_ids[]", private.ID.String())
	client.ActingAs(&manager).From(workoutEditPath(existing.ID)).
		Put(workoutPath(existing.ID), update).
		AssertRedirectBackWithErrors("exercise_ids")

	client.AssertDatabaseCount("workouts", 1)
	client.AssertDatabaseCount("workout_exercise", 0)
}

func TestUsersCanDestroyWorkouts(t *testing.T) {
	client := tests.New(t)
	client.Seed("access")

	manager := grantUser(client, access.WorkoutsView, access.WorkoutsDelete)

	workout := client.Create(factories.Workout)
	exercise := client.Create(factories.Exercise)
	if err := model.Attach(client.Context(), &workout, "exercises", exercise.ID); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseCount("workout_exercise", 1)

	client.ActingAs(&manager).Delete(workoutPath(workout.ID)).AssertRedirect("/dashboard/workouts")

	client.AssertModelMissing(&workout)
	client.AssertDatabaseCount("workout_exercise", 0)
	client.AssertModelExists(&exercise)
}

func TestDashboardWorkoutPagesHideCustomWorkouts(t *testing.T) {
	client := tests.New(t)
	client.Seed("access")

	admin := client.Create(factories.User)
	if err := permission.AssignRole(client.Context(), &admin, permission.Name(access.SuperAdminRole)); err != nil {
		t.Fatal(err)
	}

	owner := client.Create(factories.User)
	custom := client.Create(factories.Workout.State(factories.CustomWorkout(&owner)), func(workout *models.Workout) {
		workout.Name = "My Custom Plan"
	})
	client.Create(factories.Workout, func(workout *models.Workout) {
		workout.Name = "System Plan"
	})

	index := client.ActingAs(&admin).Get("/dashboard/workouts").AssertOK().AssertInertia("Workouts/Index")
	if names := workoutNames(index.Prop[workoutIndexProps]("workouts")); !equalStrings(names, []string{"System Plan"}) {
		t.Fatalf("index rows %v, want only the system workout", names)
	}

	client.ActingAs(&admin).Get(workoutPath(custom.ID)).AssertNotFound()
	client.ActingAs(&admin).Get(workoutEditPath(custom.ID)).AssertNotFound()
	client.ActingAs(&admin).From(workoutEditPath(custom.ID)).
		Put(workoutPath(custom.ID), workoutValues("Renamed Plan")).
		AssertNotFound()
	client.ActingAs(&admin).Delete(workoutPath(custom.ID)).AssertNotFound()

	exercise := client.Create(factories.Exercise)
	client.ActingAs(&admin).Post(workoutExercisesPath(custom.ID), url.Values{"exercise_ids[]": {exercise.ID.String()}}).AssertNotFound()
	client.ActingAs(&admin).Delete(workoutExercisePath(custom.ID, exercise.ID)).AssertNotFound()
	client.ActingAs(&admin).Put(workoutExercisesPath(custom.ID), url.Values{"exercise_ids[]": {exercise.ID.String()}}).AssertNotFound()

	client.AssertDatabaseCount("workout_exercise", 0)
	if found := findWorkout(t, client, custom.ID); found.Name != "My Custom Plan" {
		t.Fatalf("name %q, want the custom workout untouched", found.Name)
	}
}

func TestWorkoutValidationRejectsBadInput(t *testing.T) {
	client := tests.New(t)
	client.Seed("access")

	manager := grantUser(client, access.WorkoutsView, access.WorkoutsCreate)

	client.Create(factories.Workout, func(workout *models.Workout) { workout.Name = "Taken Name" })

	cases := []struct {
		name   string
		field  string
		change func(url.Values)
	}{
		{"invalid difficulty", "difficulty", func(values url.Values) { values.Set("difficulty", "impossible") }},
		{"invalid category", "category", func(values url.Values) { values.Set("category", "bodybuilding") }},
		{"negative duration", "estimated_duration", func(values url.Values) { values.Set("estimated_duration", "-5") }},
		{"duplicate name", "name", func(values url.Values) { values.Set("name", "Taken Name") }},
	}

	for index, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			values := workoutValues(fmt.Sprintf("Workout %02d", index))
			testCase.change(values)

			client.ActingAs(&manager).From("/dashboard/workouts/create").Post("/dashboard/workouts", values).
				AssertRedirectBackWithErrors(testCase.field)
		})
	}

	client.AssertDatabaseCount("workouts", 1)
}

func TestWorkoutIndexSearchesFiltersAndPaginates(t *testing.T) {
	client := tests.New(t)
	client.Seed("access")

	viewer := grantUser(client, access.WorkoutsView)

	for index := range 16 {
		client.Create(factories.Workout, func(workout *models.Workout) {
			workout.Name = fmt.Sprintf("Filler %02d", index+1)
		})
	}
	client.Create(factories.Workout, func(workout *models.Workout) {
		workout.Name = "Bench Day"
		workout.Difficulty = models.WorkoutDifficultyAdvanced
		category := models.WorkoutCategoryStrength
		workout.Category = &category
	})
	client.Create(factories.Workout, func(workout *models.Workout) {
		workout.Name = "Bench Flow"
		workout.Difficulty = models.WorkoutDifficultyBeginner
		category := models.WorkoutCategoryMobility
		workout.Category = &category
	})
	client.Create(factories.Workout, func(workout *models.Workout) {
		workout.Name = "Treadmill Plan"
		workout.Difficulty = models.WorkoutDifficultyBeginner
		category := models.WorkoutCategoryCardio
		workout.Category = &category
	})

	search := client.ActingAs(&viewer).Get("/dashboard/workouts?search=Bench").AssertInertia("Workouts/Index")
	if names := workoutNames(search.Prop[workoutIndexProps]("workouts")); !equalStrings(names, []string{"Bench Day", "Bench Flow"}) {
		t.Fatalf("search %v, want the two bench workouts", names)
	}

	byDifficulty := client.ActingAs(&viewer).Get("/dashboard/workouts?difficulty=advanced")
	if names := workoutNames(byDifficulty.Prop[workoutIndexProps]("workouts")); !equalStrings(names, []string{"Bench Day"}) {
		t.Fatalf("difficulty filter %v, want the advanced workout", names)
	}

	byCategory := client.ActingAs(&viewer).Get("/dashboard/workouts?category=cardio")
	if names := workoutNames(byCategory.Prop[workoutIndexProps]("workouts")); !equalStrings(names, []string{"Treadmill Plan"}) {
		t.Fatalf("category filter %v, want the cardio workout", names)
	}

	page := client.ActingAs(&viewer).Get("/dashboard/workouts?search=Filler&page=2").AssertInertia("Workouts/Index")
	paginated := page.Prop[workoutIndexProps]("workouts")
	if paginated.CurrentPage != 2 {
		t.Fatalf("current page %d, want 2", paginated.CurrentPage)
	}
	if names := workoutNames(paginated); !equalStrings(names, []string{"Filler 16"}) {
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

func TestWorkoutAssignExercises(t *testing.T) {
	client := tests.New(t)
	client.Seed("access")

	manager := grantUser(client, access.WorkoutsView, access.WorkoutsUpdate)

	workout := client.Create(factories.Workout)
	bench := client.Create(factories.Exercise, func(exercise *models.Exercise) { exercise.Name = "Bench Press" })
	plank := client.Create(factories.Exercise, func(exercise *models.Exercise) { exercise.Name = "Plank" })
	owner := client.Create(factories.User)
	private := client.Create(factories.Exercise.State(factories.Custom(&owner)), func(exercise *models.Exercise) {
		exercise.Name = "Private Row"
	})

	client.ActingAs(&manager).From(workoutPath(workout.ID)).
		Post(workoutExercisesPath(workout.ID), url.Values{"exercise_ids[]": {bench.ID.String(), plank.ID.String()}}).
		AssertRedirect(workoutPath(workout.ID))

	assertWorkoutOrder(t, client, &workout, "Bench Press", "Plank")

	client.ActingAs(&manager).From(workoutPath(workout.ID)).
		Post(workoutExercisesPath(workout.ID), url.Values{"exercise_ids[]": {bench.ID.String()}}).
		AssertRedirectBackWithErrors("exercise_ids")

	client.ActingAs(&manager).From(workoutPath(workout.ID)).
		Post(workoutExercisesPath(workout.ID), url.Values{"exercise_ids[]": {uuid.New().String()}}).
		AssertRedirectBackWithErrors("exercise_ids")

	client.ActingAs(&manager).From(workoutPath(workout.ID)).
		Post(workoutExercisesPath(workout.ID), url.Values{"exercise_ids[]": {private.ID.String()}}).
		AssertRedirectBackWithErrors("exercise_ids")

	assertWorkoutOrder(t, client, &workout, "Bench Press", "Plank")
	client.AssertDatabaseCount("workout_exercise", 2)
}

func TestWorkoutRemoveExercise(t *testing.T) {
	client := tests.New(t)
	client.Seed("access")

	manager := grantUser(client, access.WorkoutsView, access.WorkoutsUpdate)

	workout := client.Create(factories.Workout)
	first := client.Create(factories.Exercise, func(exercise *models.Exercise) { exercise.Name = "Bench Press" })
	second := client.Create(factories.Exercise, func(exercise *models.Exercise) { exercise.Name = "Plank" })
	third := client.Create(factories.Exercise, func(exercise *models.Exercise) { exercise.Name = "Cable Row" })

	syncWorkoutExercises(t, client, &workout, first, second, third)

	client.ActingAs(&manager).Delete(workoutExercisePath(workout.ID, second.ID)).AssertRedirect(workoutPath(workout.ID))

	assertWorkoutOrder(t, client, &workout, "Bench Press", "Cable Row")

	client.ActingAs(&manager).Delete(workoutExercisePath(workout.ID, second.ID)).AssertNotFound()

	assertWorkoutOrder(t, client, &workout, "Bench Press", "Cable Row")
	client.AssertDatabaseCount("workout_exercise", 2)
}

func TestWorkoutReorderExercises(t *testing.T) {
	client := tests.New(t)
	client.Seed("access")

	manager := grantUser(client, access.WorkoutsView, access.WorkoutsUpdate)

	workout := client.Create(factories.Workout)
	first := client.Create(factories.Exercise, func(exercise *models.Exercise) { exercise.Name = "Bench Press" })
	second := client.Create(factories.Exercise, func(exercise *models.Exercise) { exercise.Name = "Plank" })
	third := client.Create(factories.Exercise, func(exercise *models.Exercise) { exercise.Name = "Cable Row" })

	syncWorkoutExercises(t, client, &workout, first, second, third)

	client.ActingAs(&manager).From(workoutPath(workout.ID)).
		Put(workoutExercisesPath(workout.ID), url.Values{"exercise_ids[]": {third.ID.String(), first.ID.String(), second.ID.String()}}).
		AssertRedirect(workoutPath(workout.ID))

	want := []string{"Cable Row", "Bench Press", "Plank"}
	show := client.ActingAs(&manager).Get(workoutPath(workout.ID)).AssertInertia("Workouts/Show")
	if names := detailNames(show.Prop[workoutDetailProps]("workout")); !equalStrings(names, want) {
		t.Fatalf("reloaded order %v, want %v", names, want)
	}
	assertWorkoutOrder(t, client, &workout, want...)

	client.ActingAs(&manager).From(workoutPath(workout.ID)).
		Put(workoutExercisesPath(workout.ID), url.Values{"exercise_ids[]": {third.ID.String(), first.ID.String()}}).
		AssertRedirectBackWithErrors("exercise_ids")

	client.ActingAs(&manager).From(workoutPath(workout.ID)).
		Put(workoutExercisesPath(workout.ID), url.Values{"exercise_ids[]": {
			third.ID.String(), first.ID.String(), second.ID.String(), uuid.New().String(),
		}}).
		AssertRedirectBackWithErrors("exercise_ids")

	client.ActingAs(&manager).From(workoutPath(workout.ID)).
		Put(workoutExercisesPath(workout.ID), url.Values{"exercise_ids[]": {third.ID.String(), third.ID.String(), first.ID.String()}}).
		AssertRedirectBackWithErrors("exercise_ids")

	assertWorkoutOrder(t, client, &workout, want...)
}

func TestWorkoutReorderPreservesTargets(t *testing.T) {
	client := tests.New(t)
	client.Seed("access")

	manager := grantUser(client, access.WorkoutsView, access.WorkoutsUpdate)

	workout := client.Create(factories.Workout)
	first := client.Create(factories.Exercise, func(exercise *models.Exercise) { exercise.Name = "Bench Press" })
	second := client.Create(factories.Exercise, func(exercise *models.Exercise) { exercise.Name = "Plank" })

	sets := int64(4)
	reps := int64(12)
	if _, err := model.SyncWith(client.Context(), &workout, "exercises", map[uuid.UUID]db.Values{
		first.ID:  {"position": 0, "target_sets": sets, "target_reps": nil},
		second.ID: {"position": 1, "target_sets": nil, "target_reps": reps},
	}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&manager).From(workoutPath(workout.ID)).
		Put(workoutExercisesPath(workout.ID), url.Values{"exercise_ids[]": {second.ID.String(), first.ID.String()}}).
		AssertRedirect(workoutPath(workout.ID))

	loaded, err := model.Related[models.WorkoutExercise](&workout, "exercises").
		OrderBy("workout_exercise.position").
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded) != 2 {
		t.Fatalf("exercises %v, want two", loaded)
	}

	if loaded[0].ID != second.ID || loaded[0].Join.Position != 0 {
		t.Fatalf("first row %s at position %d, want the plank at 0", loaded[0].ID, loaded[0].Join.Position)
	}
	if loaded[0].Join.TargetSets != nil {
		t.Fatalf("target sets %v, want unset", *loaded[0].Join.TargetSets)
	}
	if loaded[0].Join.TargetReps == nil || *loaded[0].Join.TargetReps != reps {
		t.Fatalf("target reps %v, want %d", loaded[0].Join.TargetReps, reps)
	}

	if loaded[1].ID != first.ID || loaded[1].Join.Position != 1 {
		t.Fatalf("second row %s at position %d, want the bench press at 1", loaded[1].ID, loaded[1].Join.Position)
	}
	if loaded[1].Join.TargetReps != nil {
		t.Fatalf("target reps %v, want unset", *loaded[1].Join.TargetReps)
	}
	if loaded[1].Join.TargetSets == nil || *loaded[1].Join.TargetSets != sets {
		t.Fatalf("target sets %v, want %d", loaded[1].Join.TargetSets, sets)
	}
}

func TestDashboardGatesWorkoutsNavByPermission(t *testing.T) {
	client := tests.New(t)
	client.Seed("access")

	plain := client.Create(factories.User)
	client.ActingAs(&plain).Get("/dashboard").AssertSee(`"workouts.view":false`).AssertDontSee(`"workouts.view":true`)

	viewer := grantUser(client, access.WorkoutsView)
	client.ActingAs(&viewer).Get("/dashboard").AssertSee(`"workouts.view":true`)
}

func workoutValues(name string) url.Values {
	return url.Values{
		"name":               {name},
		"description":        {"A short description"},
		"category":           {"strength"},
		"difficulty":         {"intermediate"},
		"estimated_duration": {"45"},
		"notes":              {"Keep it tight"},
	}
}

func workoutPath(id uuid.UUID) string {
	return "/dashboard/workouts/" + id.String()
}

func workoutEditPath(id uuid.UUID) string {
	return workoutPath(id) + "/edit"
}

func workoutExercisesPath(id uuid.UUID) string {
	return workoutPath(id) + "/exercises"
}

func workoutExercisePath(workoutID, exerciseID uuid.UUID) string {
	return workoutExercisesPath(workoutID) + "/" + exerciseID.String()
}

func findWorkoutByName(t *testing.T, client *laraveltest.Client, name string) models.Workout {
	t.Helper()

	workout, err := model.Query[models.Workout]().Where("name", "=", name).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return workout
}

func syncWorkoutExercises(t *testing.T, client *laraveltest.Client, workout *models.Workout, exercises ...models.Exercise) {
	t.Helper()

	links := map[uuid.UUID]db.Values{}
	for i, exercise := range exercises {
		links[exercise.ID] = db.Values{"position": i}
	}

	if _, err := model.SyncWith(client.Context(), workout, "exercises", links); err != nil {
		t.Fatal(err)
	}
}

// assertWorkoutOrder reads the workout back in display order and fails unless
// the positions are exactly 0..n-1 in that order.
func assertWorkoutOrder(t *testing.T, client *laraveltest.Client, workout *models.Workout, want ...string) {
	t.Helper()

	exercises, err := model.Related[models.WorkoutExercise](workout, "exercises").
		OrderBy("workout_exercise.position").
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	names := make([]string, 0, len(exercises))
	for i, exercise := range exercises {
		if exercise.Join.Position != i {
			t.Fatalf("position %d of %q, want %d", exercise.Join.Position, exercise.Name, i)
		}
		names = append(names, exercise.Name)
	}

	if !equalStrings(names, want) {
		t.Fatalf("order %v, want %v", names, want)
	}
}

func workoutNames(props workoutIndexProps) []string {
	names := make([]string, 0, len(props.Data))
	for _, workout := range props.Data {
		names = append(names, workout.Name)
	}

	return names
}

func detailNames(props workoutDetailProps) []string {
	names := make([]string, 0, len(props.Exercises))
	for _, exercise := range props.Exercises {
		names = append(names, exercise.Name)
	}

	return names
}
