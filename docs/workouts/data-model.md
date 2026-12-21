# Workout — Data Model

## `workouts` table

Migration: `0001_01_01_000011_create_workouts_table`.

| Column | Type | Go field | Nullable | Notes |
| --- | --- | --- | --- | --- |
| `id` | `uuid` (primary key) | `ID uuid.UUID` | no | Auto-generated time-ordered v7 UUID |
| `user_id` | foreign big int → `users.id` | `UserID *int64` | yes | `NULL` = system; set = owner. Cascade delete. |
| `name` | `string(255)` | `Name string` | no | Required |
| `description` | `text` | `Description *string` | yes | Optional |
| `category` | `string(255)` | `Category *WorkoutCategory` | yes | Optional; one of the `WorkoutCategory` values |
| `difficulty` | `string(20)` | `Difficulty WorkoutDifficulty` | no | `beginner`, `intermediate`, or `advanced` |
| `estimated_duration` | `integer` | `EstimatedDuration *int64` | yes | Minutes |
| `notes` | `text` | `Notes *string` | yes | Optional instructions |
| `created_at` | timestamp | `CreatedAt time.Time` | yes | Framework-managed |
| `updated_at` | timestamp | `UpdatedAt time.Time` | yes | Framework-managed |

Indexes:

- Composite unique `(user_id, name)`.

## `workout_exercise` table

Migration: `0001_01_01_000012_create_workout_exercise_table`.

| Column | Type | Go field (join row) | Nullable | Notes |
| --- | --- | --- | --- | --- |
| `workout_id` | foreign uuid → `workouts.id` | — | no | Cascade delete |
| `exercise_id` | foreign uuid → `exercises.id` | — | no | Cascade delete |
| `position` | integer | `Position int` | no | Default `0`. Array order = position. |
| `target_sets` | integer | `TargetSets *int64` | yes | Count |
| `target_reps` | integer | `TargetReps *int64` | yes | Count |
| `target_duration` | integer | `TargetDuration *int64` | yes | Seconds |
| `target_distance` | float | `TargetDistance *float64` | yes | Meters |
| `target_weight` | float | `TargetWeight *float64` | yes | Kilograms |
| `rest_duration` | integer | `RestDuration *int64` | yes | Seconds |
| `notes` | text | `Notes *string` | yes | Exercise-specific notes |

Indexes:

- Composite unique `(workout_id, exercise_id)`.

No timestamps on the join table. The join row declares no `CreatedAt`/`UpdatedAt` fields.

## Relationships

- `Workout.Exercises []WorkoutExercise` — `model:"belongs_to_many,table=workout_exercise"`.
- `Workout.ExercisesCount *int` — `model:"count"`, filled by `WithCount("exercises")`.
- `User.Workouts []Workout` — `model:"has_many"`.

## Stored vs derived

| Value | Stored | Derived |
| --- | --- | --- |
| Difficulty | Stored (required) | — |
| Category | Stored (nullable `WorkoutCategory`) | — |
| Estimated duration | Stored (nullable) | — |
| Exercise count | — | `WithCount("exercises")` |
| Required equipment | — | Union of linked exercises' equipment |

## Enums

### `WorkoutDifficulty`

| Value | Label |
| --- | --- |
| `beginner` | Beginner |
| `intermediate` | Intermediate |
| `advanced` | Advanced |

### `WorkoutCategory`

Stored snake_case; `Label()` humanises it.

| Value | Label |
| --- | --- |
| `strength` | Strength |
| `hypertrophy` | Hypertrophy |
| `endurance` | Endurance |
| `power` | Power |
| `cardio` | Cardio |
| `mobility` | Mobility |
| `flexibility` | Flexibility |
| `functional_fitness` | Functional Fitness |
| `rehabilitation` | Rehabilitation |
| `conditioning` | Conditioning |
| `sport_specific` | Sport Specific |
| `mixed` | Mixed |

Read the vocabulary from `models.WorkoutCategories()`.
