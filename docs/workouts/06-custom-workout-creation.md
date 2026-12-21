# Module 06 — Custom Workout Creation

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

- **Module number:** 06
- **Module name:** Custom Workout Creation
- **Purpose:** Create a custom workout owned by the authenticated user, with ordered, configured exercises.
- **Dependencies:** Module `04`.
- **Expected result:** `POST /api/custom-workouts` creates an owned workout and returns it with ordered exercises. `go test ./...` passes.

## 1. Context

`handlers/customexercises/customexercises.go` is the reference for authenticated, owner-scoped CRUD: request structs, `fieldRules`, `r.ValidateInto`, `rule.Unique(...).Where(...)`, `db.Transaction`, `db.IsUniqueViolation`, and the `owned` helper.

This module creates the `customworkouts` package and the shared helpers that modules `07`, `08`, and `09` reuse.

Inspect these files before starting:

- `handlers/customexercises/customexercises.go`
- `routes/api.go`
- `models/workout.go` (from modules `01`, `02`, and `04`)

## 2. Scope

Included:

- The `customworkouts` package with `NewWorkout`, `NewWorkoutExercise`, `Store`, and the shared helpers `owned`, `exerciseLinks`, `exerciseErrors`, and `loadWorkout`.
- The route `POST /api/custom-workouts`.

Excluded:

- Index, show, update, and delete handlers (modules `07` through `09`).

## 3. Technical Specification

### 3.1 Request structs

```go
type NewWorkout struct {
	Name              string                  `json:"name"`
	Description       *string                 `json:"description"`
	Category          *models.WorkoutCategory `json:"category"`
	Difficulty        string                  `json:"difficulty"`
	EstimatedDuration *int64                  `json:"estimated_duration"`
	Notes             *string                 `json:"notes"`
	Exercises         []NewWorkoutExercise    `json:"exercises"`
}

func (f *NewWorkout) fieldRules(nameRule validation.Rule) []validation.FieldRules {
	return []validation.FieldRules{
		rule.Field(&f.Name, rule.Required, rule.Max(255), nameRule),
		rule.Field(&f.Description, rule.Max(1000)),
		rule.Field(&f.Category, rule.In(models.WorkoutCategories()...)),
		rule.Field(&f.Difficulty, rule.Required, rule.In(models.WorkoutDifficulties()...)),
		rule.Field(&f.EstimatedDuration, rule.Min(0)),
		rule.Field(&f.Notes, rule.Max(5000)),
		rule.Field(&f.Exercises, rule.Max(100)),
	}
}

type NewWorkoutExercise struct {
	ExerciseID     uuid.UUID `json:"exercise_id"`
	TargetSets     *int64    `json:"target_sets"`
	TargetReps     *int64    `json:"target_reps"`
	TargetDuration *int64    `json:"target_duration"`
	TargetDistance *float64  `json:"target_distance"`
	TargetWeight   *float64  `json:"target_weight"`
	RestDuration   *int64    `json:"rest_duration"`
	Notes          *string   `json:"notes"`
}

func (e *NewWorkoutExercise) Rules() validation.Rules {
	return validation.For(e,
		rule.Field(&e.TargetSets, rule.Min(0)),
		rule.Field(&e.TargetReps, rule.Min(0)),
		rule.Field(&e.TargetDuration, rule.Min(0)),
		rule.Field(&e.TargetDistance, rule.Min(0)),
		rule.Field(&e.TargetWeight, rule.Min(0)),
		rule.Field(&e.RestDuration, rule.Min(0)),
		rule.Field(&e.Notes, rule.Max(2000)),
	)
}
```

`ExerciseID` has no rule in the nested struct. The handler's `exerciseErrors` validates it. A non-UUID string in `exercise_id` fails binding and produces a `422` type error automatically.

### 3.2 Shared helpers

`owned` scopes queries to the requester's workouts:

```go
func owned(r *web.Request) *model.Builder[models.Workout] {
	return model.Related[models.Workout](models.CurrentUser(r), "workouts")
}
```

`exerciseLinks` builds the `SyncWith` map from validated entries:

```go
func exerciseLinks(entries []NewWorkoutExercise) map[uuid.UUID]db.Values {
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

	return links
}
```

`exerciseErrors` validates exercise references. It returns `nil` when valid, or a failed `*web.Response`:

```go
func exerciseErrors(r *web.Request, user *models.User, entries []NewWorkoutExercise) *web.Response {
	if len(entries) == 0 {
		return nil
	}

	seen := map[uuid.UUID]bool{}
	for i, entry := range entries {
		if entry.ExerciseID == uuid.Nil() {
			return web.Invalid(fmt.Sprintf("exercises.%d.exercise_id", i), "The exercise id field is required.")
		}
		if seen[entry.ExerciseID] {
			return web.Invalid(fmt.Sprintf("exercises.%d.exercise_id", i), "The exercise is listed more than once.")
		}
		seen[entry.ExerciseID] = true
	}

	ids := make([]uuid.UUID, 0, len(entries))
	for _, entry := range entries {
		ids = append(ids, entry.ExerciseID)
	}

	valid, err := model.Query[models.Exercise]().
		WhereIn("id", ids).
		WhereGroup(func(q *model.Builder[models.Exercise]) *model.Builder[models.Exercise] {
			return q.WhereNull("user_id").OrWhereEq("user_id", user.ID)
		}).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	allowed := map[uuid.UUID]bool{}
	for _, exercise := range valid {
		allowed[exercise.ID] = true
	}
	for i, entry := range entries {
		if !allowed[entry.ExerciseID] {
			return web.Invalid(fmt.Sprintf("exercises.%d.exercise_id", i), "The selected exercise is invalid.")
		}
	}

	return nil
}
```

`loadWorkout` loads the count and ordered exercises with equipment into an existing workout:

```go
func loadWorkout(r *web.Request, workout *models.Workout) error {
	if err := model.LoadCount(r, workout, "exercises"); err != nil {
		return err
	}

	exercises, err := model.Related[models.WorkoutExercise](workout, "exercises").
		OrderBy("workout_exercise.position").
		With("equipment").
		Get(r)
	if err != nil {
		return err
	}
	workout.Exercises = exercises

	return nil
}
```

### 3.3 `Store` handler

```go
func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	var form NewWorkout
	nameRule := rule.Unique("workouts", "name").Where("user_id", user.ID)
	if err := r.ValidateInto(&form, form.fieldRules(nameRule)...); err != nil {
		return web.Fail(err)
	}

	if fail := exerciseErrors(r, user, form.Exercises); fail != nil {
		return fail
	}

	workout := models.Workout{
		UserID:            &user.ID,
		Name:              form.Name,
		Description:       form.Description,
		Category:          form.Category,
		Difficulty:        models.WorkoutDifficulty(form.Difficulty),
		EstimatedDuration: form.EstimatedDuration,
		Notes:             form.Notes,
	}

	err := db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &workout); err != nil {
			return err
		}

		_, err := model.SyncWith(ctx, &workout, "exercises", exerciseLinks(form.Exercises))
		return err
	})
	if err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("name", "The name has already been taken.")
		}
		return web.Fail(err)
	}

	if err := loadWorkout(r, &workout); err != nil {
		return web.Fail(err)
	}

	return web.Created(struct {
		Data models.WorkoutResource `json:"data"`
	}{Data: models.NewWorkoutResource(workout)})
}
```

Imports for `handlers/customworkouts/customworkouts.go`: `context`, `fmt`, `uuid`, `go.laravel.com/db`, `go.laravel.com/model`, `go.laravel.com/validation`, `go.laravel.com/validation/rule`, `go.laravel.com/web`, `app/models`.

### 3.4 Route

Add to the authenticated group in `routes/api.go`:

```go
route.Post("/custom-workouts", customworkouts.Store).Name("api.custom-workouts.store")
```

Add the import `"app/handlers/customworkouts"`.

### 3.5 Response behavior

- `201 Created` returns the created resource in `data`, with `is_custom: true`, `exercise_count`, ordered `exercises`, and `required_equipment`.
- `401 Unauthorized` without a valid token.
- `422 Unprocessable Entity` on invalid input, including duplicate name, invalid category, unknown exercise, another user's exercise, duplicate exercise, and invalid difficulty.
- A client-supplied `user_id` or `uuid` is ignored.

## 4. Implementation Steps

### Step 1 — Create the handler package

- **Step number:** 1
- **Objective:** A `customworkouts` package with the request structs, helpers, and `Store`.
- **Action:** Create `handlers/customworkouts/customworkouts.go` with the code from sections 3.1 through 3.3.
- **Files:** Create `handlers/customworkouts/customworkouts.go`. Inspect `handlers/customexercises/customexercises.go`.
- **Technical specification:** Exact code from sections 3.1 through 3.3.
- **Dependencies:** Module `04` complete.
- **Verification:** `go build ./...`
- **Completion condition:** Build succeeds.

### Step 2 — Register the route

- **Step number:** 2
- **Objective:** The create endpoint is reachable.
- **Action:** Apply section 3.4 to `routes/api.go`.
- **Files:** Modify `routes/api.go`.
- **Technical specification:** Exact route and import from section 3.4.
- **Dependencies:** Step 1.
- **Verification:** `go build ./...`
- **Completion condition:** Build succeeds.

### Step 3 — Add creation tests

- **Step number:** 3
- **Objective:** Tests that creation works, enforces ownership, and validates input.
- **Action:** Create `tests/feature/custom_workouts_api_test.go` with the tests from section 5.
- **Files:** Create `tests/feature/custom_workouts_api_test.go`. Inspect `tests/feature/custom_exercises_api_test.go`.
- **Technical specification:** Tests from section 5.
- **Dependencies:** Step 2.
- **Verification:** `go test ./tests/feature -run CustomWorkout`
- **Completion condition:** All creation tests pass.

## 5. Tests

File: `tests/feature/custom_workouts_api_test.go`.

Helpers:

- Reuse `registerUser` and `registration` from `api_auth_test.go`.
- Add `customWorkoutUser(t, client, name, email)` analogous to `customExerciseUser`: register and return `client.WithToken(...)` plus the user.
- Add `customWorkoutPayload(name)` returning a map with `name`, `description`, `category` (`"strength"`), `difficulty`, `estimated_duration`, and `exercises`.

Test `TestCustomWorkoutLifecycleCreate`:

- Register a user and create two system exercises via `client.Create(factories.Exercise)`.
- Build a payload with two exercise entries (first with `target_sets` and `target_reps`, second with `target_duration`), in order.
- `POST /api/custom-workouts` asserts `201 Created`.
- Assert `data.is_custom` is true, `data.exercise_count` equals 2, `data.exercises` has 2 items in the submitted order, and the first item carries the submitted `target_sets`.

Test `TestCustomWorkoutStoreTakesOwnershipFromTheToken`:

- Register a user; create another user.
- Add `user_id` and `uuid` to the payload pointing at the other user and a fixed UUID.
- Assert the response omits `data.user_id` and `data.id`.
- Load the stored workout and assert `UserID` points to the token's user, not the other user.

Test `TestDifferentUsersMayReuseAWorkoutName`:

- Register two users. Each creates a workout named "Push Day". Both return `201`.
- Assert `client.AssertDatabaseCount("workouts", 2)`.

Test `TestOneUserCannotReuseTheirOwnWorkoutName`:

- Register one user. Create "Push Day", then create "Push Day" again. The second returns `422` with `AssertInvalid("name")`.

Test `TestCustomWorkoutCreationRejectsInvalidExercises`:

- Register a user.
- Cases to assert `422` with the given field:
  - Missing `name` → `name`.
  - Invalid `difficulty` (`"impossible"`) → `difficulty`.
  - Invalid `category` (`"yoga"`) → `category`.
  - Unknown exercise (`exercise_id` all zero or a random UUID) → `exercises.0.exercise_id`.
  - Another user's custom exercise → `exercises.0.exercise_id`.
  - Duplicate exercise in the list → `exercises.1.exercise_id`.
  - Negative `target_sets` → `exercises.0.target_sets`.

Expected result: creation validates ownership, name uniqueness, and exercise references.

## 6. Acceptance Criteria

- [ ] `POST /api/custom-workouts` creates an owned workout with ordered, configured exercises.
- [ ] Ownership comes from the token; client `user_id`/`uuid` are ignored.
- [ ] Name uniqueness is per owner.
- [ ] An unknown `category` is rejected with `422` on `category`.
- [ ] Exercise references are validated for existence, ownership, and uniqueness.
- [ ] `go build ./...`, `go vet ./...`, and `go test ./...` pass.

## 7. Output

Authenticated users can create custom workouts with ordered, configured exercises.

## 8. Next Module

`07-custom-workout-retrieval.md` depends on this module and reuses `owned` and `loadWorkout`.
