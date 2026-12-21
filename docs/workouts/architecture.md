# Workout — Architecture

## Main entities

- `Workout` (`models/workout.go`). One row per workout, system or custom.
- `Exercise` (`models/exercise.go`, existing). One row per exercise, system or custom.
- `WorkoutExercise` (`models/workout.go`). A workout's exercise plus its `workout_exercise` join row. It embeds `Exercise` and holds the join row in a `Join` field.

## Entity relationships

- `Workout` → `Exercise`: `belongs_to_many` through `workout_exercise`, ordered by `workout_exercise.position`.
- `User` → `Workout`: `has_many` through `workouts.user_id`. Used only for ownership scoping.
- `Exercise` → `Workout`: no reverse relation is declared. No feature requires it. Add it later if a feature needs "workouts containing this exercise".

## Ownership rules

- `user_id IS NULL` means a system workout.
- `user_id` set means a custom workout owned by that user.
- Ownership always comes from the authenticated token. A client-supplied `user_id` is ignored.
- `model.Related[models.Workout](user, "workouts")` scopes every custom-workout query to the requester's rows.

## System and custom workout behavior

| Action | System workout | Custom workout |
| --- | --- | --- |
| View list | Public | Owner only |
| View detail | Public | Owner only |
| Create | Not exposed | Owner |
| Update | Not exposed | Owner |
| Delete | Not exposed | Owner |

## Important decisions

| Decision | Choice | Reason |
| --- | --- | --- |
| Workout primary key | `uuid.UUID` (time-ordered v7, auto-generated) | Matches `Exercise`. The framework generates a v7 UUID when the field is zero. |
| System/custom split | Nullable `user_id` | Matches `Exercise` and the routine design. No second table. |
| Name uniqueness | Composite unique `(user_id, name)` | Different owners may reuse a name. System names are not database-enforced (NULL owners are distinct); the seeder keeps system names unique by querying before insert. |
| Difficulty | Stored, required, enum `beginner` / `intermediate` / `advanced` | The requirement names three fixed values. |
| Estimated duration | Stored, nullable integer, minutes | The requirement lists it as a workout field. It is not derived. |
| Category | Stored, nullable enum `WorkoutCategory` | A fixed twelve-value vocabulary replaces the original free-text field; `NULL` keeps it optional. |
| Required equipment | Derived from linked exercises | Section 5.1 requires it not be duplicated. |
| Exercise count | Derived via `WithCount("exercises")` | Same as equipment; not stored. |
| Duplicate exercise in one workout | Not allowed | The composite unique `(workout_id, exercise_id)` index enforces it. Matches the routine precedent. |
| Exercise target units | Sets/reps/duration = integer counts; `target_duration` and `rest_duration` = seconds; `target_distance` = meters; `target_weight` = kilograms | The requirement does not name units. SI units are documented here and in `data-model.md`. |
| Join table name | `workout_exercise`, set explicitly in the tag and migration | Explicit name avoids relying on the alphabetical default (`exercise_workout`). |
| Reverse relation on `Exercise` | Omitted | No feature requires it. |
| System workout writes | None (seed only) | No staff web UI exists. Public API stays read-only, matching the exercise API. |

## Assumptions to confirm

These are documented decisions, not open defects. A reviewer may override them:

1. `category` uses the fixed `WorkoutCategory` vocabulary (twelve values) instead of free text; `NULL` means no category. Validation reads `models.WorkoutCategories()`.
2. `estimated_duration` uses minutes; per-exercise `target_duration` and `rest_duration` use seconds.
3. `target_distance` uses meters and `target_weight` uses kilograms.
4. A workout cannot list the same exercise twice.
