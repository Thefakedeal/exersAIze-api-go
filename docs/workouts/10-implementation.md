# Module 10 — System Workout Admin Dashboard: Implementation Record

This file records what was **actually built**, where it lives, and how it behaves. It is the companion to [`10-system-workout-admin-dashboard.md`](10-system-workout-admin-dashboard.md), which is the original plan. Where the two differ, section 7 lists the reason.

Audience: developers who need to change or extend the dashboard.

## Contents

1. [Summary](#1-summary)
2. [Permissions and authorization](#2-permissions-and-authorization)
3. [Routes](#3-routes)
4. [Backend](#4-backend)
5. [Frontend](#5-frontend)
6. [Tests](#6-tests)
7. [Decisions and deviations from the plan](#7-decisions-and-deviations-from-the-plan)
8. [Verification](#8-verification)
9. [Out of scope](#9-out-of-scope)

---

## 1. Summary

An authenticated, permission-gated dashboard for managing **system workouts** (`user_id IS NULL`) and the ordered exercises assigned to them.

Four pieces of work shipped together:

| # | Work | Entry point |
| --- | --- | --- |
| 1 | The dashboard itself (module 10 as planned) | `handlers/workouts/workouts.go`, `routes/web.go` |
| 2 | Resolution of four conflicts between the plan and the repository | Section 7 |
| 3 | Links to Exercises and Workouts on the dashboard home page | `resources/js/pages/Dashboard.tsx` |
| 4 | Add / remove / sort exercises from the create and edit forms (scope extension) | `resources/js/components/WorkoutExercisePicker.tsx` |

No migration, no model change, no change to `routes/api.go` or `handlers/workoutsapi`.

---

## 2. Permissions and authorization

Four names added to the `const` block and to `Catalog()` in `access/access.go`:

| Constant | Name | Grants |
| --- | --- | --- |
| `WorkoutsView` | `workouts.view` | List and show |
| `WorkoutsCreate` | `workouts.create` | Create form and store |
| `WorkoutsUpdate` | `workouts.update` | Edit form, update, assign, remove, reorder |
| `WorkoutsDelete` | `workouts.delete` | Destroy |

Because they are in `Catalog()`:

- `database/seeders/access.go` creates them and grants them to `super-admin`.
- `access.ShareAbilities` shares them to every dashboard page as `can["workouts.*"]` — a `Record<string, boolean>`, so no TypeScript change was needed for the map itself.
- `access.Abilities` / `UIAbilities` pick them up automatically.
- `tests/feature/access_test.go::TestAccessSeederIsIdempotent` asserts `len(grants) == len(access.Catalog())`, so it fails if the two drift apart.

Every route carries `workoutGate.Permissions(permission.Name(...))` from `access.Gate()`. `access.Configure`'s super-admin rule bypasses the checks for the `super-admin` role.

---

## 3. Routes

All ten live in `routes/web.go` inside the `auth.Authenticate{}` + `access.ShareAbilities` group, under `route.Prefix("/dashboard/workouts")`.

| Method | Path | Name | Handler | Permission |
| --- | --- | --- | --- | --- |
| GET | `""` | `workouts.index` | `workouts.Index` | `WorkoutsView` |
| GET | `/create` | `workouts.create` | `workouts.Create` | `WorkoutsCreate` |
| POST | `""` | `workouts.store` | `workouts.Store` | `WorkoutsCreate` |
| GET | `/{workout}` | `workouts.show` | `workouts.Show` | `WorkoutsView` |
| GET | `/{workout}/edit` | `workouts.edit` | `workouts.Edit` | `WorkoutsUpdate` |
| PUT | `/{workout}` | `workouts.update` | `workouts.Update` | `WorkoutsUpdate` |
| DELETE | `/{workout}` | `workouts.destroy` | `workouts.Destroy` | `WorkoutsDelete` |
| POST | `/{workout}/exercises` | `workouts.exercises.assign` | `workouts.AssignExercises` | `WorkoutsUpdate` |
| DELETE | `/{workout}/exercises/{exercise}` | `workouts.exercises.remove` | `workouts.RemoveExercise` | `WorkoutsUpdate` |
| PUT | `/{workout}/exercises` | `workouts.exercises.reorder` | `workouts.ReorderExercises` | `WorkoutsUpdate` |

The public read-only API (`GET /api/workouts`, `GET /api/workouts/{workout}`) is untouched.

---

## 4. Backend

Single package: **`handlers/workouts/workouts.go`** (package `workouts`).

### 4.1 Handlers

| Handler | Behaviour |
| --- | --- |
| `Index` | `WhereNull("user_id")` + `When` filters on `search` (name `like`), `difficulty`, `category`, then `WithCount("exercises").OrderBy("name").Paginate(r, r.Page(15))`. Props: `workouts` (`paginator.WithQueryString()`), `filters`, `vocabulary`. |
| `Create` | Renders `Workouts/Create` through `exerciseProps`. |
| `Store` | Validates, checks the system exercise list, checks name uniqueness, then creates the workout **and** writes exercise positions inside one `db.Transaction`. |
| `Show` | Loads the system workout with `WithCount("exercises")` and `WithQuery("exercises", …OrderBy("workout_exercise.position").With("equipment"))`, exposes `models.NewWorkoutResource(workout)` plus `exercise_options` and `vocabulary`. |
| `Edit` | Loads the system workout, reads its ordered ids with `orderedExerciseIDs`, renders `Workouts/Edit` with `exerciseProps` and a `workoutFormView`. |
| `Update` | Validates, checks the exercise list and name, assigns the scalar fields, then `model.Save` **and** `rewritePositions` inside one `db.Transaction`. |
| `Destroy` | `model.Delete` on the system workout. `workout_exercise.workout_id` is `CascadeOnDelete`, so join rows go with it; the `exercises` rows stay. |
| `AssignExercises` | Appends new ids after the current ones. Rejects duplicates, already-assigned ids, and anything that is not a system exercise. |
| `RemoveExercise` | Drops one id and renumbers. 404 if the exercise is not assigned to this workout. |
| `ReorderExercises` | Accepts only an exact permutation of the current ids (same length, no duplicates, nothing missing, nothing extra), then persists it. |

### 4.2 Shared helpers

| Helper | Purpose |
| --- | --- |
| `pageProps(r)` | `appName` + the signed-in user; 401 if there is none. |
| `exerciseProps(r)` | `pageProps` + `exercise_options` (all system exercises, ordered by name) + `vocabulary`. Used by `Create`, `Edit`, and `Show`. |
| `workoutVocabulary()` | `{ difficulties, categories, muscles }`, built from `models.WorkoutDifficulties()`, `models.WorkoutCategories()`, `models.Muscles()` via the generic `options[T labeller]`. |
| `systemWorkoutNameTaken(r, name, workout)` | Mirrors `systemNameTaken` in `handlers/exercises/exercises.go`. Queries `WhereNull("user_id").Where("name", …)` and excludes `workout` when given. The `(user_id, name)` index treats NULL owners as distinct, so this query is what keeps system names unique. |
| `systemExerciseIDs(r, ids)` | Rejects a repeated id and any id that does not resolve to a system exercise (`WhereIn("id", ids).WhereNull("user_id")`). An empty list is valid. Returns `*web.Response` on failure, `nil` when acceptable. |
| `orderedExerciseIDs(ctx, workout)` | The workout's exercise ids in display order (`model.Related[models.WorkoutExercise](…).OrderBy("workout_exercise.position")`). |
| `rewritePositions(ctx, workout, ids)` | Builds `map[uuid.UUID]db.Values{id: {"position": i}}` and calls `model.SyncWith`. |

Both `orderedExerciseIDs` and `rewritePositions` take `context.Context` so they can run inside a `db.Transaction`. `*web.Request` implements `context.Context`, so handler call sites pass `r` unchanged.

### 4.3 The ordering invariant

**A workout's positions are always exactly `0, 1, …, n-1` in display order.**

Every write goes through `rewritePositions`, which relies on `model.SyncWith` reconciling *exactly* the set it is given:

- an id that is not linked yet is **attached** with the given columns;
- an id that is already linked is **updated** with the given columns only;
- an id that is not in the map is **detached**.

Because only `position` is ever written, `target_sets`, `target_reps`, `rest_duration`, and `notes` are untouched on exercises that stay. `model.SyncWith` runs its own transaction (`relink`), so each rewrite is atomic; `Store` and `Update` add an outer `db.Transaction` because they combine a row write with a join-row write.

How each operation uses it:

| Operation | List handed to `rewritePositions` | Effect |
| --- | --- | --- |
| Assign | `append(current, newIDs…)` | `current` is already `0..n-1`, so new ids land at `len(current)`, `len(current)+1`, … |
| Remove | `current` minus the removed id | Remaining ids are renumbered |
| Reorder | the submitted permutation | Positions follow the submission |
| Form save (create/edit) | the submitted list as a whole | Adds new ids, detaches left-out ids, reorders survivors |

Duplicates are rejected in validation before any write; the composite unique `(workout_id, exercise_id)` index remains as the database-level backstop.

> Concurrent saves are last-writer-wins: each request rewrites the full position set in one transaction.

### 4.4 Validation

| Field | Rules |
| --- | --- |
| `name` | `Required`, `Max(255)`, plus the `systemWorkoutNameTaken` check (422 on `name`) |
| `description` | `Max(1000)` |
| `category` | `In(models.WorkoutCategories()...)` — `*models.WorkoutCategory`, so a null value is skipped by the non-implicit rule |
| `difficulty` | `Required`, `In(models.WorkoutDifficulties()...)` |
| `estimated_duration` | `Min(0)` (minutes) |
| `notes` | `Max(5000)` |
| `exercise_ids` (store/update) | `Max(100)`, then `systemExerciseIDs`: no repeats, system exercises only |
| `exercise_ids` (assign) | `Required`, `Max(100)`, `systemExerciseIDs`, then "already assigned" |
| `exercise_ids` (reorder) | `Max(100)`, then exact-permutation check |

Errors are reported with `web.Invalid("…", "…")`, which Inertia turns into `errors.<field>` on the form.

---

## 5. Frontend

### 5.1 Files

| File | Role |
| --- | --- |
| `resources/js/pages/Workouts/Index.tsx` | Paginated, filterable table of system workouts |
| `resources/js/pages/Workouts/Create.tsx` | Create page shell |
| `resources/js/pages/Workouts/Edit.tsx` | Edit page shell |
| `resources/js/pages/Workouts/Show.tsx` | Workout detail, assignment panel, sortable list |
| `resources/js/pages/Workouts/vocabulary.ts` | `labelFor` and `workoutDifficultyStyles` |
| `resources/js/components/WorkoutForm.tsx` | The scalar form + the exercise picker |
| `resources/js/components/WorkoutExercisePicker.tsx` | Add / remove / sort control used by create and edit |
| `resources/js/types/index.ts` | All `Workout*` and `ExerciseOption` types |
| `resources/js/layouts/DashboardLayout.tsx` | "Workouts" nav link, gated on `workouts.view` |
| `resources/js/pages/Dashboard.tsx` | "Training" card on the dashboard home page |

Pages resolve from `resources/js/pages/<Name>.tsx` by component name, e.g. `inertia.Render("Workouts/Show")`.

### 5.2 Types

Added to `resources/js/types/index.ts`:

`WorkoutDifficulty`, `WorkoutCategory`, `WorkoutSummary`, `WorkoutVocabulary` (`difficulties`, `categories`, `muscles`), `WorkoutFilters`, `WorkoutPaginator`, `WorkoutExerciseItem`, `WorkoutDetail`, `ExerciseOption`, `WorkoutIndexPageProps`, `WorkoutFormPageProps`, `WorkoutShowPageProps`.

Two fields are worth knowing:

- `WorkoutSummary.notes` — present because the edit form round-trips it.
- `WorkoutSummary.exercise_ids?` — present **only** on the edit form, which starts from the stored order. List rows omit it.

### 5.3 Index

Local `search` / `difficulty` / `category` state with a `requested` ref, applied through `router.get('/dashboard/workouts', params, { preserveState: true, preserveScroll: true })` on a 300 ms debounce (selects fire immediately). Columns: Name (links to the show page), Difficulty (badge via `workoutDifficultyStyles`), Category (`labelFor` or "—"), Duration (minutes or "—"), Exercises (`exercises_count`), Actions (Edit and `ConfirmDeleteButton`, each gated on its own ability). "Add workout" appears only with `workouts.create`. Pagination matches `Exercises/Index.tsx`.

### 5.4 Show

- Header, detail rows, and a back link to `/dashboard/workouts`.
- `ordered` state initialised from `workout.exercises` and re-synced from the props on every response, so the server's order always wins after a redirect.
- With `workouts.update`: an assignment panel whose search filters `exercise_options` client-side by name, by the stored `primary_muscle`, and by its label — excluding exercises already assigned — plus checkboxes and an "Add" button that posts the selection.
- The ordered list: each row shows its position, name, and muscle, and with `workouts.update` becomes `draggable` and offers `↑`, `↓`, and **Remove**. A drop or a button click calls `router.put('/dashboard/workouts/{uuid}/exercises', { exercise_ids }, { preserveScroll: true })`.
- `errors.exercise_ids` renders next to both the panel and the list.

### 5.5 Create and edit forms

`WorkoutForm` holds `name`, `description`, `category`, `difficulty`, `estimated_duration`, `notes`, and `exercise_ids` in `useForm`. The empty category value is sent as `""`, which the global `ConvertEmptyStrings` middleware turns into `nil`.

`WorkoutExercisePicker` is a controlled component (`value: string[]`, `onChange`) with two halves:

1. **Add exercises** — a search box over the system exercises not yet chosen; each row has an **Add** button that appends the id.
2. **Exercises in this workout** — the chosen ids in order, each row with a drag handle (`⠿`), its position, `↑`/`↓`, and **Remove**.

Reordering uses native HTML5 drag-and-drop (`onDragStart` stores the source index, `onDragOver` prevents the default, `onDrop` moves the item) — the same pattern as the show page and as Livewire's `wire:sortable`. No drag-and-drop dependency was added. `errors.exercise_ids` is shown under the list.

### 5.6 Navigation

- `DashboardLayout` gains a **Workouts** nav link after Exercises, rendered only when `can['workouts.view']`.
- `Dashboard.tsx` gains a permission-gated **Training** card with **Manage exercises** (`exercises.view`) and **Manage workouts** (`workouts.view`), following the existing "Access control" card pattern. The card renders when either ability is held.

---

## 6. Tests

`tests/feature/workouts_admin_test.go` — 18 feature tests:

| Test | Covers |
| --- | --- |
| `TestGuestsAreRedirectedFromWorkoutPages` | Guests are sent to `/login` |
| `TestUsersWithoutWorkoutPermissionAreForbidden` | 403 on all ten routes for a plain user |
| `TestWorkoutViewPermissionAllowsReadOnlyPages` | `workouts.view` reads but cannot mutate |
| `TestSuperAdminPassesEveryWorkoutRoute` | Full CRUD happy path as super-admin |
| `TestUsersCanStoreWorkouts` | Store writes `user_id NULL` and every scalar |
| `TestUsersCanUpdateWorkouts` | Rename and edit scalar fields |
| `TestUsersCanStoreWorkoutsWithExercises` | A created workout holds the submitted ids in order |
| `TestUsersCanUpdateWorkoutExercises` | Edit prop carries the stored order and the embedded workout still flattens; update drops, appends, reorders; kept targets survive; removed id detached |
| `TestWorkoutFormRejectsInvalidExerciseIDs` | Duplicate / unknown / custom id fail store and update; the form offers only system exercises |
| `TestUsersCanDestroyWorkouts` | Destroy cascades join rows and leaves the exercise |
| `TestDashboardWorkoutPagesHideCustomWorkouts` | A custom workout 404s on show, edit, update, delete, assign, remove, reorder and stays unchanged |
| `TestWorkoutValidationRejectsBadInput` | Invalid difficulty, invalid category, negative duration, duplicate system name |
| `TestWorkoutIndexSearchesFiltersAndPaginates` | Search, difficulty, category filters, page 2, query string kept in links |
| `TestWorkoutAssignExercises` | Appends in order; duplicate, unknown, and custom ids rejected |
| `TestWorkoutRemoveExercise` | Removal renumbers to `0..n-1`; a second removal is 404 |
| `TestWorkoutReorderExercises` | Persists, survives a reload, and rejects missing / extra / duplicate ids with 422 |
| `TestWorkoutReorderPreservesTargets` | A reorder leaves `target_sets` / `target_reps` alone |
| `TestDashboardGatesWorkoutsNavByPermission` | `can["workouts.view"]` only for a permitted user |

Local helpers: `workoutValues`, `workoutPath`, `workoutEditPath`, `workoutExercisesPath`, `workoutExercisePath`, `findWorkoutByName`, `syncWorkoutExercises`, `assertWorkoutOrder` (asserts both the order *and* that positions are `0..n-1`), `workoutNames`, `detailNames`. The tests reuse `grantUser` and `equalStrings` from the neighbouring test files.

Related coverage elsewhere: `TestAccessSeederIsIdempotent` (permission catalog), `TestTheDashboardSharesTheCanMap` (the shared `can` map), `TestDashboardGatesExercisesNavByPermission`.

---

## 7. Decisions and deviations from the plan

| # | Plan said | Built | Why |
| --- | --- | --- | --- |
| 1 | Modules `06`–`09` "are **not** implemented" | Corrected in the module doc (Dependencies, Excluded, Out of scope) and in `docs/workouts/README.md` (index, order, dependencies, checklist) | They *are* implemented: `handlers/customworkouts`, `handlers/customexercises`, the `routes/api.go` entries, and their tests |
| 2 | `WorkoutSummary` without `notes` | `notes: string \| null` added | The plan also required a `notes` form field; `Edit` sends the raw `models.Workout`, which has `notes`. Without it the field would silently clear on save |
| 3 | Search by `primary_muscle` *label*, but `WorkoutVocabulary` had no muscles | `muscles` added to `workoutVocabularyProp` / `WorkoutVocabulary`; a TypeScript-side `muscleLabel()` was dropped | One source of truth for labels, and it lets the plan's specified `labelFor` helper do the work instead of duplicating the server's `label()` |
| 4 | §3 required drag-and-drop **plus** up/down controls; Step 15 described only dragging | Both implemented; Step 15 now documents the controls | The plan was internally inconsistent |
| 5 | `Update MUST NOT` touch `Exercises`; create/edit excluded from exercise management | Create and edit manage the whole exercise list (requested after module 10) | User request. §2, §4, §6, Steps 03/05/12/14, §9, the acceptance criteria, and §10 of the plan were updated to match |
| 6 | Dashboard home page had no Exercises or Workouts links | Permission-gated "Training" card | Consistency with the Account / Access control / Equipment cards |

Nothing else in the plan changed: no migration, no model change, no public API change, no new dependency.

---

## 8. Verification

| Command | Result |
| --- | --- |
| `gofmt -l .` | clean |
| `go build ./...` | pass |
| `go vet ./...` | pass |
| `go test ./... -count=1` | pass (all feature tests) |
| `go run . route:list` | all ten dashboard routes listed |
| `npm run types:check` | pass |
| `npm run check` (format) | pass — all 41 files |
| `npm run build` | pass |

**Known environment issue:** the lint phase of `npm run check` cannot start on this machine. The bundled `node_modules/@tsrs/linux-x64-gnu/tsrs` binary requires GLIBC ≥ 2.34 and the host has 2.31, so it exits before analysing any file. This is unrelated to the application code — running the binary directly reproduces the failure.

---

## 9. Out of scope

- **Custom (user-owned) workouts.** Every dashboard query is `WhereNull("user_id")`, so a custom workout 404s on every sub-route and is never listed.
- **Per-exercise target configuration** (`target_sets`, `target_reps`, `rest_duration`, `notes`). The dashboard never edits these columns: new assignments write `NULL`, and reorder, removal, and the create/edit forms leave existing values alone.
- **The public read-only API** in `routes/api.go` / `handlers/workoutsapi`.
- **Migrations and model changes.**
- **Assigning custom exercises to a system workout.**
- **A drag-and-drop library.**
- **The custom-workout API modules `06`–`09`**, which are implemented and untouched.

## See also

- [`10-system-workout-admin-dashboard.md`](10-system-workout-admin-dashboard.md) — the original plan
- [`architecture.md`](architecture.md) — entities, ownership rules, and decisions
- [`data-model.md`](data-model.md) — columns, types, and derived fields
- [`README.md`](README.md) — module index and implementation order
