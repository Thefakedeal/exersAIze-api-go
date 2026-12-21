# Module 09 — Custom Workout Deletion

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

- **Module number:** 09
- **Module name:** Custom Workout Deletion
- **Purpose:** Delete a custom workout owned by the authenticated user, cascading to its join rows.
- **Dependencies:** Modules `04` and `06` (reuses `owned`).
- **Expected result:** `DELETE /api/custom-workouts/{workout}` deletes an owned workout and its `workout_exercise` rows. `go test ./...` passes.

## 1. Context

`handlers/customexercises/customexercises.go` `Destroy` shows the delete pattern: load the owned record via `owned`, `model.Delete`, then `web.NoContent()`.

The `workout_exercise` table's `workout_id` foreign key uses `CascadeOnDelete`, so deleting a workout removes its join rows automatically.

Inspect these files before starting:

- `handlers/customworkouts/customworkouts.go` (from modules `06`, `07`, `08`)
- `handlers/customexercises/customexercises.go` (`Destroy`)
- `database/migrations/0001_01_01_000012_create_workout_exercise_table.go`

## 2. Scope

Included:

- `customworkouts.Destroy`.
- The route `DELETE /api/custom-workouts/{workout}`.

Excluded:

- Create, retrieval, and update (modules `06` through `08`).

## 3. Technical Specification

### 3.1 `Destroy` handler

```go
func Destroy(r *web.Request) *web.Response {
	workout, err := owned(r).FromRoute(r, "workout")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &workout); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
```

### 3.2 Route

Add to the authenticated group in `routes/api.go`:

```go
route.Delete("/custom-workouts/{workout}", customworkouts.Destroy).Name("api.custom-workouts.destroy")
```

### 3.3 Response behavior

- `204 No Content` after deletion.
- `404 Not Found` for a system workout, another user's workout, or an unknown UUID; the record is left unchanged.
- `401 Unauthorized` without a valid token.
- Deleting a workout cascades to its `workout_exercise` rows. Exercises themselves are not deleted.

## 4. Implementation Steps

### Step 1 — Add `Destroy`

- **Step number:** 1
- **Objective:** The delete handler exists.
- **Action:** Add `Destroy` from section 3.1 to `handlers/customworkouts/customworkouts.go`.
- **Files:** Modify `handlers/customworkouts/customworkouts.go`.
- **Technical specification:** Exact code from section 3.1.
- **Dependencies:** Module `06` complete.
- **Verification:** `go build ./...`
- **Completion condition:** Build succeeds.

### Step 2 — Register the route

- **Step number:** 2
- **Objective:** The delete endpoint is reachable.
- **Action:** Apply section 3.2 to `routes/api.go`.
- **Files:** Modify `routes/api.go`.
- **Technical specification:** Exact route from section 3.2.
- **Dependencies:** Step 1.
- **Verification:** `go build ./...`
- **Completion condition:** Build succeeds.

### Step 3 — Add deletion tests

- **Step number:** 3
- **Objective:** Tests that deletion works, cascades, and scopes to the owner.
- **Action:** Add the tests from section 5 to `tests/feature/custom_workouts_api_test.go`.
- **Files:** Modify `tests/feature/custom_workouts_api_test.go`.
- **Technical specification:** Tests from section 5.
- **Dependencies:** Step 2.
- **Verification:** `go test ./tests/feature -run CustomWorkout`
- **Completion condition:** All deletion tests pass.

## 5. Tests

Add to `tests/feature/custom_workouts_api_test.go`.

Test `TestCustomWorkoutDeletionCascadesJoinRows`:

- Register a user and create a workout with two exercises (via `POST`).
- Assert `client.AssertDatabaseCount("workout_exercise", 2)`.
- `DELETE /api/custom-workouts/{uuid}` asserts `204 No Content`.
- Assert `client.AssertDatabaseCount("workouts", 0)` and `client.AssertDatabaseCount("workout_exercise", 0)`.
- Assert the exercises still exist (`client.AssertDatabaseCount("exercises", 2)`).

Test `TestCustomWorkoutDeletionRejectsNonOwnedRecords`:

- Register a user; create a system workout and another user's workout.
- `DELETE` on each returns `404 Not Found`, and the records are unchanged.

Test `TestCustomWorkoutDeletionRequiresAuthentication`:

- Register a user and create a workout.
- `client.Delete(detail)` without a token asserts `401 Unauthorized`.

Expected result: deletion is owner-scoped, cascades to join rows, and leaves exercises intact.

## 6. Acceptance Criteria

- [ ] `DELETE /api/custom-workouts/{workout}` deletes an owned workout.
- [ ] Join rows are removed by the cascading foreign key.
- [ ] Exercises are not deleted.
- [ ] System, other-user, and unknown UUIDs return `404`; missing tokens return `401`.
- [ ] `go build ./...`, `go vet ./...`, and `go test ./...` pass.

## 7. Output

Authenticated users can delete their custom workouts. The full Workout feature is complete.

## 8. Next Module

None. This is the final module.
