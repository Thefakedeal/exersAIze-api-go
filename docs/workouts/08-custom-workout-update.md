# Module 08 — Custom Workout Update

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

- **Module number:** 08
- **Module name:** Custom Workout Update
- **Purpose:** Update a custom workout owned by the authenticated user, replacing its exercise links and configuration.
- **Dependencies:** Modules `04` and `06` (reuses `owned`, `exerciseLinks`, `exerciseErrors`, `loadWorkout`).
- **Expected result:** `PUT /api/custom-workouts/{workout}` updates an owned workout. `go test ./...` passes.

## 1. Context

`handlers/customexercises/customexercises.go` `Update` shows the update pattern: load the owned record, ignore its own name in the uniqueness rule, validate, save, sync, and reload.

`UpdateCustomExercise` in that file wraps `NewCustomExercise` plus the loaded row. Follow the same shape for workouts.

Inspect these files before starting:

- `handlers/customworkouts/customworkouts.go` (from modules `06` and `07`)
- `handlers/customexercises/customexercises.go` (`UpdateCustomExercise`, `Update`)

## 2. Scope

Included:

- `UpdateWorkout` struct and `customworkouts.Update`.
- The route `PUT /api/custom-workouts/{workout}`.

Excluded:

- Create (module `06`), retrieval (module `07`), delete (module `09`).

## 3. Technical Specification

### 3.1 `UpdateWorkout`

```go
type UpdateWorkout struct {
	NewWorkout
	workout models.Workout
}
```

The embedded `NewWorkout` provides `fieldRules`. The `workout` field holds the loaded row whose name the uniqueness check must ignore.

### 3.2 `Update` handler

```go
func Update(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	workout, err := owned(r).FromRoute(r, "workout")
	if err != nil {
		return web.Fail(err)
	}

	form := UpdateWorkout{workout: workout}
	nameRule := rule.Unique("workouts", "name").Where("user_id", user.ID).Ignore(workout.ID)
	if err := r.ValidateInto(&form, form.fieldRules(nameRule)...); err != nil {
		return web.Fail(err)
	}

	if fail := exerciseErrors(r, user, form.Exercises); fail != nil {
		return fail
	}

	workout.Name = form.Name
	workout.Description = form.Description
	workout.Category = form.Category
	workout.Difficulty = models.WorkoutDifficulty(form.Difficulty)
	workout.EstimatedDuration = form.EstimatedDuration
	workout.Notes = form.Notes

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Save(ctx, &workout); err != nil {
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

	return web.JSON(struct {
		Data models.WorkoutResource `json:"data"`
	}{Data: models.NewWorkoutResource(workout)})
}
```

### 3.3 Route

Add to the authenticated group in `routes/api.go`:

```go
route.Put("/custom-workouts/{workout}", customworkouts.Update).Name("api.custom-workouts.update")
```

### 3.4 Response behavior

- `200 OK` returns the updated resource in `data` with ordered exercises.
- `404 Not Found` for a system workout, another user's workout, or an unknown UUID, before validation.
- `422 Unprocessable Entity` for invalid input.
- Ownership cannot change; a client `user_id` is ignored.
- Update replaces the full exercise set and order.

## 4. Implementation Steps

### Step 1 — Add `UpdateWorkout` and `Update`

- **Step number:** 1
- **Objective:** The update struct and handler exist.
- **Action:** Add `UpdateWorkout` and `Update` from sections 3.1 and 3.2 to `handlers/customworkouts/customworkouts.go`.
- **Files:** Modify `handlers/customworkouts/customworkouts.go`.
- **Technical specification:** Exact code from sections 3.1 and 3.2.
- **Dependencies:** Module `06` complete.
- **Verification:** `go build ./...`
- **Completion condition:** Build succeeds.

### Step 2 — Register the route

- **Step number:** 2
- **Objective:** The update endpoint is reachable.
- **Action:** Apply section 3.3 to `routes/api.go`.
- **Files:** Modify `routes/api.go`.
- **Technical specification:** Exact route from section 3.3.
- **Dependencies:** Step 1.
- **Verification:** `go build ./...`
- **Completion condition:** Build succeeds.

### Step 3 — Add update tests

- **Step number:** 3
- **Objective:** Tests that update works, scopes to the owner, and replaces exercises.
- **Action:** Add the tests from section 5 to `tests/feature/custom_workouts_api_test.go`.
- **Files:** Modify `tests/feature/custom_workouts_api_test.go`.
- **Technical specification:** Tests from section 5.
- **Dependencies:** Step 2.
- **Verification:** `go test ./tests/feature -run CustomWorkout`
- **Completion condition:** All update tests pass.

## 5. Tests

Add to `tests/feature/custom_workouts_api_test.go`.

Test `TestCustomWorkoutUpdateReplacesFieldsAndExercises`:

- Register a user and create a workout with two exercises.
- `PUT /api/custom-workouts/{uuid}` with a new name, a new `difficulty`, and a single different exercise.
- Assert `200 OK`, the new name and difficulty, `exercise_count` equals 1, and `exercises` has only the new exercise.
- Assert the stored `workout_exercise` count equals 1.

Test `TestCustomWorkoutUpdateKeepsItsOwnName`:

- Register a user and create a workout named "Push Day".
- `PUT` the same workout with name "Push Day". Assert `200 OK` (the current record is ignored in the uniqueness check).

Test `TestCustomWorkoutUpdateRejectsNonOwnedRecords`:

- Register a user; create a system workout and another user's workout.
- `PUT` on each returns `404 Not Found`, and the records are unchanged.

Test `TestCustomWorkoutUpdateClearsTargets`:

- Register a user and create a workout whose exercise has `target_sets: 4`.
- `PUT` the workout with the same exercise but no `target_sets` (omit the key).
- Assert the exercise's `target_sets` is `null` in the response and in the stored join row.

Expected result: update replaces fields and exercises, keeps names, and clears removed targets.

## 6. Acceptance Criteria

- [ ] `PUT /api/custom-workouts/{workout}` updates an owned workout and replaces its exercises and order.
- [ ] The current record's name is ignored in the uniqueness check.
- [ ] System, other-user, and unknown UUIDs return `404` before validation.
- [ ] Removing a target writes `NULL` to the join row.
- [ ] `go build ./...`, `go vet ./...`, and `go test ./...` pass.

## 7. Output

Authenticated users can update their custom workouts and their exercise configuration.

## 8. Next Module

`09-custom-workout-deletion.md` depends on module `06` and reuses `owned`.
