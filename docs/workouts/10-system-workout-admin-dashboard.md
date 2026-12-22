# Module 10 — System Workout Admin Dashboard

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

- **Module number:** 10
- **Module name:** System Workout Admin Dashboard
- **Purpose:** Add an administrator-only dashboard for creating, viewing, editing, deleting, and ordering the exercises of system workouts.
- **Dependencies:** Modules `01`–`09` (implemented). The custom-workout API modules `06`–`09` are implemented and out of scope: this module must not change them.
- **Expected result:** `GET /dashboard/workouts` and its sub-routes manage system workouts only. User-owned workouts are never editable or deletable through these routes. `go test ./...` and `npm run types:check` pass.

## 1. Objective

Provide an authenticated, permission-gated dashboard where an administrator can manage system workouts (`user_id IS NULL`) and the ordered exercises assigned to them.

## 2. Scope

Included:

- A `workouts` dashboard handler package (`handlers/workouts/`).
- Four new permissions: `workouts.view`, `workouts.create`, `workouts.update`, `workouts.delete`.
- Dashboard routes under `/dashboard/workouts` for list, create, show, edit, update, and delete.
- Sub-routes under `/dashboard/workouts/{workout}/exercises` for assign, remove, and reorder.
- Inertia pages `Workouts/Index`, `Workouts/Create`, `Workouts/Edit`, `Workouts/Show`, a `WorkoutForm` component with a `WorkoutExercisePicker` for adding, removing, and sorting exercises, and a workouts vocabulary helper.
- Feature tests for the dashboard.

Excluded:

- Custom (user-owned) workout management. Custom workouts MUST NOT be editable or deletable through this dashboard.
- Per-exercise target configuration (`target_sets`, `target_reps`, `rest_duration`, `notes`). No part of the dashboard edits join-row target columns: assigning from any page writes `NULL` targets, and reordering or removing never touches them.
- Any change to the public API (`routes/api.go`, `handlers/workoutsapi`).
- Any new database migration. The `workouts` and `workout_exercise` tables already satisfy this module.
- Any change to the custom-workout API modules `06`–`09`, which are already implemented.

## 3. Existing Architecture

Confirmed facts, verified against the repository.

### Models and data

- `models/workout.go` defines `Workout` (`ID uuid.UUID`, `UserID *int64`, `Name`, `Description`, `Category *WorkoutCategory`, `Difficulty`, `EstimatedDuration *int64`, `Notes`, `Exercises []WorkoutExercise`, `ExercisesCount *int`), `IsSystem()` (`UserID == nil`), `IsCustom()`, `WorkoutExerciseJoin`, `WorkoutExercise`, `WorkoutDifficulty`, `WorkoutCategory`, `WorkoutExerciseResource`, and `WorkoutResource`.
- `models/exercise.go` defines `Exercise` (`ID uuid.UUID`, `UserID *int64`, `Name`, `PrimaryMuscle`, `Equipment`, …) and `IsSystem()`/`IsCustom()`.
- `models/user.go` defines `User` and `CurrentUser(ctx)`.
- The `workouts` table (`database/migrations/0001_01_01_000011_create_workouts_table.go`) has a composite unique index `(user_id, name)`. The database does **not** enforce system-name uniqueness because `NULL` owners compare distinct. The exercises dashboard therefore enforces system-name uniqueness with an explicit `WhereNull("user_id")` query (`systemNameTaken` in `handlers/exercises/exercises.go`).
- The `workout_exercise` table (`database/migrations/0001_01_01_000012_create_workout_exercise_table.go`) has columns `workout_id`, `exercise_id`, `position` (integer, default 0), `target_sets`, `target_reps`, `rest_duration`, `notes`, and a composite unique index `(workout_id, exercise_id)` that prevents duplicate exercise assignment.

### Ordering

- Exercise display order is `workout_exercise.position` ascending (`model.Related[models.WorkoutExercise](&workout, "exercises").OrderBy("workout_exercise.position")`).
- Join rows are written with `model.SyncWith(ctx, &workout, "exercises", map[uuid.UUID]db.Values{...})`, where each `db.Values` may name any join-table column. Writing only `{"position": i}` performs a partial write that leaves `target_sets`, `target_reps`, `rest_duration`, and `notes` unchanged. See `go.laravel.com@v0.3.0/docs/model-relationships.md`, "Attaching and syncing join rows" and "Writing join-row columns".

### Seeder and public API

- `database/seeders/workouts.go` seeds three system workouts with ordered, configured exercises.
- `handlers/workoutsapi/workoutsapi.go` exposes read-only `GET /api/workouts` and `GET /api/workouts/{workout}`. This module does not change them.

### Authorization

- `access/access.go` defines permission name constants, `Catalog()` (the full permission list), `UIAbilities()`, `Gate()`, and `ShareAbilities()`.
- `database/seeders/access.go` seeds every name in `access.Catalog()` and grants them all to the `super-admin` role.
- `routes/web.go` wraps authenticated dashboard routes in `auth.Authenticate{}` and `web.MiddlewareFunc(access.ShareAbilities)`, and gates each resource with `access.Gate().Permissions(permission.Name(access.XxxYyy))`.
- The frontend receives abilities as the shared `can` prop (`Record<string, boolean>`), so new permission keys require no type change.

### Dashboard conventions (the closest analogue is exercises)

- `handlers/exercises/exercises.go` shows the full pattern: `indexFilters`, `option`, a `vocabulary()` helper, `pageProps`/`formProps`, `Paginate(r, r.Page(15))` with `.WithQueryString()`, `systemNameTaken`, `r.Validate[exerciseForm]()`, `db.Transaction`, `model.Sync`, `inertia.Flash(r, "toast", ...)`, `web.RedirectRoute("exercises.index")`, `web.Invalid("field", "message")`, and `model.Query[models.Exercise]().WhereNull("user_id")...FromRoute(r, "exercise")`.
- `handlers/equipment/equipment.go` shows the scalar-form update pattern (`equipmentForm` with an embedded `equipment models.Equipment` for uniqueness ignore) and `model.FromRoute[models.Equipment](r, "equipment")`.
- `handlers/users/users.go` shows `r.Validate[assignRolesForm]()` for a list-valued sub-resource form.
- `resources/js/pages/Exercises/*`, `resources/js/components/ExerciseForm.tsx`, `resources/js/components/ConfirmDeleteButton.tsx`, `resources/js/layouts/DashboardLayout.tsx`, and `resources/js/types/index.ts` define the frontend conventions. Pages are auto-resolved from `resources/js/pages/<Name>.tsx` by component name (e.g. `inertia.Render("Workouts/Index")`).

### Assumptions (verified as decisions, not framework gaps)

- Exercise assignment targets (`target_sets` and friends) are out of scope for this dashboard. Assigning an exercise writes `NULL` target columns; reordering and removal never touch target columns.
- Administrators may assign only system exercises (`user_id IS NULL`) to a system workout. A user's private custom exercise MUST NOT be assignable to a public system workout.
- No drag-and-drop library is installed (`package.json`). The sortable interface uses native HTML5 drag-and-drop plus up/down controls, with no new dependency.

## 4. Functional Requirements

### A. System Workout Management

An administrator with the matching permission MUST be able to:

1. View a paginated list of system workouts.
2. View an individual system workout.
3. Create a system workout together with an ordered list of exercises.
4. Edit a system workout's scalar fields and replace its ordered exercise list in one submission.
5. Delete a system workout.

Only workouts with `user_id IS NULL` are in scope. User-owned workouts MUST NOT be editable or deletable through these operations.

The create and edit forms are the second place exercises are managed. They submit the whole list, so one save adds the new ids, drops the ones left out, and writes the submitted order.

### B. Exercise Assignment

An administrator MUST be able to:

1. View the exercises assigned to a system workout, in order.
2. Search and select existing system exercises.
3. Assign selected exercises to a workout.
4. Remove assigned exercises.
5. Prevent duplicate exercise assignments.

Assignment MUST reuse existing exercise records. It MUST NOT create new exercise records.

### C. Sortable Exercise Order

An administrator MUST be able to reorder the exercises assigned to a workout.

1. The workout page MUST provide a sortable interface.
2. The resulting order MUST be persisted.
3. The order MUST be preserved after a page reload.
4. Each assigned exercise MUST have a deterministic position.
5. The server MUST reject duplicate or conflicting positions.
6. Reorder requests MUST be validated on the server.

The persisted `position` column MUST be authoritative. Client-side ordering alone is insufficient.

## 5. Data Model and Relationships

No schema change is required.

- A system workout is a `workouts` row with `user_id IS NULL`.
- `workout_exercise` links a workout to an exercise and stores `position`. The composite unique `(workout_id, exercise_id)` index prevents duplicate assignment at the database layer.
- The dashboard maintains the invariant that a workout's positions are exactly `0, 1, …, n-1` in display order. Assign appends new exercises at the next indexes; remove and reorder rewrite positions via `SyncWith` so the invariant always holds. This makes every position deterministic and collision-free.
- `exercise_count` is derived with `WithCount("exercises")` (fills `Workout.ExercisesCount`). It is not stored.

## 6. Authorization and Validation

### Permissions

Add four permission names to `access/access.go` and to `Catalog()`:

- `WorkoutsView = "workouts.view"`
- `WorkoutsCreate = "workouts.create"`
- `WorkoutsUpdate = "workouts.update"`
- `WorkoutsDelete = "workouts.delete"`

`seedAccess` then creates and grants them automatically; `ShareAbilities` shares them as `can["workouts.*"]`.

### Route middleware

Every `/dashboard/workouts` route MUST carry the matching permission middleware:

- list and show → `workouts.view`
- create form and store → `workouts.create`
- edit form and update → `workouts.update`
- destroy → `workouts.delete`
- assign, remove, reorder → `workouts.update`

### Validation rules

- `name`: required, max 255, and unique among system workouts (via a `systemWorkoutNameTaken` helper mirroring `systemNameTaken`).
- `description`: max 1000.
- `category`: optional; when present, one of `models.WorkoutCategories()`.
- `difficulty`: required; one of `models.WorkoutDifficulties()`.
- `estimated_duration`: min 0 (minutes).
- `notes`: max 5000.
- `exercise_ids` (store and update): max 100; each ID must be a system exercise and must not repeat. The list is the workout's whole exercise set: a new ID appends, a left-out ID removes, and the submitted order is the persisted order.
- `exercise_ids` (assign): required, max 100; each ID must be a system exercise and must not already be assigned.
- `exercise_ids` (reorder): max 100; the submitted list must be a permutation of the workout's current exercise IDs (same length, no duplicates, no missing, no extras).

## 7. Implementation Steps

### Step 01 — Add workout permissions

- **Step number:** 1
- **Objective:** The `workouts.*` permission names exist and are seeded and shared.
- **Action:** Add the four constants from section 6 to the `const` block in `access/access.go`, and add the four names to the `Catalog()` slice.
- **Files:** Modify `access/access.go`.
- **Technical specification:** Exact names from section 6. Append the four names after the `Exercises*` entries in `Catalog()`.
- **Dependencies:** None.
- **Verification:** `go build ./...`, then `go test ./tests/feature -run TestAccessSeederIsIdempotent`.
- **Completion condition:** Build passes and the idempotency test still passes (it asserts `len(grants) == len(access.Catalog())`).

### Step 02 — Create the workouts handler with shared helpers and the list handler

- **Step number:** 2
- **Objective:** A new `workouts` package exists with the form struct, rules, uniqueness helper, vocabulary, shared props, and `Index`.
- **Action:** Create `handlers/workouts/workouts.go` (package `workouts`) containing:

  - `workoutForm` with fields `Name string`, `Description *string`, `Category *models.WorkoutCategory`, `Difficulty string`, `EstimatedDuration *int64`, `Notes *string`.
  - `func (f *workoutForm) Rules() validation.Rules` returning the `validation.For` rules from section 6.
  - `func systemWorkoutNameTaken(r *web.Request, name string, workout *models.Workout) (bool, error)` mirroring `systemNameTaken` in `handlers/exercises/exercises.go`, querying `model.Query[models.Workout]().WhereNull("user_id").Where("name", "=", name).When(workout != nil, ...)`.Exists(r)`.
  - `type option struct { Value, Label string }` (package-local; the exercises package's `option` is not exported).
  - `type workoutVocabularyProp struct { Difficulties []option; Categories []option; Muscles []option }` and `func workoutVocabulary() workoutVocabularyProp` using `models.WorkoutDifficulties()`, `models.WorkoutCategories()`, and `models.Muscles()` with `.Label()`. `Muscles` supplies the `primary_muscle` labels the show page renders and searches.
  - `type indexFilters struct { Search, Difficulty, Category string }`.
  - `func pageProps(r *web.Request) (inertia.Props, *web.Response)` mirroring `handlers/exercises/exercises.go`.
  - `func Index(r *web.Request) *web.Response` querying `model.Query[models.Workout]().WhereNull("user_id")` with `When` filters for `search` (`name like`), `difficulty`, and `category`, then `.WithCount("exercises").OrderBy("name").Paginate(r, r.Page(15))`. Set props `workouts` (`paginator.WithQueryString()`), `filters`, and `vocabulary`, then `inertia.Render("Workouts/Index", props)`.

- **Files:** Create `handlers/workouts/workouts.go`. Inspect `handlers/exercises/exercises.go` and `handlers/equipment/equipment.go`.
- **Technical specification:** Match the exercises handler's structure and imports. The form's `category` uses `*models.WorkoutCategory` (optional), so a null category is skipped by `rule.In` (the framework skips non-implicit rules on null fields).
- **Dependencies:** Step 01.
- **Verification:** `go build ./...`.
- **Completion condition:** Build passes.

### Step 03 — Implement `Create` and `Store`

- **Step number:** 3
- **Objective:** Administrators can create an empty system workout.
- **Action:** Add to `handlers/workouts/workouts.go`:

  - `func Create(r *web.Request) *web.Response` rendering `Workouts/Create` with `exerciseProps`, so the form receives `exercise_options` and `vocabulary`.
  - `func Store(r *web.Request) *web.Response` doing: `r.Validate[workoutForm]()`; on error `web.Fail(err)`. Check `systemExerciseIDs(r, form.ExerciseIDs)` and return its failure. Check `systemWorkoutNameTaken(r, form.Name, nil)`; if taken return `web.Invalid("name", "A workout with that name already exists.")`. Build `models.Workout{Name, Description, Category, Difficulty: models.WorkoutDifficulty(form.Difficulty), EstimatedDuration, Notes}` (leave `UserID` nil). Inside `db.Transaction`, `model.Create` the workout and then `rewritePositions(ctx, &workout, form.ExerciseIDs)` when the list is not empty; on `db.IsUniqueViolation` return `web.Invalid("name", "That name is already in use.")`. `inertia.Flash(r, "toast", "Workout created.")` and `web.RedirectRoute("workouts.index")`.

- **Files:** Modify `handlers/workouts/workouts.go`.
- **Technical specification:** Mirror `Store` in `handlers/exercises/exercises.go`, but wrap the create and the join-row write in one transaction instead of syncing equipment. A new workout's exercises are exactly the submitted list, in the submitted order.
- **Dependencies:** Step 02.
- **Verification:** `go build ./...`.
- **Completion condition:** Build passes.

### Step 04 — Implement `Show`

- **Step number:** 4
- **Objective:** Administrators can view a system workout with its ordered exercises and a list of assignable system exercises.
- **Action:** Add to `handlers/workouts/workouts.go`:

  - `func exerciseProps(r *web.Request) (inertia.Props, *web.Response)` that returns `pageProps`, plus `exercise_options` (all system exercises ordered by name: `model.Query[models.Exercise]().WhereNull("user_id").OrderBy("name").Get(r)`) and `vocabulary`.
  - `func Show(r *web.Request) *web.Response` loading `model.Query[models.Workout]().WhereNull("user_id").WithCount("exercises").WithQuery("exercises", func(q *model.Builder[models.WorkoutExercise]) *model.Builder[models.WorkoutExercise] { return q.OrderBy("workout_exercise.position").With("equipment") }).FromRoute(r, "workout")`; set `workout` to `models.NewWorkoutResource(workout)` and `inertia.Render("Workouts/Show", props)`.

- **Files:** Modify `handlers/workouts/workouts.go`.
- **Technical specification:** Mirror `Show` in `handlers/workoutsapi/workoutsapi.go` and the exercises `Show` prop wiring. `NewWorkoutResource` includes the nested ordered `exercises` (each with `position` and flattened exercise fields) and `exercise_count`.
- **Dependencies:** Step 02.
- **Verification:** `go build ./...`.
- **Completion condition:** Build passes.

### Step 05 — Implement `Edit` and `Update`

- **Step number:** 5
- **Objective:** Administrators can edit a system workout's scalar fields.
- **Action:** Add to `handlers/workouts/workouts.go`:

  - `func Edit(r *web.Request) *web.Response` loading the system workout with `model.Query[models.Workout]().WhereNull("user_id").FromRoute(r, "workout")`, reading its ordered ids with `orderedExerciseIDs`, then rendering `Workouts/Edit` with `exerciseProps` and `workout` (a `workoutFormView` that embeds the raw `models.Workout` and adds `exercise_ids`).
  - `func Update(r *web.Request) *web.Response` doing: load the system workout; `form, err := r.Validate[workoutForm]()`; on error `web.Fail(err)`. Check `systemExerciseIDs(r, form.ExerciseIDs)` and return its failure. Check `systemWorkoutNameTaken(r, form.Name, &workout)`; if taken return `web.Invalid("name", ...)`. Assign the scalar fields to `workout`; inside `db.Transaction`, `model.Save` and then `rewritePositions(ctx, &workout, form.ExerciseIDs)`; on `db.IsUniqueViolation` return `web.Invalid("name", "That name is already in use.")`. `inertia.Flash(r, "toast", "Workout updated.")` and `web.RedirectRoute("workouts.index")`.

- **Files:** Modify `handlers/workouts/workouts.go`.
- **Technical specification:** Mirror `Update` in `handlers/exercises/exercises.go` (which passes the loaded row to `systemNameTaken`). `rewritePositions` writes only `position`, so an exercise that stays keeps its targets, an id left out is detached, and a new id is appended.
- **Dependencies:** Step 02.
- **Verification:** `go build ./...`.
- **Completion condition:** Build passes.

### Step 06 — Implement `Destroy`

- **Step number:** 6
- **Objective:** Administrators can delete a system workout; its join rows cascade.
- **Action:** Add `func Destroy(r *web.Request) *web.Response` that loads the system workout with `model.Query[models.Workout]().WhereNull("user_id").FromRoute(r, "workout")`, calls `model.Delete(r, &workout)`, flashes `"Workout deleted."`, and returns `web.RedirectRoute("workouts.index")`.
- **Files:** Modify `handlers/workouts/workouts.go`.
- **Technical specification:** Mirror `Destroy` in `handlers/exercises/exercises.go`. The `workout_exercise.workout_id` foreign key uses `CascadeOnDelete`, so join rows are removed automatically.
- **Dependencies:** Step 02.
- **Verification:** `go build ./...`.
- **Completion condition:** Build passes.

### Step 07 — Add the exercise-order helpers

- **Step number:** 7
- **Objective:** Shared helpers exist to read and rewrite the ordered exercise IDs of a workout.
- **Action:** Add to `handlers/workouts/workouts.go`:

  - `func orderedExerciseIDs(r *web.Request, workout *models.Workout) ([]uuid.UUID, error)` that loads `model.Related[models.WorkoutExercise](workout, "exercises").OrderBy("workout_exercise.position").Get(r)` and returns `[]uuid.UUID{exercises[i].ID}` (the embedded `Exercise` ID).
  - `func rewritePositions(r *web.Request, workout *models.Workout, ids []uuid.UUID) error` that builds `links := map[uuid.UUID]db.Values{}` with `links[id] = db.Values{"position": i}` and calls `model.SyncWith(r, workout, "exercises", links)`, returning its error.

- **Files:** Modify `handlers/workouts/workouts.go`.
- **Technical specification:** `rewritePositions` writes only `position`, preserving `target_sets`, `target_reps`, `rest_duration`, and `notes`. `SyncWith` is atomic, so no outer transaction is required for these single writes.
- **Dependencies:** Step 02.
- **Verification:** `go build ./...`.
- **Completion condition:** Build passes.

### Step 08 — Implement exercise assignment

- **Step number:** 8
- **Objective:** Administrators can assign existing system exercises to a system workout.
- **Action:** Add to `handlers/workouts/workouts.go`:

  - `type assignForm struct { ExerciseIDs []uuid.UUID json:"exercise_ids" }` with `Rules()` using `validation.For(f, rule.Field(&f.ExerciseIDs, rule.Required, rule.Max(100)))`.
  - `func AssignExercises(r *web.Request) *web.Response` doing:

    1. Load the system workout: `model.Query[models.Workout]().WhereNull("user_id").FromRoute(r, "workout")`.
    2. `form, err := r.Validate[assignForm]()`; on error `web.Fail(err)`.
    3. `current, err := orderedExerciseIDs(r, &workout)`; on error `web.Fail(err)`.
    4. Build `existing := map[uuid.UUID]bool{}` from `current`.
    5. Build `seen := map[uuid.UUID]bool{}`. For each `id` in `form.ExerciseIDs`: if `seen[id]` return `web.Invalid("exercise_ids", "The exercise is listed more than once.")`; set `seen[id] = true`; if `existing[id]` return `web.Invalid("exercise_ids", "The exercise is already assigned to this workout.")`; query `model.Query[models.Exercise]().Where("id", "=", id).WhereNull("user_id").Exists(r)` and if not exists return `web.Invalid("exercise_ids", "The selected exercise is invalid.")`.
    6. `rewritePositions(r, &workout, append(current, form.ExerciseIDs...))`; on error `web.Fail(err)`.
    7. `inertia.Flash(r, "toast", "Exercises added.")` and `web.RedirectRoute("workouts.show", "workout", workout.ID)`.

- **Files:** Modify `handlers/workouts/workouts.go`.
- **Technical specification:** `append` places new exercises at positions `len(current)`, `len(current)+1`, … because `current` is already `0..n-1`.
- **Dependencies:** Step 07.
- **Verification:** `go build ./...`.
- **Completion condition:** Build passes.

### Step 09 — Implement exercise removal

- **Step number:** 9
- **Objective:** Administrators can remove an assigned exercise from a system workout.
- **Action:** Add `func RemoveExercise(r *web.Request) *web.Response` doing:

  1. Load the system workout: `model.Query[models.Workout]().WhereNull("user_id").FromRoute(r, "workout")`.
  2. Load the exercise: `model.FromRoute[models.Exercise](r, "exercise")` (returns 404 for an unknown UUID).
  3. `current, err := orderedExerciseIDs(r, &workout)`; on error `web.Fail(err)`.
  4. Build `next` by copying `current` and omitting `exercise.ID`. If `exercise.ID` is not found, return `web.Abort(404)`.
  5. `rewritePositions(r, &workout, next)`; on error `web.Fail(err)`.
  6. `inertia.Flash(r, "toast", "Exercise removed.")` and `web.RedirectRoute("workouts.show", "workout", workout.ID)`.

- **Files:** Modify `handlers/workouts/workouts.go`.
- **Technical specification:** Rebuilding `next` and rewriting positions keeps positions compact (`0..n-1`) after removal.
- **Dependencies:** Step 07.
- **Verification:** `go build ./...`.
- **Completion condition:** Build passes.

### Step 10 — Implement reorder

- **Step number:** 10
- **Objective:** Administrators can persist a new exercise order, validated on the server.
- **Action:** Add to `handlers/workouts/workouts.go`:

  - `type reorderForm struct { ExerciseIDs []uuid.UUID json:"exercise_ids" }` with `Rules()` using `validation.For(f, rule.Field(&f.ExerciseIDs, rule.Max(100)))`.
  - `func ReorderExercises(r *web.Request) *web.Response` doing:

    1. Load the system workout: `model.Query[models.Workout]().WhereNull("user_id").FromRoute(r, "workout")`.
    2. `form, err := r.Validate[reorderForm]()`; on error `web.Fail(err)`.
    3. `current, err := orderedExerciseIDs(r, &workout)`; on error `web.Fail(err)`.
    4. If `len(form.ExerciseIDs) != len(current)`, return `web.Invalid("exercise_ids", "The exercise order does not match the workout.")`.
    5. Build `set := map[uuid.UUID]bool{}` from `current`. For each `id` in `form.ExerciseIDs`, if `!set[id]` return `web.Invalid("exercise_ids", "The exercise order does not match the workout.")`. Also detect duplicates with a `seen` map and return `web.Invalid("exercise_ids", "The exercise is listed more than once.")`.
    6. `rewritePositions(r, &workout, form.ExerciseIDs)`; on error `web.Fail(err)`.
    7. `inertia.Flash(r, "toast", "Exercise order updated.")` and `web.RedirectRoute("workouts.show", "workout", workout.ID)`.

- **Files:** Modify `handlers/workouts/workouts.go`.
- **Technical specification:** Steps 4 and 5 together enforce that the submitted list is an exact permutation of the current exercises, rejecting duplicates, missing, and extra IDs.
- **Dependencies:** Step 07.
- **Verification:** `go build ./...`.
- **Completion condition:** Build passes.

### Step 11 — Register the dashboard routes

- **Step number:** 11
- **Objective:** The workout dashboard routes are reachable and permission-gated.
- **Action:** Modify `routes/web.go`:

  - Add the import `"app/handlers/workouts"`.
  - Inside the authenticated group (after the exercises routes), add a `workoutGate := access.Gate()` and a `workoutRoutes := route.Prefix("/dashboard/workouts")` block registering:

    | Method | Path | Handler | Name | Permission |
    | --- | --- | --- | --- | --- |
    | GET | `""` | `workouts.Index` | `workouts.index` | `WorkoutsView` |
    | GET | `/create` | `workouts.Create` | `workouts.create` | `WorkoutsCreate` |
    | POST | `""` | `workouts.Store` | `workouts.store` | `WorkoutsCreate` |
    | GET | `/{workout}` | `workouts.Show` | `workouts.show` | `WorkoutsView` |
    | GET | `/{workout}/edit` | `workouts.Edit` | `workouts.edit` | `WorkoutsUpdate` |
    | PUT | `/{workout}` | `workouts.Update` | `workouts.update` | `WorkoutsUpdate` |
    | DELETE | `/{workout}` | `workouts.Destroy` | `workouts.destroy` | `WorkoutsDelete` |
    | POST | `/{workout}/exercises` | `workouts.AssignExercises` | `workouts.exercises.assign` | `WorkoutsUpdate` |
    | DELETE | `/{workout}/exercises/{exercise}` | `workouts.RemoveExercise` | `workouts.exercises.remove` | `WorkoutsUpdate` |
    | PUT | `/{workout}/exercises` | `workouts.ReorderExercises` | `workouts.exercises.reorder` | `WorkoutsUpdate` |

  - Each route appends `.Middleware(workoutGate.Permissions(permission.Name(access.Xxx)))` exactly as the existing exercise routes do.

- **Files:** Modify `routes/web.go`.
- **Technical specification:** Match the existing `exerciseRoutes` block's structure and naming.
- **Dependencies:** Steps 02–10.
- **Verification:** `go build ./...`, then `go run . route:list` and confirm all ten routes appear.
- **Completion condition:** Build passes and the routes are listed.

### Step 12 — Add TypeScript types and the workouts vocabulary helper

- **Step number:** 12
- **Objective:** The frontend has types and label/difficulty helpers for workouts.
- **Action:**

  - Modify `resources/js/types/index.ts` to add:

    - `export type WorkoutDifficulty = 'beginner' | 'intermediate' | 'advanced';`
    - `export type WorkoutCategory = 'strength' | 'hypertrophy' | 'endurance' | 'power' | 'cardio' | 'mobility' | 'flexibility' | 'functional_fitness' | 'rehabilitation' | 'conditioning' | 'sport_specific' | 'mixed';`
    - `export interface WorkoutSummary { id: string; name: string; description: string | null; category: WorkoutCategory | null; difficulty: WorkoutDifficulty; estimated_duration: number | null; notes: string | null; exercise_ids?: string[]; exercises_count: number | null; }` — `notes` is part of the summary because the edit form round-trips it, and `exercise_ids` is present only on the edit form, which starts from the stored order.
    - `export interface WorkoutVocabulary { difficulties: VocabularyOption[]; categories: VocabularyOption[]; muscles: VocabularyOption[]; }`
    - `export interface WorkoutFilters { search: string; difficulty: string; category: string; }`
    - `export interface WorkoutPaginator { data: WorkoutSummary[]; links: PaginatorLink[]; current_page: number; last_page: number; total: number; per_page: number; }`
    - `export interface WorkoutExerciseItem { uuid: string; name: string; primary_muscle: Muscle; position: number; target_sets: number | null; target_reps: number | null; rest_duration: number | null; notes: string | null; }`
    - `export interface WorkoutDetail { uuid: string; is_custom: boolean; name: string; description: string | null; category: WorkoutCategory | null; difficulty: WorkoutDifficulty; estimated_duration: number | null; notes: string | null; exercise_count: number | null; exercises: WorkoutExerciseItem[]; created_at: string; updated_at: string; }`
    - `export interface ExerciseOption { id: string; name: string; primary_muscle: Muscle; }`
    - `export interface WorkoutIndexPageProps extends SharedPageProps { workouts: WorkoutPaginator; filters: WorkoutFilters; vocabulary: WorkoutVocabulary; }`
    - `export interface WorkoutFormPageProps extends SharedPageProps { vocabulary: WorkoutVocabulary; exercise_options: ExerciseOption[]; workout?: WorkoutSummary; }`
    - `export interface WorkoutShowPageProps extends SharedPageProps { workout: WorkoutDetail; exercise_options: ExerciseOption[]; vocabulary: WorkoutVocabulary; }`

  - Create `resources/js/pages/Workouts/vocabulary.ts` exporting `labelFor` (same as `Exercises/vocabulary.ts`) and `workoutDifficultyStyles: Record<WorkoutDifficulty, string>` mapping `beginner` to a green badge, `intermediate` to an amber badge, and `advanced` to a red badge (copy the Tailwind classes from `Exercises/vocabulary.ts` `difficultyStyles`).

- **Files:** Modify `resources/js/types/index.ts`. Create `resources/js/pages/Workouts/vocabulary.ts`.
- **Technical specification:** Reuse the existing `VocabularyOption`, `PaginatorLink`, `Muscle`, and `SharedPageProps` types. `WorkoutSummary.id` and `WorkoutDetail.uuid` are strings because UUIDs serialize as strings.
- **Dependencies:** Step 11 (types must match the props the handlers set).
- **Verification:** `npm run types:check`.
- **Completion condition:** Typecheck passes.

### Step 13 — Implement the `Workouts/Index` page

- **Step number:** 13
- **Objective:** Administrators can list, filter, and paginate system workouts.
- **Action:** Create `resources/js/pages/Workouts/Index.tsx` mirroring `resources/js/pages/Exercises/Index.tsx`:

  - Receive `{ appName, user, can, workouts, filters, vocabulary }`.
  - Keep local `search`, `difficulty`, `category` state and a `requested` ref, and apply filters via `router.get('/dashboard/workouts', params, { preserveState: true, preserveScroll: true })` with a 300 ms debounce (copy the exercises `Index` filter logic).
  - Render the "Add workout" button when `can['workouts.create']`, linking to `/dashboard/workouts/create`.
  - Render a table with columns Name (link to `/dashboard/workouts/{id}`), Difficulty (badge via `workoutDifficultyStyles` and `labelFor`), Category (`labelFor` or "—"), Duration (`estimated_duration` minutes or "—"), Exercises (`exercises_count`), and Actions (Edit when `can['workouts.update']`; `ConfirmDeleteButton` to `/dashboard/workouts/{id}` when `can['workouts.delete']`).
  - Render the pagination nav exactly as the exercises `Index`.

- **Files:** Create `resources/js/pages/Workouts/Index.tsx`. Inspect `resources/js/pages/Exercises/Index.tsx`.
- **Technical specification:** Use the same Tailwind classes and table markup as `Exercises/Index.tsx`.
- **Dependencies:** Step 12.
- **Verification:** `npm run types:check`.
- **Completion condition:** Typecheck passes.

### Step 14 — Implement the `Workouts/Create` and `Workouts/Edit` pages and the `WorkoutForm` component

- **Step number:** 14
- **Objective:** Administrators can create and edit workout scalar fields and set the workout's ordered exercises.
- **Action:**

  - Create `resources/js/components/WorkoutForm.tsx` mirroring `resources/js/components/ExerciseForm.tsx` but with fields `name` (text), `description` (textarea), `category` (optional select over `vocabulary.categories` with an empty "No category" option), `difficulty` (required select over `vocabulary.difficulties`), `estimated_duration` (number input), `notes` (textarea), and `exercise_ids` (the picker below). On submit, `post('/dashboard/workouts')` when creating or `put('/dashboard/workouts/{workout.id}')` when editing. Map the empty category select value to `null` in `data.category`. Seed `exercise_ids` from `workout.exercise_ids` when editing, otherwise from an empty list.
  - Create `resources/js/components/WorkoutExercisePicker.tsx`: a searchable list of the `exercise_options` not yet chosen, each row with an `Add` button that appends the id, above an ordered list of the chosen ids carrying a drag handle, `↑`/`↓` controls, and a `Remove` button. Dragging uses native HTML5 drag-and-drop, like the show page and like Livewire's sortable list, and every change calls `onChange` with the new id order. Show `errors.exercise_ids` beneath the list.
  - Create `resources/js/pages/Workouts/Create.tsx` rendering `WorkoutForm` inside `DashboardLayout`, with the shared props, `vocabulary`, and `exercise_options`.
  - Create `resources/js/pages/Workouts/Edit.tsx` rendering `WorkoutForm` with the `workout` prop, inside `DashboardLayout`.

- **Files:** Create `resources/js/components/WorkoutForm.tsx`, `resources/js/pages/Workouts/Create.tsx`, `resources/js/pages/Workouts/Edit.tsx`. Inspect `resources/js/components/ExerciseForm.tsx` and `resources/js/pages/Exercises/Create.tsx`/`Edit.tsx`.
- **Technical specification:** Use the `useForm` hook and the same `fieldClass`/`FieldError` conventions as `ExerciseForm.tsx`.
- **Dependencies:** Step 12.
- **Verification:** `npm run types:check`.
- **Completion condition:** Typecheck passes.

### Step 15 — Implement the `Workouts/Show` page with sortable exercises

- **Step number:** 15
- **Objective:** Administrators can view a workout, search and assign exercises, remove exercises, and reorder them.
- **Action:** Create `resources/js/pages/Workouts/Show.tsx`:

  - Receive `{ appName, user, can, workout, exercise_options, vocabulary }`.
  - Render the workout header (name, description, difficulty badge, category, duration) and a back link to `/dashboard/workouts`, mirroring `Exercises/Show.tsx`.
  - Maintain `ordered` state initialized from `workout.exercises`.
  - When `can['workouts.update']`, render an assignment panel: a search input that filters `exercise_options` client-side by name (case-insensitive substring) and by `primary_muscle` label, excluding exercises already in `ordered`; checkboxes to select multiple; an "Add" button disabled while no selection. On click, call `router.post(`/dashboard/workouts/${workout.uuid}/exercises`, { exercise_ids: selectedIds }, { preserveScroll: true })`.
  - Render the ordered exercise list. Each row shows the exercise name (and primary muscle), its position, and, when `can['workouts.update']`, a "Remove" button calling `router.delete(`/dashboard/workouts/${workout.uuid}/exercises/${item.uuid}`, { preserveScroll: true })`.
  - Make each row `draggable` when `can['workouts.update']`. On `onDragStart` store the source index; on `onDragOver` call `event.preventDefault()`; on `onDrop` move the item from the source index to the target index in `ordered`, then call `router.put(`/dashboard/workouts/${workout.uuid}/exercises`, { exercise_ids: ordered.map((item) => item.uuid) }, { preserveScroll: true })`.
  - Give each row `↑` and `↓` controls when `can['workouts.update']`, disabled at the first and last position, that move the row one place and persist through the same `PUT` as a drop, so the order can change without dragging.
  - Render `errors` from `usePage().props.errors` (notably `errors.exercise_ids`) near the assignment panel and the list.

- **Files:** Create `resources/js/pages/Workouts/Show.tsx`. Inspect `resources/js/pages/Exercises/Show.tsx` and `resources/js/components/ConfirmDeleteButton.tsx`.
- **Technical specification:** The server redirects back to `workouts.show` after each mutation, so the authoritative order re-renders after a reload. No drag-and-drop dependency is added.
- **Dependencies:** Step 12.
- **Verification:** `npm run types:check`.
- **Completion condition:** Typecheck passes.

### Step 16 — Add the Workouts navigation link

- **Step number:** 16
- **Objective:** The dashboard navigation exposes the Workouts link to permitted administrators.
- **Action:** In `resources/js/layouts/DashboardLayout.tsx`, add a nav `Link` to `/dashboard/workouts` labelled "Workouts", shown only when `can['workouts.view']`, placed after the Exercises link.
- **Files:** Modify `resources/js/layouts/DashboardLayout.tsx`.
- **Technical specification:** Copy the existing Exercises nav `Link` block and change its `href` and label.
- **Dependencies:** Step 01.
- **Verification:** `npm run types:check`.
- **Completion condition:** Typecheck passes.

### Step 17 — Add automated tests

- **Step number:** 17
- **Objective:** Feature tests cover authorization, CRUD, assignment, removal, reorder, and ordering persistence.
- **Action:** Create `tests/feature/workouts_admin_test.go` (package `feature_test`) with the tests in section 9, reusing the helpers `grantUser`, `equalStrings`, and the `factories.Workout` / `factories.Exercise` factories. Add a `workoutValues(name string) url.Values` helper analogous to `exerciseValues` returning `name`, `description`, `category`, `difficulty`, `estimated_duration`, and `notes`.
- **Files:** Create `tests/feature/workouts_admin_test.go`. Inspect `tests/feature/exercises_test.go` and `tests/feature/access_test.go`.
- **Technical specification:** Use `client.Seed("access")`, `grantUser(client, access.WorkoutsView, ...)`, and `permission.AssignRole` for the super-admin path exactly as `exercises_test.go` does.
- **Dependencies:** Step 11.
- **Verification:** `go test ./tests/feature -run Workout`.
- **Completion condition:** All new tests pass.

### Step 18 — Verify the complete workflow

- **Step number:** 18
- **Objective:** The full application builds, vets, tests, and typechecks.
- **Action:** Run `go build ./...`, `go vet ./...`, `gofmt -w .`, `go test ./...`, `npm run types:check`, `npm run check`, and `npm run build`.
- **Files:** None (verification only).
- **Technical specification:** Fix any failures reported by these commands without changing out-of-scope code.
- **Dependencies:** Steps 01–17.
- **Verification:** All listed commands.
- **Completion condition:** Every command exits successfully.

## 8. Acceptance Criteria

- [ ] `access/access.go` defines `workouts.view`, `workouts.create`, `workouts.update`, `workouts.delete` and lists them in `Catalog()`.
- [ ] `handlers/workouts/workouts.go` provides `Index`, `Create`, `Store`, `Show`, `Edit`, `Update`, `Destroy`, `AssignExercises`, `RemoveExercise`, and `ReorderExercises`.
- [ ] Every `/dashboard/workouts` route is permission-gated and scoped to `WhereNull("user_id")`.
- [ ] `GET /dashboard/workouts` lists only system workouts, paginated, with search, difficulty, and category filters and `exercises_count`.
- [ ] `GET /dashboard/workouts/{workout}` shows the workout with its exercises in `position` order and the assignable system-exercise options.
- [ ] `POST /dashboard/workouts` creates a system workout with its submitted exercises in order; a duplicate system name returns a `name` error, and a duplicate, unknown, or custom exercise id returns an `exercise_ids` error.
- [ ] `PUT /dashboard/workouts/{workout}` updates scalar fields and replaces the exercise set: kept exercises keep their targets and take the new positions, left-out exercises are detached, and new exercises are appended.
- [ ] `GET /dashboard/workouts/create` and `/dashboard/workouts/{workout}/edit` offer a searchable, drag-sortable exercise picker that submits `exercise_ids` with the form.
- [ ] `DELETE /dashboard/workouts/{workout}` deletes the workout and cascades to its join rows; exercises remain.
- [ ] `POST /dashboard/workouts/{workout}/exercises` appends existing system exercises in order; duplicates, unknown exercises, and custom exercises are rejected.
- [ ] `DELETE /dashboard/workouts/{workout}/exercises/{exercise}` removes one exercise and renumbers the rest.
- [ ] `PUT /dashboard/workouts/{workout}/exercises` persists the new order and rejects non-permutations.
- [ ] The persisted order survives a page reload (positions are `0..n-1` in display order).
- [ ] User-owned workouts return `404` for show, edit, update, delete, assign, remove, and reorder.
- [ ] `go build ./...`, `go vet ./...`, `go test ./...`, `npm run types:check`, `npm run check`, and `npm run build` pass.

## 9. Testing Requirements

File: `tests/feature/workouts_admin_test.go`.

- `TestGuestsAreRedirectedFromWorkoutPages` — guest GETs to `/dashboard/workouts`, `/dashboard/workouts/create`, `/dashboard/workouts/{uuid}`, and `/dashboard/workouts/{uuid}/edit` redirect to `/login`.
- `TestUsersWithoutWorkoutPermissionAreForbidden` — a plain user gets `403` on index, create, store, show, edit, update, destroy, assign, remove, and reorder.
- `TestWorkoutViewPermissionAllowsReadOnlyPages` — a `WorkoutsView`-only user can list and show, and is forbidden on every mutating route.
- `TestSuperAdminPassesEveryWorkoutRoute` — a super-admin completes the full CRUD happy path.
- `TestUsersCanStoreWorkouts` — a user with `WorkoutsView`+`WorkoutsCreate` creates a system workout with `user_id NULL`.
- `TestUsersCanUpdateWorkouts` — a user with `WorkoutsUpdate` renames and edits a workout.
- `TestUsersCanStoreWorkoutsWithExercises` — a created workout holds the submitted exercises in the submitted order.
- `TestUsersCanUpdateWorkoutExercises` — the edit form starts from the stored order, and an update drops, appends, and reorders exercises while kept exercises keep their targets.
- `TestWorkoutFormRejectsInvalidExerciseIDs` — a duplicate, unknown, or custom exercise id fails store and update with an `exercise_ids` error.
- `TestUsersCanDestroyWorkouts` — deleting a workout cascades its `workout_exercise` rows and leaves exercises intact.
- `TestDashboardWorkoutPagesHideCustomWorkouts` — a custom workout returns `404` on show, edit, update, and delete, and is left unchanged.
- `TestWorkoutValidationRejectsBadInput` — invalid `difficulty`, invalid `category`, negative `estimated_duration`, and a duplicate system name each return the expected field error.
- `TestWorkoutIndexSearchesFiltersAndPaginates` — search, difficulty, and category filters and pagination behave like the exercises `Index` test.
- `TestWorkoutAssignExercises` — assigning appends exercises in order; a duplicate, an unknown UUID, and another user's custom exercise are rejected.
- `TestWorkoutRemoveExercise` — removing an exercise renumbers the remaining positions to `0..n-1`.
- `TestWorkoutReorderExercises` — reordering persists; reloading returns the new order; a missing, extra, or duplicate ID is rejected with `422`.
- `TestWorkoutReorderPreservesTargets` — after a reorder, the `target_sets`/`target_reps` of existing join rows are unchanged (guards the position-only `SyncWith` write).
- `TestDashboardGatesWorkoutsNavByPermission` — `/dashboard` shows `"workouts.view":true` only for a permitted user.

## 10. Out of Scope

- Custom (user-owned) workout management. This dashboard never lists, edits, or deletes `user_id`-set workouts.
- Per-exercise target configuration (`target_sets`, `target_reps`, `rest_duration`, `notes`). Assignments write `NULL` targets; reorder, removal, and the create/edit forms never modify targets.
- Any change to the public read-only API in `routes/api.go` or `handlers/workoutsapi`.
- Any new database migration or model change.
- Assigning custom exercises to a system workout.
- A drag-and-drop library dependency.
- The custom-workout API modules `06`–`09`, which are implemented and left untouched by this module.
