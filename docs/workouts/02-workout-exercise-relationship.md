# Module 02 — Workout-Exercise Relationship and Ordering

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

- **Module number:** 02
- **Module name:** Workout-Exercise Relationship and Ordering
- **Purpose:** Add the `workout_exercise` join table, the join-row model `WorkoutExercise`, and the ordered `Workout.Exercises` relation.
- **Dependencies:** Module `01`.
- **Expected result:** A workout links ordered, configured exercises. The join table enforces one exercise per workout. `go test ./...` passes.

## 1. Context

The framework's `belongs_to_many` relationship supports join rows with extra columns through a join-row model. A join-row element type embeds the related model and holds the join row in a field tagged `model:"join"`.

Inspect these files before starting:

- `models/exercise.go` (the `Equipment []Equipment model:"belongs_to_many"` relation and the `ExerciseEquipment` type)
- `models/workout.go` (created in module `01`)
- `database/migrations/0001_01_01_000009_create_equipment_exercise_table.go` (join-table migration pattern)

Framework reference: `go.laravel.com@v0.3.0/docs/model-relationships.md`, sections "Belongs to many", "Writing join-row columns", "Defining join-row models", and "Filtering and ordering by join-row columns".

## 2. Scope

Included:

- The `workout_exercise` table migration and registration.
- The `WorkoutExerciseJoin` and `WorkoutExercise` structs.
- The `Exercises` and `ExercisesCount` fields on `Workout`.
- Ordering by `workout_exercise.position`.

Excluded:

- The seeder (module `03`), resources (module `04`), handlers, routes, and API tests.

## 3. Technical Specification

### 3.1 `workout_exercise` table migration

```go
func createWorkoutExerciseTable(ctx context.Context) error {
	return schema.Create(ctx, "workout_exercise", func(table *schema.Blueprint) {
		table.ForeignUUID("workout_id").References("workouts", "id").CascadeOnDelete()
		table.ForeignUUID("exercise_id").References("exercises", "id").CascadeOnDelete()
		table.Integer("position").Default(0)
		table.Integer("target_sets").Nullable()
		table.Integer("target_reps").Nullable()
		table.Integer("target_duration").Nullable()
		table.Float("target_distance").Nullable()
		table.Float("target_weight").Nullable()
		table.Integer("rest_duration").Nullable()
		table.Text("notes").Nullable()
		table.Unique("workout_id", "exercise_id")
	})
}
```

Register it in `migrations.go` as:

```go
{Name: "0001_01_01_000012_create_workout_exercise_table", Run: createWorkoutExerciseTable},
```

No timestamps on the join table. The join struct declares no `CreatedAt`/`UpdatedAt`.

### 3.2 Join-row structs

Add to `models/workout.go`:

```go
// WorkoutExerciseJoin is a row of workout_exercise: one exercise's position
// and workout-specific configuration inside a workout.
type WorkoutExerciseJoin struct {
	Position       int      `json:"position"`
	TargetSets     *int64   `json:"target_sets"`
	TargetReps     *int64   `json:"target_reps"`
	TargetDuration *int64   `json:"target_duration"`
	TargetDistance *float64 `json:"target_distance"`
	TargetWeight   *float64 `json:"target_weight"`
	RestDuration   *int64   `json:"rest_duration"`
	Notes          *string  `json:"notes"`
}

// WorkoutExercise is one of a workout's exercises, with its join row.
type WorkoutExercise struct {
	Exercise
	Join WorkoutExerciseJoin `json:"join" model:"join"`
}
```

### 3.3 Relation fields on `Workout`

Add two fields to the `Workout` struct in `models/workout.go`:

```go
	Exercises      []WorkoutExercise `json:"exercises,omitzero" model:"belongs_to_many,table=workout_exercise"`
	ExercisesCount *int              `json:"exercises_count,omitzero" model:"count"`
```

### 3.4 Ordering

Read exercises in display order with:

```go
model.Related[models.WorkoutExercise](&workout, "exercises").
	OrderBy("workout_exercise.position")
```

Or, when eager loading inside a query:

```go
WithQuery("exercises", func(q *model.Builder[models.WorkoutExercise]) *model.Builder[models.WorkoutExercise] {
	return q.OrderBy("workout_exercise.position").With("equipment")
})
```

`With("equipment")` works because `WorkoutExercise` embeds `Exercise`, and the framework promotes `Exercise`'s `equipment` relationship onto the element type.

### 3.5 Writing join rows

Use `model.SyncWith` with a `map[uuid.UUID]db.Values`. Every entry must include all eight columns, using `nil` for unset targets so an update clears them:

```go
links := map[uuid.UUID]db.Values{}
for i, entry := range entries {
	links[entry.ExerciseID] = db.Values{
		"position":        i,
		"target_sets":     entry.TargetSets,
		"target_reps":     entry.TargetReps,
		"target_duration": entry.TargetDuration,
		"target_distance": entry.TargetDistance,
		"target_weight":   entry.TargetWeight,
		"rest_duration":   entry.RestDuration,
		"notes":           entry.Notes,
	}
}
_, err := model.SyncWith(ctx, &workout, "exercises", links)
```

`nil` pointer values bind as SQL `NULL`; non-nil pointers bind as their value.

## 4. Implementation Steps

### Step 1 — Add the join-table migration

- **Step number:** 1
- **Objective:** A migration that creates the `workout_exercise` table.
- **Action:** Create `database/migrations/0001_01_01_000012_create_workout_exercise_table.go` with the code from section 3.1.
- **Files:** Create `database/migrations/0001_01_01_000012_create_workout_exercise_table.go`. Inspect `database/migrations/0001_01_01_000009_create_equipment_exercise_table.go`.
- **Technical specification:** Exact schema from section 3.1.
- **Dependencies:** Module `01` complete.
- **Verification:** `go build ./...`
- **Completion condition:** Build succeeds.

### Step 2 — Register the migration

- **Step number:** 2
- **Objective:** The migration runs during `migrate` and in tests.
- **Action:** Append the entry from section 3.1 to `All` in `database/migrations/migrations.go`.
- **Files:** Modify `database/migrations/migrations.go`.
- **Technical specification:** Append after the `create_workouts_table` entry.
- **Dependencies:** Step 1.
- **Verification:** `go build ./...`
- **Completion condition:** Build succeeds.

### Step 3 — Add join-row structs

- **Step number:** 3
- **Objective:** `WorkoutExerciseJoin` and `WorkoutExercise` types exist.
- **Action:** Add the structs from section 3.2 to `models/workout.go`.
- **Files:** Modify `models/workout.go`.
- **Technical specification:** Exact structs and tags from section 3.2.
- **Dependencies:** Step 1.
- **Verification:** `go build ./...`
- **Completion condition:** Build succeeds.

### Step 4 — Add the relation fields

- **Step number:** 4
- **Objective:** `Workout` exposes `Exercises` and `ExercisesCount`.
- **Action:** Add the two fields from section 3.3 to the `Workout` struct.
- **Files:** Modify `models/workout.go`.
- **Technical specification:** Exact fields and tags from section 3.3.
- **Dependencies:** Step 3.
- **Verification:** `go build ./...`
- **Completion condition:** Build succeeds.

### Step 5 — Add relationship tests

- **Step number:** 5
- **Objective:** Tests that join rows persist with positions and targets, load in order, reject duplicates, and cascade on delete.
- **Action:** Add the tests from section 5 to `tests/feature/workouts_test.go`.
- **Files:** Modify `tests/feature/workouts_test.go`. Inspect `tests/feature/exercises_test.go` for `model.Attach` and `model.Related` usage.
- **Technical specification:** Tests from section 5.
- **Dependencies:** Steps 2, 3, 4.
- **Verification:** `go test ./tests/feature -run Workout`
- **Completion condition:** All relationship tests pass.

## 5. Tests

Add to `tests/feature/workouts_test.go`.

Helpers used: `client.Create(factories.Exercise)`, `model.SyncWith`, `model.Related[models.WorkoutExercise]`, `model.Find[models.Workout]`.

Test `TestWorkoutExerciseSyncWritesPositionsAndTargets`:

- Create a workout via `client.Create(factories.Workout)`.
- Create two exercises via `client.Create(factories.Exercise)`.
- Build a `map[uuid.UUID]db.Values` with positions `0` and `1`, plus a `target_sets` on the first and a `target_reps` on the second.
- Call `model.SyncWith(client.Context(), &workout, "exercises", links)`.
- Load ordered exercises via `model.Related[models.WorkoutExercise](&workout, "exercises").OrderBy("workout_exercise.position").Get(...)`.
- Assert two rows, correct order, correct `Join.Position`, and correct target values.

Test `TestWorkoutExerciseRejectsDuplicateExercise`:

- Create a workout and one exercise.
- Attach the exercise twice with `model.Attach`. The second attach returns a unique-violation error.
- Assert `client.AssertDatabaseCount("workout_exercise", 1)`.

Test `TestDeletingAWorkoutCascadesItsJoinRows`:

- Create a workout and one exercise; attach them.
- Delete the workout with `model.Delete`.
- Assert `client.AssertDatabaseCount("workout_exercise", 0)`.

Test `TestDeletingAnExerciseCascadesItsJoinRows`:

- Create a workout and one exercise; attach them.
- Delete the exercise with `model.Delete`.
- Assert `client.AssertDatabaseCount("workout_exercise", 0)`.

Expected result: join rows persist configuration and order, duplicates are rejected, and both cascade directions delete join rows.

## 6. Acceptance Criteria

- [ ] The `workout_exercise` table matches section 3.1 and is registered.
- [ ] `WorkoutExercise` and `WorkoutExerciseJoin` exist with the specified fields.
- [ ] `Workout.Exercises` uses `belongs_to_many,table=workout_exercise` and `Workout.ExercisesCount` uses `model:"count"`.
- [ ] Exercises load in `position` order.
- [ ] `go build ./...`, `go vet ./...`, and `go test ./...` pass.

## 7. Output

A workout can link ordered exercises with per-exercise targets, rest duration, and notes. Duplicate exercises are prevented by the unique index.

## 8. Next Module

`03-system-workout-seeding.md` and `04-workout-resources.md` depend on this module.
