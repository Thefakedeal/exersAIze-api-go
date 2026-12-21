# Module 01 — Workout Foundation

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

- **Module number:** 01
- **Module name:** Workout Foundation
- **Purpose:** Create the `Workout` model, the `WorkoutDifficulty` and `WorkoutCategory` enums, the `workouts` table, the `Workout` factory, and the `User.Workouts` relation.
- **Dependencies:** None.
- **Expected result:** The `workouts` table exists. The `Workout` model compiles and persists rows. `go test ./...` passes.

## 1. Context

The application uses Laravel for Go (`go.laravel.com v0.3.0`). Models live in `models/`. Migrations live in `database/migrations/` and are registered in `database/migrations/migrations.go`. Factories live in `database/factories/`.

The existing `Exercise` model (`models/exercise.go`) shows the conventions to follow:

- `ID uuid.UUID` primary key, auto-generated as a time-ordered v7 UUID when zero.
- `UserID *int64` for nullable ownership; `IsSystem()` and `IsCustom()` methods.
- Named string enums with a `Label()` method.

Inspect these files before starting:

- `models/exercise.go`
- `models/user.go`
- `database/migrations/0001_01_01_000008_create_exercises_table.go`
- `database/migrations/0001_01_01_000010_add_user_id_to_exercises_table.go`
- `database/migrations/migrations.go`
- `database/factories/exercise.go`
- `database/factories/user.go`

## 2. Scope

Included:

- The `Workout` model with scalar fields (no exercise relation yet).
- The `WorkoutDifficulty` enum.
- The `workouts` table migration and its registration.
- The `Workout` factory.
- The `User.Workouts` relation.

Excluded:

- The `workout_exercise` join table and relation (module `02`).
- API resources, handlers, routes, seeders, and API tests.

## 3. Technical Specification

### 3.1 Enums

`WorkoutDifficulty` — values: `beginner`, `intermediate`, `advanced`.

```go
type WorkoutDifficulty string

const (
	WorkoutDifficultyBeginner     WorkoutDifficulty = "beginner"
	WorkoutDifficultyIntermediate WorkoutDifficulty = "intermediate"
	WorkoutDifficultyAdvanced     WorkoutDifficulty = "advanced"
)

func WorkoutDifficulties() []WorkoutDifficulty {
	return []WorkoutDifficulty{WorkoutDifficultyBeginner, WorkoutDifficultyIntermediate, WorkoutDifficultyAdvanced}
}

func (d WorkoutDifficulty) Label() string { return label(string(d)) }
```

`WorkoutCategory` — values: `strength`, `hypertrophy`, `endurance`, `power`, `cardio`, `mobility`, `flexibility`, `functional_fitness`, `rehabilitation`, `conditioning`, `sport_specific`, `mixed`. Stored snake_case, so `Label()` renders `Functional Fitness` and `Sport Specific`.

```go
type WorkoutCategory string

const (
	WorkoutCategoryStrength          WorkoutCategory = "strength"
	WorkoutCategoryHypertrophy       WorkoutCategory = "hypertrophy"
	WorkoutCategoryEndurance         WorkoutCategory = "endurance"
	WorkoutCategoryPower             WorkoutCategory = "power"
	WorkoutCategoryCardio            WorkoutCategory = "cardio"
	WorkoutCategoryMobility          WorkoutCategory = "mobility"
	WorkoutCategoryFlexibility       WorkoutCategory = "flexibility"
	WorkoutCategoryFunctionalFitness WorkoutCategory = "functional_fitness"
	WorkoutCategoryRehabilitation    WorkoutCategory = "rehabilitation"
	WorkoutCategoryConditioning      WorkoutCategory = "conditioning"
	WorkoutCategorySportSpecific     WorkoutCategory = "sport_specific"
	WorkoutCategoryMixed             WorkoutCategory = "mixed"
)

func WorkoutCategories() []WorkoutCategory {
	return []WorkoutCategory{
		WorkoutCategoryStrength, WorkoutCategoryHypertrophy, WorkoutCategoryEndurance,
		WorkoutCategoryPower, WorkoutCategoryCardio, WorkoutCategoryMobility,
		WorkoutCategoryFlexibility, WorkoutCategoryFunctionalFitness, WorkoutCategoryRehabilitation,
		WorkoutCategoryConditioning, WorkoutCategorySportSpecific, WorkoutCategoryMixed,
	}
}

func (c WorkoutCategory) Label() string { return label(string(c)) }
```

`label` is the unexported helper already defined in `models/exercise.go`. It is in the same package, so it is callable from `workout.go`.

### 3.2 `Workout` model

```go
type Workout struct {
	ID                uuid.UUID         `json:"id"`
	UserID            *int64            `json:"user_id"`
	Name              string            `json:"name"`
	Description       *string           `json:"description"`
	Category          *WorkoutCategory  `json:"category"`
	Difficulty        WorkoutDifficulty `json:"difficulty"`
	EstimatedDuration *int64            `json:"estimated_duration"`
	Notes             *string           `json:"notes"`
	CreatedAt         time.Time         `json:"created_at"`
	UpdatedAt         time.Time         `json:"updated_at"`
}

func (w Workout) IsSystem() bool { return w.UserID == nil }

func (w Workout) IsCustom() bool { return w.UserID != nil }
```

Imports for `models/workout.go`: `time` and `uuid`.

### 3.3 `workouts` table migration

```go
func createWorkoutsTable(ctx context.Context) error {
	return schema.Create(ctx, "workouts", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignID("user_id").Nullable().Constrained().CascadeOnDelete()
		table.String("name")
		table.Text("description").Nullable()
		table.String("category").Nullable()
		table.String("difficulty")
		table.Integer("estimated_duration").Nullable()
		table.Text("notes").Nullable()
		table.Unique("user_id", "name")
		table.Timestamps()
	})
}
```

Register it in `migrations.go` as:

```go
{Name: "0001_01_01_000011_create_workouts_table", Run: createWorkoutsTable},
```

### 3.4 `Workout` factory

```go
var Workout = factory.New(func(fake *factory.Faker) models.Workout {
	return models.Workout{
		Name:       fake.Unique().Word() + " " + fake.Word(),
		Difficulty: models.WorkoutDifficultyIntermediate,
	}
})

func CustomWorkout(user *models.User) func(*factory.Faker, *models.Workout) {
	return func(_ *factory.Faker, workout *models.Workout) {
		workout.UserID = &user.ID
	}
}
```

Imports for `database/factories/workout.go`: `app/models` and `go.laravel.com/factory`.

The default factory state is a system workout (`UserID` nil). `CustomWorkout` marks a workout as owned by a user.

### 3.5 `User.Workouts` relation

Add one field to `models.User`:

```go
Workouts []Workout `json:"workouts,omitzero" model:"has_many"`
```

## 4. Implementation Steps

### Step 1 — Create the model file

- **Step number:** 1
- **Objective:** A new `models/workout.go` file with the `Workout` model and the `WorkoutDifficulty` enum.
- **Action:** Create `models/workout.go` with the code from sections 3.1 and 3.2.
- **Files:** Create `models/workout.go`. Inspect `models/exercise.go`.
- **Technical specification:** Exact types and methods from sections 3.1 and 3.2.
- **Dependencies:** None.
- **Verification:** `go build ./...`
- **Completion condition:** Build succeeds. `go doc app/models.Workout` lists `IsSystem`, `IsCustom`, and the difficulty and category constants.

### Step 2 — Add the migration

- **Step number:** 2
- **Objective:** A migration that creates the `workouts` table.
- **Action:** Create `database/migrations/0001_01_01_000011_create_workouts_table.go` with the code from section 3.3.
- **Files:** Create `database/migrations/0001_01_01_000011_create_workouts_table.go`. Inspect `database/migrations/0001_01_01_000008_create_exercises_table.go` and `0001_01_01_000010_add_user_id_to_exercises_table.go`.
- **Technical specification:** Exact schema from section 3.3.
- **Dependencies:** Step 1.
- **Verification:** `go build ./...`
- **Completion condition:** Build succeeds.

### Step 3 — Register the migration

- **Step number:** 3
- **Objective:** The migration runs during `migrate` and in tests.
- **Action:** Add the entry from section 3.3 to the `All` slice in `database/migrations/migrations.go`.
- **Files:** Modify `database/migrations/migrations.go`.
- **Technical specification:** Append the entry after the `add_user_id_to_exercises_table` entry.
- **Dependencies:** Step 2.
- **Verification:** `go build ./...`
- **Completion condition:** Build succeeds.

### Step 4 — Add the factory

- **Step number:** 4
- **Objective:** A `Workout` factory for tests.
- **Action:** Create `database/factories/workout.go` with the code from section 3.4.
- **Files:** Create `database/factories/workout.go`. Inspect `database/factories/exercise.go`.
- **Technical specification:** Exact factory from section 3.4.
- **Dependencies:** Step 1.
- **Verification:** `go build ./...`
- **Completion condition:** Build succeeds.

### Step 5 — Add `User.Workouts`

- **Step number:** 5
- **Objective:** The `User` model exposes a `Workouts` relation for ownership scoping.
- **Action:** Add the field from section 3.5 to `models.User`.
- **Files:** Modify `models/user.go`.
- **Technical specification:** Exact field and tag from section 3.5.
- **Dependencies:** Step 1.
- **Verification:** `go build ./...`
- **Completion condition:** Build succeeds.

### Step 6 — Add the model test

- **Step number:** 6
- **Objective:** A test that a system workout and a custom workout persist and classify correctly.
- **Action:** Create `tests/feature/workouts_test.go` with the test in section 5.
- **Files:** Create `tests/feature/workouts_test.go`. Inspect `tests/feature/exercises_test.go` for helper conventions.
- **Technical specification:** Test from section 5.
- **Dependencies:** Steps 2, 3, 4, 5.
- **Verification:** `go test ./tests/feature -run Workout`
- **Completion condition:** The test passes.

## 5. Tests

File: `tests/feature/workouts_test.go` (package `feature_test`).

Test `TestWorkoutModelClassifiesSystemAndCustom`:

- Create a system workout via `client.Create(factories.Workout)`. Assert `IsSystem()` is `true` and `IsCustom()` is `false`.
- Create a user via `client.Create(factories.User)`.
- Create a custom workout via `client.Create(factories.Workout.State(factories.CustomWorkout(&user)))`. Assert `IsCustom()` is `true` and `IsSystem()` is `false`, and `UserID` points to the user's ID.
- Assert the difficulty default is `WorkoutDifficultyIntermediate`.

Test `TestWorkoutCategoryVocabulary`:

- Assert `WorkoutCategories()` returns the twelve values in the documented order.
- Assert `WorkoutCategoryFunctionalFitness.Label()` is `Functional Fitness` and `WorkoutCategorySportSpecific.Label()` is `Sport Specific`.

Test `TestWorkoutCategoryPersistsAsANullableEnum`:

- Create a workout with `Category` set to `WorkoutCategoryHypertrophy`, reload it, and assert the value round-trips.
- Create a workout with no category, reload it, and assert `Category` stays `nil`.

Expected result: the two workouts classify correctly, the difficulty enum round-trips, and category persists as a nullable enum.

## 6. Acceptance Criteria

- [ ] `models/workout.go` exists with `Workout`, `WorkoutDifficulty`, `WorkoutDifficulties()`, `WorkoutCategory`, `WorkoutCategories()`, `IsSystem()`, `IsCustom()`.
- [ ] `Category` is a nullable `*WorkoutCategory` limited to the twelve documented values.
- [ ] The `workouts` migration creates the columns in section 3.3 and is registered in `migrations.go`.
- [ ] `database/factories/workout.go` defines `Workout` and `CustomWorkout`.
- [ ] `models.User` has the `Workouts` relation.
- [ ] `go build ./...`, `go vet ./...`, and `go test ./...` pass.

## 7. Output

The `Workout` model and `workouts` table exist. The model persists rows, classifies system vs custom workouts, and carries a nullable `WorkoutCategory`. No exercise relation exists yet.

## 8. Next Module

`02-workout-exercise-relationship.md` depends on this module.
