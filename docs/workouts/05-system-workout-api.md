# Module 05 — System Workout API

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

- **Module number:** 05
- **Module name:** System Workout API
- **Purpose:** Expose public, read-only endpoints that list and show system workouts.
- **Dependencies:** Module `04`.
- **Expected result:** `GET /api/workouts` and `GET /api/workouts/{workout}` return system workouts only. `go test ./...` passes.

## 1. Context

`handlers/exercisesapi/exercisesapi.go` shows the public, read-only API pattern. Routes are registered in `routes/api.go`. `model.Query[T]().FromRoute(r, "workout")` resolves a workout by its UUID and returns a 404 for an unknown UUID.

Inspect these files before starting:

- `handlers/exercisesapi/exercisesapi.go`
- `routes/api.go`
- `models/workout.go` (the `WorkoutResource` from module `04`)

## 2. Scope

Included:

- `workoutsapi.Index` and `workoutsapi.Show` handlers.
- Public routes `GET /api/workouts` and `GET /api/workouts/{workout}`.

Excluded:

- Custom workout endpoints (modules `06` through `09`).
- Any write route for system workouts.

## 3. Technical Specification

### 3.1 Handler package

Create `handlers/workoutsapi/workoutsapi.go`, package `workoutsapi`.

List response wraps every system workout in `data` — one array, no pagination:

```go
func Index(r *web.Request) *web.Response {
	workouts, err := model.Query[models.Workout]().
		WhereNull("user_id").
		WithCount("exercises").
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	data := make([]models.WorkoutResource, len(workouts))
	for i, workout := range workouts {
		data[i] = models.NewWorkoutResource(workout)
	}

	return web.JSON(struct {
		Data []models.WorkoutResource `json:"data"`
	}{Data: data})
}
```

Show response wraps one `WorkoutResource` in `data`:

```go
func Show(r *web.Request) *web.Response {
	workout, err := model.Query[models.Workout]().
		WhereNull("user_id").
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

Imports: `go.laravel.com/model`, `go.laravel.com/web`, `app/models`.

### 3.2 Routes

Add to `routes/api.go`, in the public section near the exercise routes:

```go
route.Get("/workouts", workoutsapi.Index)
route.Get("/workouts/{workout}", workoutsapi.Show)
```

Add the import `"app/handlers/workoutsapi"`.

### 3.3 Response behavior

- `GET /api/workouts` returns `200 OK` with `data` (every system workout, ordered by name). Each item has `exercise_count` and omits `exercises` and `required_equipment`. There is no pagination: `page` and `per_page` are ignored, and no `links` or page metadata is returned.
- `GET /api/workouts/{workout}` returns `200 OK` with one resource in `data`, including `exercise_count`, ordered `exercises`, and `required_equipment`.
- A custom workout's UUID returns `404 Not Found` (the query filters `user_id IS NULL`).
- No authentication is required.

## 4. Implementation Steps

### Step 1 — Create the handler package

- **Step number:** 1
- **Objective:** A `workoutsapi` package with `Index` and `Show`.
- **Action:** Create `handlers/workoutsapi/workoutsapi.go` with the code from section 3.1.
- **Files:** Create `handlers/workoutsapi/workoutsapi.go`. Inspect `handlers/exercisesapi/exercisesapi.go`.
- **Technical specification:** Exact code from section 3.1.
- **Dependencies:** Module `04` complete.
- **Verification:** `go build ./...`
- **Completion condition:** Build succeeds.

### Step 2 — Register the routes

- **Step number:** 2
- **Objective:** The public workout endpoints are reachable.
- **Action:** Apply section 3.2 to `routes/api.go`.
- **Files:** Modify `routes/api.go`.
- **Technical specification:** Exact routes and import from section 3.2.
- **Dependencies:** Step 1.
- **Verification:** `go build ./...`
- **Completion condition:** Build succeeds.

### Step 3 — Add API tests

- **Step number:** 3
- **Objective:** Tests that the public endpoints list and show system workouts only.
- **Action:** Create `tests/feature/workouts_api_test.go` with the tests from section 5.
- **Files:** Create `tests/feature/workouts_api_test.go`. Inspect `tests/feature/exercises_api_test.go` for the API-test conventions.
- **Technical specification:** Tests from section 5.
- **Dependencies:** Step 2.
- **Verification:** `go test ./tests/feature -run WorkoutAPI`
- **Completion condition:** All tests pass.

## 5. Tests

File: `tests/feature/workouts_api_test.go`.

Reuse helpers `registerUser`, `registration` (in `api_auth_test.go`), and `client.Seed("workouts")`.

Test `TestWorkoutAPIListsSystemWorkoutsPublicly`:

- Seed `workouts`.
- `client.GetJSON("/api/workouts")` asserts `200 OK`, `data` count 3, ordered by name, with no `links` or page metadata.
- Assert each item has `exercise_count` and `is_custom` false, and omits `exercises`.

Test `TestWorkoutAPIIndexIgnoresPaginationParameters`:

- Seed `workouts`.
- `client.GetJSON("/api/workouts?page=2&per_page=1")` asserts `200 OK` with all 3 workouts ordered by name.

Test `TestWorkoutAPIShowsOneSystemWorkout`:

- Seed `workouts`.
- Get the "Full Body" workout's UUID (query `model.Query[models.Workout]().Where("name","=","Full Body").First(...)`).
- `client.GetJSON("/api/workouts/"+uuid)` asserts `200 OK`.
- Assert `data.exercise_count` equals 3 and `data.exercises` has 3 items in catalog order.
- Assert `data.exercises[0].name` equals "Bench Press".
- Assert `data.required_equipment` is present.

Test `TestWorkoutAPIReturnsNotFoundForACustomWorkout`:

- Seed `workouts`.
- Register a user and create a custom workout via the factory (`factories.Workout.State(factories.CustomWorkout(&user))`).
- `client.GetJSON("/api/workouts/"+custom.ID.String())` asserts `404`.

Test `TestWorkoutAPIReturnsNotFoundForUnknownUUID`:

- `client.GetJSON("/api/workouts/0199b1e2-4a10-7c33-9a5e-2f8a4e0c9c11")` asserts `404`.
- `client.GetJSON("/api/workouts/not-a-uuid")` asserts `404`.

Test `TestWorkoutAPIHasNoWriteRoutes`:

- Seed `workouts`.
- Assert `POST`, `PUT`, and `DELETE` on `/api/workouts` and `/api/workouts/{uuid}` return `404` or `405`.

Expected result: the public endpoints are read-only and system-only.

## 6. Acceptance Criteria

- [ ] `GET /api/workouts` returns every system workout in `data` with `exercise_count`, ordered by name, no authentication, and no pagination (`page`/`per_page` ignored).
- [ ] `GET /api/workouts/{workout}` returns a system workout with ordered exercises and `required_equipment`.
- [ ] Custom workouts and unknown UUIDs return `404`.
- [ ] No write route is exposed.
- [ ] `go build ./...`, `go vet ./...`, and `go test ./...` pass.

## 7. Output

The public system-workout API is available and read-only.

## 8. Next Module

`06-custom-workout-creation.md` depends on module `04` and follows this module's conventions.
