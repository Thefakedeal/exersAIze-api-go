# Workout Management — Implementation Roadmap

## Feature description

A Workout is an ordered collection of exercises for one training session.

Two workout types exist:

- **System workout.** `user_id` is `NULL`. Provided by the application. Visible to everyone. Ordinary users cannot change them; administrators manage them from the dashboard.
- **Custom workout.** `user_id` is the owner. Visible, modifiable, and deletable by the owner only.

Both types use one `Workout` model and one `workouts` table.

## Architecture summary

- `workouts` table holds workout fields. `user_id` distinguishes system (`NULL`) from custom (set).
- `workout_exercise` is the join table. It holds `position`, per-exercise targets, rest duration, and notes.
- A composite unique index `(workout_id, exercise_id)` prevents one exercise appearing twice in one workout.
- Exercise count and required equipment are derived from linked exercises. They are not stored.
- System workouts are seeded and administered from `/dashboard/workouts`. The public API is read-only. Custom workouts use authenticated CRUD endpoints.

See `architecture.md` for decisions. See `data-model.md` for columns and types. See `10-implementation.md` for how the module `10` dashboard was actually built — routes, handlers, the ordering invariant, the frontend, tests, and where it deliberately differs from the plan.

## Module index

| File | Purpose |
| --- | --- |
| `architecture.md` | Entities, ownership, decisions |
| `data-model.md` | Columns, types, relationships, derived fields |
| `01-workout-foundation.md` | `Workout` model, enums, `workouts` table, factory |
| `02-workout-exercise-relationship.md` | `workout_exercise` pivot, join-row model, ordering |
| `03-system-workout-seeding.md` | System workout seeder |
| `04-workout-resources.md` | API resources and derived metadata |
| `05-system-workout-api.md` | Public system workout endpoints |
| `06-custom-workout-creation.md` | Create a custom workout |
| `07-custom-workout-retrieval.md` | List and show owned workouts |
| `08-custom-workout-update.md` | Update an owned workout |
| `09-custom-workout-deletion.md` | Delete an owned workout |
| `10-system-workout-admin-dashboard.md` | Administer system workouts and their ordered exercises |
| `10-implementation.md` | Module `10` as built: routes, handlers, ordering invariant, frontend, tests, deviations |

Exercise management for custom workouts (adding, ordering, configuring exercises) is part of their create and update payloads, not a separate endpoint. The relationship and ordering mechanics live in module `02`. System workouts are managed from the dashboard in module `10`, which assigns, removes, and orders exercises through `/dashboard/workouts/{workout}/exercises` and from the create and edit forms.

## Implementation order

1. `01-workout-foundation.md`
2. `02-workout-exercise-relationship.md`
3. `03-system-workout-seeding.md`
4. `04-workout-resources.md`
5. `05-system-workout-api.md`
6. `06-custom-workout-creation.md`
7. `07-custom-workout-retrieval.md`
8. `08-custom-workout-update.md`
9. `09-custom-workout-deletion.md`
10. `10-system-workout-admin-dashboard.md`

Implement in order. Do not skip ahead.

## Module dependencies

| Module | Depends on |
| --- | --- |
| `01` | none |
| `02` | `01` |
| `03` | `01`, `02` |
| `04` | `01`, `02` |
| `05` | `04` |
| `06` | `04` |
| `07` | `04` |
| `08` | `04` |
| `09` | `04` |
| `10` | `01`–`05` |

## Progress checklist

- [x] `01-workout-foundation.md`
- [x] `02-workout-exercise-relationship.md`
- [x] `03-system-workout-seeding.md`
- [x] `04-workout-resources.md`
- [x] `05-system-workout-api.md`
- [x] `06-custom-workout-creation.md`
- [x] `07-custom-workout-retrieval.md`
- [x] `08-custom-workout-update.md`
- [x] `09-custom-workout-deletion.md`
- [x] `10-system-workout-admin-dashboard.md`

## Verification after every module

Run the commands listed in each module's `Verification` fields. Confirm every test passes before starting the next module.
