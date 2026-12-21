# Module 04 — Workout Resources and Derived Metadata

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

- **Module number:** 04
- **Module name:** Workout Resources and Derived Metadata
- **Purpose:** Define `WorkoutResource` and `WorkoutExerciseResource` with derived `exercise_count` and `required_equipment`.
- **Dependencies:** Modules `01` and `02`.
- **Expected result:** A workout serializes to the documented API shape with derived fields. `go test ./...` passes.

## 1. Context

`models/exercise.go` defines `ExerciseResource` and `NewExerciseResource`, and the `ExerciseEquipment` trimmed-equipment type. Follow that pattern.

`exercise_count` comes from `WithCount("exercises")`, which fills `Workout.ExercisesCount`. `required_equipment` is the union of equipment across linked exercises, computed only when exercises are loaded.

Inspect these files before starting:

- `models/exercise.go` (`ExerciseResource`, `NewExerciseResource`, `ExerciseEquipment`, `equipmentLinks`)
- `models/workout.go` (from modules `01` and `02`)

## 2. Scope

Included:

- `WorkoutExerciseResource` and its constructor.
- `WorkoutResource` and its constructor.
- `required_equipment` derivation.

Excluded:

- Handlers, routes, seeders, and API tests (modules `05` onward).

## 3. Technical Specification

### 3.1 `WorkoutExerciseResource`

Flatten the exercise resource plus the join-row columns.

```go
type WorkoutExerciseResource struct {
	ExerciseResource
	Position       int      `json:"position"`
	TargetSets     *int64   `json:"target_sets"`
	TargetReps     *int64   `json:"target_reps"`
	TargetDuration *int64   `json:"target_duration"`
	TargetDistance *float64 `json:"target_distance"`
	TargetWeight   *float64 `json:"target_weight"`
	RestDuration   *int64   `json:"rest_duration"`
	Notes          *string  `json:"notes"`
}

func NewWorkoutExerciseResource(item WorkoutExercise) WorkoutExerciseResource {
	return WorkoutExerciseResource{
		ExerciseResource: NewExerciseResource(item.Exercise),
		Position:         item.Join.Position,
		TargetSets:       item.Join.TargetSets,
		TargetReps:       item.Join.TargetReps,
		TargetDuration:   item.Join.TargetDuration,
		TargetDistance:   item.Join.TargetDistance,
		TargetWeight:     item.Join.TargetWeight,
		RestDuration:     item.Join.RestDuration,
		Notes:            item.Join.Notes,
	}
}
```

### 3.2 `WorkoutResource`

```go
type WorkoutResource struct {
	UUID              uuid.UUID                 `json:"uuid"`
	IsCustom          bool                      `json:"is_custom"`
	Name              string                    `json:"name"`
	Description       *string                   `json:"description"`
	Category          *string                   `json:"category"`
	Difficulty        WorkoutDifficulty         `json:"difficulty"`
	EstimatedDuration *int64                    `json:"estimated_duration"`
	Notes             *string                   `json:"notes"`
	ExerciseCount     *int                      `json:"exercise_count,omitzero"`
	RequiredEquipment []ExerciseEquipment       `json:"required_equipment,omitzero"`
	Exercises         []WorkoutExerciseResource `json:"exercises,omitzero"`
	CreatedAt         time.Time                 `json:"created_at"`
	UpdatedAt         time.Time                 `json:"updated_at"`
}

func NewWorkoutResource(workout Workout) WorkoutResource {
	res := WorkoutResource{
		UUID:              workout.ID,
		IsCustom:          workout.IsCustom(),
		Name:              workout.Name,
		Description:       workout.Description,
		Category:          workout.Category,
		Difficulty:        workout.Difficulty,
		EstimatedDuration: workout.EstimatedDuration,
		Notes:             workout.Notes,
		CreatedAt:         workout.CreatedAt,
		UpdatedAt:         workout.UpdatedAt,
	}

	if workout.ExercisesCount != nil {
		res.ExerciseCount = workout.ExercisesCount
	}

	if workout.Exercises != nil {
		res.Exercises = workoutExerciseResources(workout.Exercises)
		res.RequiredEquipment = requiredEquipment(workout.Exercises)
	}

	return res
}

func workoutExerciseResources(items []WorkoutExercise) []WorkoutExerciseResource {
	out := make([]WorkoutExerciseResource, len(items))
	for i, item := range items {
		out[i] = NewWorkoutExerciseResource(item)
	}

	return out
}

func requiredEquipment(items []WorkoutExercise) []ExerciseEquipment {
	seen := map[int64]ExerciseEquipment{}
	for _, item := range items {
		for _, equipment := range item.Equipment {
			seen[equipment.ID] = ExerciseEquipment{ID: equipment.ID, Name: equipment.Name}
		}
	}

	out := make([]ExerciseEquipment, 0, len(seen))
	for _, equipment := range seen {
		out = append(out, equipment)
	}

	slices.SortFunc(out, func(a, b ExerciseEquipment) int {
		return cmp.Compare(a.ID, b.ID)
	})

	return out
}
```

New imports for `models/workout.go`: `cmp`, `slices`, and `time` (already imported in module `01`).

### 3.3 Serialization rules

- `exercise_count` is present when `WithCount("exercises")` ran; omitted otherwise.
- `exercises` and `required_equipment` are present only when exercises were loaded (`workout.Exercises != nil`). When loaded but empty, they encode as `[]`.
- `omitzero` omits nil fields, so list responses (no exercises loaded) omit `exercises` and `required_equipment`.

## 4. Implementation Steps

### Step 1 — Add the resources

- **Step number:** 1
- **Objective:** `WorkoutExerciseResource`, `WorkoutResource`, and their constructors exist.
- **Action:** Add the code from sections 3.1 and 3.2 to `models/workout.go`.
- **Files:** Modify `models/workout.go`.
- **Technical specification:** Exact code from sections 3.1 and 3.2.
- **Dependencies:** Modules `01` and `02` complete.
- **Verification:** `go build ./...`
- **Completion condition:** Build succeeds.

### Step 2 — Add a resource test

- **Step number:** 2
- **Objective:** A test that the resource exposes derived `exercise_count` and `required_equipment`.
- **Action:** Add the test from section 5 to `tests/feature/workouts_test.go`.
- **Files:** Modify `tests/feature/workouts_test.go`.
- **Technical specification:** Test from section 5.
- **Dependencies:** Step 1.
- **Verification:** `go test ./tests/feature -run WorkoutResource`
- **Completion condition:** The test passes.

## 5. Tests

Add to `tests/feature/workouts_test.go`.

Test `TestWorkoutResourceIncludesDerivedFields`:

- Create a workout, two exercises, and one equipment item.
- Attach the equipment to the first exercise via `model.Attach`.
- Link both exercises to the workout with `SyncWith` (positions `0` and `1`).
- Load the workout with `WithCount("exercises")` and `WithQuery("exercises", ...).With("equipment")`.
- Build the resource with `NewWorkoutResource`.
- Assert `ExerciseCount` equals 2.
- Assert `RequiredEquipment` contains exactly one entry with the equipment's ID and name.
- Assert `Exercises` has two entries in position order, and the first exercise's `equipment` array has the equipment.

Expected result: the resource carries `exercise_count`, `required_equipment`, and ordered `exercises`.

## 6. Acceptance Criteria

- [ ] `WorkoutExerciseResource` flattens the exercise resource and join-row fields.
- [ ] `WorkoutResource` exposes `uuid`, `is_custom`, and all workout fields.
- [ ] `exercise_count`, `required_equipment`, and `exercises` follow the `omitzero` rules in section 3.3.
- [ ] `required_equipment` is sorted by equipment ID ascending.
- [ ] `go build ./...`, `go vet ./...`, and `go test ./...` pass.

## 7. Output

The workout resource shape is defined and reusable by the system and custom API modules.

## 8. Next Module

`05-system-workout-api.md`, `06-custom-workout-creation.md`, `07-custom-workout-retrieval.md`, `08-custom-workout-update.md`, and `09-custom-workout-deletion.md` depend on this module.
