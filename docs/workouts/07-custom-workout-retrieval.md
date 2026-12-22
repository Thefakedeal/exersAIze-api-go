# Module 07 — Custom Workout Retrieval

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

- **Module number:** 07
- **Module name:** Custom Workout Retrieval
- **Purpose:** List and show the authenticated user's custom workouts.
- **Dependencies:** Module `04` and `06` (reuses `owned`).
- **Expected result:** `GET /api/custom-workouts` and `GET /api/custom-workouts/{workout}` return the requester's workouts only. `go test ./...` passes.

## 1. Context

Module `06` created the `customworkouts` package with the `owned` helper and the `WorkoutResource`. This module adds `Index` and `Show` to that package.

`GET /api/workouts` (in `handlers/workoutsapi`) shows the unpaginated list convention: scope the query, then `WithCount("exercises").OrderBy("name").Get(r)` and return a `struct { Data []models.WorkoutResource }` body with no `links` or page metadata.

Inspect these files before starting:

- `handlers/customworkouts/customworkouts.go` (from module `06`)
- `handlers/workoutsapi/workoutsapi.go`
- `routes/api.go`

## 2. Scope

Included:

- `customworkouts.Index` and `customworkouts.Show`.
- Routes `GET /api/custom-workouts` and `GET /api/custom-workouts/{workout}`.

Excluded:

- Create (module `06`), update (module `08`), delete (module `09`).

## 3. Technical Specification

### 3.1 `Index`

```go
func Index(r *web.Request) *web.Response {
	workouts, err := owned(r).
		WithCount("exercises").
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	data := make([]models.WorkoutResource, len(workouts))
	for i, workout := range workouts {
		data[i] = models.NewWorkoutListResource(workout)
	}

	return web.JSON(struct {
		Data []models.WorkoutResource `json:"data"`
	}{Data: data})
}
```

### 3.2 `Show`

```go
func Show(r *web.Request) *web.Response {
	workout, err := owned(r).
		WithCount("exercises").
		WithQuery("exercises", func(q *model.Builder[models.WorkoutExercise]) *model.Builder[models.WorkoutExercise] {
			return q.OrderBy("workout_exercise.position").With("equipment")
		}).
		FromRoute(r, "workout")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(struct {
		Data models.WorkoutResource `json:"data"`
	}{Data: models.NewWorkoutResource(workout)})
}
```

### 3.3 Routes

Add to the authenticated group in `routes/api.go`:

```go
route.Get("/custom-workouts", customworkouts.Index).Name("api.custom-workouts.index")
route.Get("/custom-workouts/{workout}", customworkouts.Show).Name("api.custom-workouts.show")
```

### 3.4 Response behavior

- `GET /api/custom-workouts` returns `200 OK` with `data` holding every owned workout, ordered by name. Items include `exercise_count` and omit `exercises`. There is no `links` or page metadata, and pagination query parameters are ignored.
- `GET /api/custom-workouts/{workout}` returns `200 OK` with one resource in `data`, including `exercise_count`, ordered `exercises`, and `required_equipment`.
- A system workout, another user's workout, or an unknown UUID returns `404 Not Found` (`owned` scopes by owner).
- `401 Unauthorized` without a valid token.

## 4. Implementation Steps

### Step 1 — Add `Index` and `Show`

- **Step number:** 1
- **Objective:** The retrieval handlers exist.
- **Action:** Add `Index` and `Show` from sections 3.1 and 3.2 to `handlers/customworkouts/customworkouts.go`.
- **Files:** Modify `handlers/customworkouts/customworkouts.go`.
- **Technical specification:** Exact code from sections 3.1 and 3.2.
- **Dependencies:** Module `06` complete.
- **Verification:** `go build ./...`
- **Completion condition:** Build succeeds.

### Step 2 — Register the routes

- **Step number:** 2
- **Objective:** The retrieval endpoints are reachable.
- **Action:** Apply section 3.3 to `routes/api.go`.
- **Files:** Modify `routes/api.go`.
- **Technical specification:** Exact routes from section 3.3.
- **Dependencies:** Step 1.
- **Verification:** `go build ./...`
- **Completion condition:** Build succeeds.

### Step 3 — Add retrieval tests

- **Step number:** 3
- **Objective:** Tests that listing and showing scope to the requester.
- **Action:** Add the tests from section 5 to `tests/feature/custom_workouts_api_test.go`.
- **Files:** Modify `tests/feature/custom_workouts_api_test.go`.
- **Technical specification:** Tests from section 5.
- **Dependencies:** Step 2.
- **Verification:** `go test ./tests/feature -run CustomWorkout`
- **Completion condition:** All retrieval tests pass.

## 5. Tests

Add to `tests/feature/custom_workouts_api_test.go`.

Test `TestCustomWorkoutIndexReturnsOnlyTheRequestersRows`:

- Register a user and create two owned workouts and one system workout and one other-user workout.
- `GET /api/custom-workouts` asserts `200 OK`, `data` holds exactly the two owned workouts in name order, each `is_custom` true with an `exercise_count`.
- Assert `links`, `current_page`, and `total` are absent, and no system or other-user workout appears.

Test `TestCustomWorkoutIndexIgnoresPaginationParameters`:

- Register a user and create two owned workouts.
- `GET /api/custom-workouts?page=2&per_page=1` asserts `200 OK` with both workouts still present.

Test `TestCustomWorkoutShowReturnsOrderedExercises`:

- Register a user, create a workout with two exercises (via `POST`).
- `GET /api/custom-workouts/{uuid}` asserts `200 OK`.
- Assert `data.exercise_count` equals 2 and `data.exercises` preserves order.
- Assert `data.required_equipment` carries the equipment linked to one of those exercises.

Test `TestCustomWorkoutMemberRoutesHideRecordsTheRequesterDoesNotOwn`:

- Register a user; create a system workout and another user's workout.
- `GET /api/custom-workouts/{system.uuid}` asserts `404`.
- `GET /api/custom-workouts/{other.uuid}` asserts `404`.
- `GET /api/custom-workouts/{unknown.uuid}` asserts `404`.
- `GET /api/custom-workouts/not-a-uuid` asserts `404`.

Test `TestCustomWorkoutEndpointsRejectBadTokens`:

- Register a user and create a workout.
- Assert `GET /api/custom-workouts` and `GET /api/custom-workouts/{uuid}` return `401 Unauthorized` with a missing, malformed, or unknown token (mirror `TestCustomExerciseEndpointsRejectBadTokens`).

Expected result: retrieval is owner-scoped and requires authentication.

## 6. Acceptance Criteria

- [ ] `GET /api/custom-workouts` lists only the requester's workouts, ordered by name, with `exercise_count` and no page metadata.
- [ ] `GET /api/custom-workouts/{workout}` returns the owned workout with ordered exercises.
- [ ] System, other-user, and unknown UUIDs return `404`.
- [ ] Missing or invalid tokens return `401`.
- [ ] `go build ./...`, `go vet ./...`, and `go test ./...` pass.

## 7. Output

Authenticated users can list and view their own custom workouts.

## 8. Next Module

`08-custom-workout-update.md` depends on module `06` and reuses `exerciseLinks`, `exerciseErrors`, and `loadWorkout`.
