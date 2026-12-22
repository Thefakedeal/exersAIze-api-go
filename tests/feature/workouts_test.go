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

func TestWorkoutResourceIncludesDerivedFields(t *testing.T) {
	client := tests.New(t)

	workout := client.Create(factories.Workout)
	first := client.Create(factories.Exercise, func(exercise *models.Exercise) {
		exercise.Name = "Bench Press"
		exercise.PrimaryMuscle = models.MuscleChest
		secondary := db.NewJSON([]string{"triceps", "shoulders"})
		exercise.SecondaryMuscles = &secondary
	})
	second := client.Create(factories.Exercise, func(exercise *models.Exercise) {
		exercise.Name = "Plank"
		exercise.PrimaryMuscle = models.MuscleAbs
	})
	barbell := newEquipment(t, client, "Olympic Barbell")

	if err := model.Attach(client.Context(), &first, "equipment", barbell.ID); err != nil {
		t.Fatal(err)
	}

	links := map[uuid.UUID]db.Values{
		first.ID: {
			"position":      0,
			"target_sets":   nil,
			"target_reps":   nil,
			"rest_duration": nil,
			"notes":         nil,
		},
		second.ID: {
			"position":      1,
			"target_sets":   nil,
			"target_reps":   nil,
			"rest_duration": nil,
			"notes":         nil,
		},
	}
	if _, err := model.SyncWith(client.Context(), &workout, "exercises", links); err != nil {
		t.Fatal(err)
	}

	loaded, err := model.Query[models.Workout]().
		Where("id", "=", workout.ID).
		WithCount("exercises").
		WithQuery("exercises", func(q *model.Builder[models.WorkoutExercise]) *model.Builder[models.WorkoutExercise] {
			return q.OrderBy("workout_exercise.position").With("equipment")
		}).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	res := models.NewWorkoutResource(loaded)

	if res.ExerciseCount == nil || *res.ExerciseCount != 2 {
		t.Fatalf("exercise count %v, want 2", res.ExerciseCount)
	}
	if len(res.RequiredEquipment) != 1 {
		t.Fatalf("required equipment %v, want exactly the barbell", res.RequiredEquipment)
	}
	if res.RequiredEquipment[0].ID != barbell.ID || res.RequiredEquipment[0].Name != barbell.Name {
		t.Fatalf("required equipment %+v, want %d %q", res.RequiredEquipment[0], barbell.ID, barbell.Name)
	}
	wantMuscles := []models.Muscle{models.MuscleAbs, models.MuscleChest, models.MuscleShoulders, models.MuscleTriceps}
	if len(res.MusclesWorked) != len(wantMuscles) {
		t.Fatalf("muscles worked %v, want %v", res.MusclesWorked, wantMuscles)
	}
	for i, muscle := range wantMuscles {
		if res.MusclesWorked[i] != muscle {
			t.Fatalf("muscles_worked[%d] %q, want %q", i, res.MusclesWorked[i], muscle)
		}
	}
	if len(res.Exercises) != 2 {
		t.Fatalf("exercises %d, want two", len(res.Exercises))
	}
	if res.Exercises[0].Position != 0 || res.Exercises[1].Position != 1 {
		t.Fatalf("positions %d and %d, want 0 and 1", res.Exercises[0].Position, res.Exercises[1].Position)
	}
	if res.Exercises[0].UUID != first.ID || res.Exercises[1].UUID != second.ID {
		t.Fatalf("order %s and %s, want the first then the second exercise", res.Exercises[0].UUID, res.Exercises[1].UUID)
	}
	if len(res.Exercises[0].Equipment) != 1 {
		t.Fatalf("first exercise equipment %v, want the barbell", res.Exercises[0].Equipment)
	}
	if res.Exercises[0].Equipment[0].ID != barbell.ID || res.Exercises[0].Equipment[0].Name != barbell.Name {
		t.Fatalf("first exercise equipment %+v, want %d %q", res.Exercises[0].Equipment[0], barbell.ID, barbell.Name)
	}
}

func TestWorkoutSeederCreatesSystemWorkouts(t *testing.T) {
	client := tests.New(t)
	client.Seed("workouts")

	client.AssertDatabaseCount("workouts", 3)

	workouts, err := model.Query[models.Workout]().OrderBy("name").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, workout := range workouts {
		if !workout.IsSystem() {
			t.Fatalf("%q is not a system workout", workout.Name)
		}
	}

	var fullBody models.Workout
	for _, workout := range workouts {
		if workout.Name == "Full Body" {
			fullBody = workout
		}
	}
	if fullBody.ID == uuid.Nil() {
		t.Fatal("Full Body workout was not seeded")
	}

	exercises, err := model.Related[models.WorkoutExercise](&fullBody, "exercises").
		OrderBy("workout_exercise.position").
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	want := []string{"Bench Press", "Bodyweight Squat", "Plank"}
	if len(exercises) != len(want) {
		t.Fatalf("exercises %d, want %d", len(exercises), len(want))
	}
	for i := range want {
		if exercises[i].Name != want[i] {
			t.Fatalf("exercise %d is %q, want %q", i, exercises[i].Name, want[i])
		}
	}
}

// A custom exercise shadowing a catalog name keeps the exercises seeder from
// creating the system row, so the workouts seeder has to create it itself.
func TestWorkoutSeederCreatesMissingSystemExercises(t *testing.T) {
	client := tests.New(t)

	user := client.Create(factories.User)
	client.Create(factories.Exercise.State(factories.Custom(&user)), func(exercise *models.Exercise) {
		exercise.Name = "Plank"
	})

	client.Seed("exercises")
	if _, err := model.Query[models.Exercise]().
		Where("name", "=", "Plank").
		WhereNull("user_id").
		First(client.Context()); !db.IsNotFound(err) {
		t.Fatalf("exercises seeder: system plank lookup error %v, want not found", err)
	}

	client.Seed("workouts")

	plank, err := model.Query[models.Exercise]().
		Where("name", "=", "Plank").
		WhereNull("user_id").
		First(client.Context())
	if err != nil {
		t.Fatalf("system plank: %v", err)
	}
	if !plank.IsSystem() {
		t.Fatal("created plank is not a system exercise")
	}
	if plank.ExerciseType != models.ExerciseTypeBodyweight || plank.Category != models.ExerciseCategoryStrength ||
		plank.Difficulty != models.DifficultyMedium || plank.PrimaryMuscle != models.MuscleChest {
		t.Fatalf("defaults: type %q, category %q, difficulty %q, muscle %q",
			plank.ExerciseType, plank.Category, plank.Difficulty, plank.PrimaryMuscle)
	}
	if len(plank.TrackOptions.V) != 1 || plank.TrackOptions.V[0] != string(models.TrackOptionReps) {
		t.Fatalf("track options %v, want [reps]", plank.TrackOptions.V)
	}

	fullBody, err := model.Query[models.Workout]().
		Where("name", "=", "Full Body").
		WhereNull("user_id").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	exercises, err := model.Related[models.WorkoutExercise](&fullBody, "exercises").
		OrderBy("workout_exercise.position").
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, exercise := range exercises {
		if !exercise.IsSystem() {
			t.Fatalf("%q linked into a system workout is not a system exercise", exercise.Name)
		}
	}
	if exercises[2].ID != plank.ID {
		t.Fatalf("linked plank %s, want the created system row %s", exercises[2].ID, plank.ID)
	}
}
