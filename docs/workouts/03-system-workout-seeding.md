# Module 03 — System Workout Seeding

## Coding Model Execution Instructions

Read these instructions before starting.

1. Read this complete module document.
2. Inspect every source file this document references.
3. Follow the numbered implementation steps in order.
4. Complete each step before starting the next.
5. Follow the technical specifications exactly.
6. Preserve existing functionality.
7. Modify only the files this module requires.
8. Do not implement any future module.
9. Run the specified tests and commands.
10. Report any conflict between this plan and the actual source code.
11. Do not make undocumented architectural changes.
12. Report completion with the test results.

If a requirement is unclear, stop and report the issue. Do not guess.

## Module Information

- **Module number:** 03
- **Module name:** System Workout Seeding
- **Purpose:** Seed a small catalog of system workouts with ordered, configured exercises.
- **Dependencies:** Modules `01` and `02`.
- **Expected result:** Running the seeder creates system workouts with `user_id` `NULL` and their linked exercises. `go test ./...` passes.

## 1. Context

Seeders live in `database/seeders/` and are registered in `database/seeders/seeders.go`. The `exercises` seeder shows the pattern: an inline catalog, per-entry validation, and `model.FirstOrCreate`.

System workouts have no write API and no staff web UI, so the seeder is the only source of system workouts.

Inspect these files before starting:

- `database/seeders/exercises.go`
- `database/seeders/seeders.go`

## 2. Scope

Included:

- A `workouts` seeder with an inline catalog.
- Registration in `seeders.go` `All`.
- A call from the `database` seeder.
- A seeder test.

Excluded:

- Custom workout seeding.
- API resources, handlers, routes, and API tests.

## 3. Technical Specification

### 3.1 Catalog types

```go
type workoutExerciseSeed struct {
	Exercise       string   `json:"exercise"`
	TargetSets     *int64   `json:"target_sets"`
	TargetReps     *int64   `json:"target_reps"`
	TargetDuration *int64   `json:"target_duration"`
	TargetDistance *float64 `json:"target_distance"`
	TargetWeight   *float64 `json:"target_weight"`
	RestDuration   *int64   `json:"rest_duration"`
	Notes          *string  `json:"notes"`
}

type workoutSeed struct {
	Name              string                   `json:"name"`
	Description       *string                  `json:"description"`
	Category          *models.WorkoutCategory  `json:"category"`
	Difficulty        models.WorkoutDifficulty `json:"difficulty"`
	EstimatedDuration *int64                   `json:"estimated_duration"`
	Notes             *string                  `json:"notes"`
	Exercises         []workoutExerciseSeed    `json:"exercises"`
}
```

Add one generic helper:

```go
func ptr[T any](v T) *T { return &v }
```

### 3.2 Validation

```go
func (w workoutSeed) validate() error {
	if !slices.Contains(models.WorkoutDifficulties(), w.Difficulty) {
		return fmt.Errorf("workout %q has unknown difficulty %q", w.Name, w.Difficulty)
	}

	return nil
}
```

### 3.3 Catalog

Seed three system workouts. Exercise names must match the `exercises` seeder catalog. Use `ptr` for pointer values.

```go
var workoutCatalog = []workoutSeed{
	{
		Name:              "Full Body",
		Description:       ptr("A balanced full-body strength workout."),
		Category:          ptr(models.WorkoutCategoryStrength),
		Difficulty:        models.WorkoutDifficultyBeginner,
		EstimatedDuration: ptr(int64(45)),
		Exercises: []workoutExerciseSeed{
			{Exercise: "Bench Press", TargetSets: ptr(int64(3)), TargetReps: ptr(int64(10)), RestDuration: ptr(int64(90))},
			{Exercise: "Bodyweight Squat", TargetSets: ptr(int64(3)), TargetReps: ptr(int64(15)), RestDuration: ptr(int64(60))},
			{Exercise: "Plank", TargetDuration: ptr(int64(60)), RestDuration: ptr(int64(30))},
		},
	},
	{
		Name:              "Push Day",
		Category:          ptr(models.WorkoutCategoryStrength),
		Difficulty:        models.WorkoutDifficultyIntermediate,
		EstimatedDuration: ptr(int64(40)),
		Exercises: []workoutExerciseSeed{
			{Exercise: "Bench Press", TargetSets: ptr(int64(4)), TargetReps: ptr(int64(8)), TargetWeight: ptr(float64(60)), RestDuration: ptr(int64(120))},
			{Exercise: "Cable Fly", TargetSets: ptr(int64(3)), TargetReps: ptr(int64(12)), RestDuration: ptr(int64(60))},
		},
	},
	{
		Name:              "Leg Day",
		Category:          ptr(models.WorkoutCategoryStrength),
		Difficulty:        models.WorkoutDifficultyAdvanced,
		EstimatedDuration: ptr(int64(50)),
		Exercises: []workoutExerciseSeed{
			{Exercise: "Bodyweight Squat", TargetSets: ptr(int64(4)), TargetReps: ptr(int64(12)), RestDuration: ptr(int64(60))},
			{Exercise: "Leg Press", TargetSets: ptr(int64(3)), TargetReps: ptr(int64(10)), RestDuration: ptr(int64(120))},
			{Exercise: "Hamstring Stretch", TargetDuration: ptr(int64(30)), RestDuration: ptr(int64(15))},
		},
	},
}
```

### 3.4 Seeder function

```go
func seedWorkouts(ctx context.Context) error {
	if err := laravel.CallSeeder(ctx, "exercises"); err != nil {
		return err
	}

	for _, entry := range workoutCatalog {
		if err := entry.validate(); err != nil {
			return err
		}

		workout, err := model.Query[models.Workout]().
			WhereNull("user_id").
			Where("name", "=", entry.Name).
			First(ctx)
		if err != nil && !db.IsNotFound(err) {
			return err
		}
		if db.IsNotFound(err) {
			workout = models.Workout{
				Name:              entry.Name,
				Description:       entry.Description,
				Category:          entry.Category,
				Difficulty:        entry.Difficulty,
				EstimatedDuration: entry.EstimatedDuration,
				Notes:             entry.Notes,
			}
			if err := model.Create(ctx, &workout); err != nil {
				return err
			}
		}

		links := map[uuid.UUID]db.Values{}
		for i, exercise := range entry.Exercises {
			id, err := exerciseIDByName(ctx, exercise.Exercise)
			if err != nil {
				return err
			}
			links[id] = db.Values{
				"position":        i,
				"target_sets":     exercise.TargetSets,
				"target_reps":     exercise.TargetReps,
				"target_duration": exercise.TargetDuration,
				"target_distance": exercise.TargetDistance,
				"target_weight":   exercise.TargetWeight,
				"rest_duration":   exercise.RestDuration,
				"notes":           exercise.Notes,
			}
		}

		if _, err := model.SyncWith(ctx, &workout, "exercises", links); err != nil {
			return err
		}
	}

	return nil
}

func exerciseIDByName(ctx context.Context, name string) (uuid.UUID, error) {
	exercise, err := model.Query[models.Exercise]().Where("name", "=", name).First(ctx)
	if err != nil {
		return uuid.Nil(), fmt.Errorf("workouts: unknown exercise %q: %w", name, err)
	}

	return exercise.ID, nil
}
```

Imports for `database/seeders/workouts.go`: `context`, `fmt`, `slices`, `uuid`, `laravel "go.laravel.com"`, `go.laravel.com/db`, `go.laravel.com/model`, `app/models`.

### 3.5 Registration

Add to `All` in `seeders.go`:

```go
{Name: "workouts", Run: seedWorkouts, WithoutEvents: true},
```

Add to the `database` function after the `exercises` call:

```go
if err := laravel.CallSeeder(ctx, "workouts"); err != nil {
	return err
}
```

## 4. Implementation Steps

### Step 1 — Create the seeder file

- **Step number:** 1
- **Objective:** A `workouts` seeder with the catalog and `seedWorkouts`.
- **Action:** Create `database/seeders/workouts.go` with the code from sections 3.1 through 3.4.
- **Files:** Create `database/seeders/workouts.go`. Inspect `database/seeders/exercises.go`.
- **Technical specification:** Exact code from sections 3.1 through 3.4.
- **Dependencies:** Modules `01` and `02` complete.
- **Verification:** `go build ./...`
- **Completion condition:** Build succeeds.

### Step 2 — Register the seeder

- **Step number:** 2
- **Objective:** The `workouts` seeder is runnable and runs as part of `database`.
- **Action:** Apply section 3.5 to `database/seeders/seeders.go`.
- **Files:** Modify `database/seeders/seeders.go`.
- **Technical specification:** Exact registration from section 3.5.
- **Dependencies:** Step 1.
- **Verification:** `go build ./...`
- **Completion condition:** Build succeeds.

### Step 3 — Add the seeder test

- **Step number:** 3
- **Objective:** A test that the seeder creates system workouts with linked exercises.
- **Action:** Add the test from section 5 to `tests/feature/workouts_test.go`.
- **Files:** Modify `tests/feature/workouts_test.go`. Inspect `tests/feature/equipment_test.go` (`TestEquipmentSeederImportsTheJSONCatalog`) for the seeder-test convention.
- **Technical specification:** Test from section 5.
- **Dependencies:** Step 2.
- **Verification:** `go test ./tests/feature -run WorkoutSeeder`
- **Completion condition:** The test passes.

## 5. Tests

Add to `tests/feature/workouts_test.go`.

Test `TestWorkoutSeederCreatesSystemWorkouts`:

- Create a fresh client with `tests.New(t)`.
- Run `client.Seed("workouts")`.
- Assert `client.AssertDatabaseCount("workouts", 3)`.
- Assert every workout has `user_id` `NULL` by loading them with `model.Query[models.Workout]().OrderBy("name").Get(...)` and checking `IsSystem()`.
- Load the "Full Body" workout's exercises and assert there are three, in the catalog order.

Expected result: three system workouts exist, each system-owned, with their exercises linked in order.

## 6. Acceptance Criteria

- [ ] `database/seeders/workouts.go` seeds three system workouts.
- [ ] The seeder is registered in `All` and called from `database`.
- [ ] Seeded workouts have `user_id` `NULL`.
- [ ] Seeded workouts link exercises in the catalog order with the specified targets.
- [ ] `go build ./...`, `go vet ./...`, and `go test ./...` pass.

## 7. Output

The application ships three system workouts that the public API can list and show.

## 8. Next Module

`04-workout-resources.md` depends on modules `01` and `02`. This module has no direct dependents but feeds data to `05`.
