package models

import (
	"cmp"
	"slices"
	"time"

	"uuid"
)

type Workout struct {
	ID                uuid.UUID         `json:"id"`
	UserID            *int64            `json:"user_id"`
	Name              string            `json:"name"`
	Description       *string           `json:"description"`
	Category          *WorkoutCategory  `json:"category"`
	Difficulty        WorkoutDifficulty `json:"difficulty"`
	EstimatedDuration *int64            `json:"estimated_duration"`
	Notes             *string           `json:"notes"`
	Exercises         []WorkoutExercise `json:"exercises,omitzero" model:"belongs_to_many,table=workout_exercise"`
	ExercisesCount    *int              `json:"exercises_count,omitzero" model:"count"`
	CreatedAt         time.Time         `json:"created_at"`
	UpdatedAt         time.Time         `json:"updated_at"`
}

func (w Workout) IsSystem() bool { return w.UserID == nil }

func (w Workout) IsCustom() bool { return w.UserID != nil }

// WorkoutExerciseJoin is a row of workout_exercise: one exercise's position
// and workout-specific configuration inside a workout.
type WorkoutExerciseJoin struct {
	Position     int     `json:"position"`
	TargetSets   *int64  `json:"target_sets"`
	TargetReps   *int64  `json:"target_reps"`
	RestDuration *int64  `json:"rest_duration"`
	Notes        *string `json:"notes"`
}

// WorkoutExercise is one of a workout's exercises, with its join row.
type WorkoutExercise struct {
	Exercise
	Join WorkoutExerciseJoin `json:"join" model:"join"`
}

type WorkoutDifficulty string

const (
	WorkoutDifficultyBeginner     WorkoutDifficulty = "beginner"
	WorkoutDifficultyIntermediate WorkoutDifficulty = "intermediate"
	WorkoutDifficultyAdvanced     WorkoutDifficulty = "advanced"
)

func WorkoutDifficulties() []WorkoutDifficulty {
	return []WorkoutDifficulty{WorkoutDifficultyBeginner, WorkoutDifficultyIntermediate, WorkoutDifficultyAdvanced}
}

func (d WorkoutDifficulty) Label() string { return label(string(d)) }

type WorkoutCategory string

const (
	WorkoutCategoryStrength          WorkoutCategory = "strength"
	WorkoutCategoryHypertrophy       WorkoutCategory = "hypertrophy"
	WorkoutCategoryEndurance         WorkoutCategory = "endurance"
	WorkoutCategoryPower             WorkoutCategory = "power"
	WorkoutCategoryCardio            WorkoutCategory = "cardio"
	WorkoutCategoryMobility          WorkoutCategory = "mobility"
	WorkoutCategoryFlexibility       WorkoutCategory = "flexibility"
	WorkoutCategoryFunctionalFitness WorkoutCategory = "functional_fitness"
	WorkoutCategoryRehabilitation    WorkoutCategory = "rehabilitation"
	WorkoutCategoryConditioning      WorkoutCategory = "conditioning"
	WorkoutCategorySportSpecific     WorkoutCategory = "sport_specific"
	WorkoutCategoryMixed             WorkoutCategory = "mixed"
)

func WorkoutCategories() []WorkoutCategory {
	return []WorkoutCategory{
		WorkoutCategoryStrength, WorkoutCategoryHypertrophy, WorkoutCategoryEndurance,
		WorkoutCategoryPower, WorkoutCategoryCardio, WorkoutCategoryMobility,
		WorkoutCategoryFlexibility, WorkoutCategoryFunctionalFitness, WorkoutCategoryRehabilitation,
		WorkoutCategoryConditioning, WorkoutCategorySportSpecific, WorkoutCategoryMixed,
	}
}

func (c WorkoutCategory) Label() string { return label(string(c)) }

// WorkoutExerciseResource flattens the exercise resource with the join-row
// columns, so one entry reads as an exercise configured for this workout.
type WorkoutExerciseResource struct {
	ExerciseResource
	Position     int     `json:"position"`
	TargetSets   *int64  `json:"target_sets"`
	TargetReps   *int64  `json:"target_reps"`
	RestDuration *int64  `json:"rest_duration"`
	Notes        *string `json:"notes"`
}

func NewWorkoutExerciseResource(item WorkoutExercise) WorkoutExerciseResource {
	return WorkoutExerciseResource{
		ExerciseResource: NewExerciseResource(item.Exercise),
		Position:         item.Join.Position,
		TargetSets:       item.Join.TargetSets,
		TargetReps:       item.Join.TargetReps,
		RestDuration:     item.Join.RestDuration,
		Notes:            item.Join.Notes,
	}
}

// WorkoutResource is the documented API shape of a workout. exercise_count
// appears only when WithCount("exercises") ran, while exercises,
// required_equipment, and muscles_worked appear only when the relation was
// eager loaded.
type WorkoutResource struct {
	UUID              uuid.UUID                 `json:"uuid"`
	IsCustom          bool                      `json:"is_custom"`
	Name              string                    `json:"name"`
	Description       *string                   `json:"description"`
	Category          *WorkoutCategory          `json:"category"`
	Difficulty        WorkoutDifficulty         `json:"difficulty"`
	EstimatedDuration *int64                    `json:"estimated_duration"`
	Notes             *string                   `json:"notes"`
	ExerciseCount     *int                      `json:"exercise_count,omitzero"`
	RequiredEquipment []ExerciseEquipment       `json:"required_equipment,omitzero"`
	MusclesWorked     []Muscle                  `json:"muscles_worked,omitzero"`
	Exercises         []WorkoutExerciseResource `json:"exercises,omitzero"`
	CreatedAt         time.Time                 `json:"created_at"`
	UpdatedAt         time.Time                 `json:"updated_at"`
}

func NewWorkoutResource(workout Workout) WorkoutResource {
	res := WorkoutResource{
		UUID:              workout.ID,
		IsCustom:          workout.IsCustom(),
		Name:              workout.Name,
		Description:       workout.Description,
		Category:          workout.Category,
		Difficulty:        workout.Difficulty,
		EstimatedDuration: workout.EstimatedDuration,
		Notes:             workout.Notes,
		CreatedAt:         workout.CreatedAt,
		UpdatedAt:         workout.UpdatedAt,
	}

	if workout.ExercisesCount != nil {
		res.ExerciseCount = workout.ExercisesCount
	}

	if workout.Exercises != nil {
		res.Exercises = workoutExerciseResources(workout.Exercises)
		res.RequiredEquipment = requiredEquipment(workout.Exercises)
		res.MusclesWorked = musclesWorked(workout.Exercises)
	}

	return res
}

// NewWorkoutListResource is the list shape of a workout: the derived fields
// without the embedded exercise list, which list responses never carry.
// Exercises must be loaded so muscles_worked can be derived.
func NewWorkoutListResource(workout Workout) WorkoutResource {
	res := NewWorkoutResource(workout)
	res.Exercises = nil
	res.RequiredEquipment = nil

	return res
}

func workoutExerciseResources(items []WorkoutExercise) []WorkoutExerciseResource {
	out := make([]WorkoutExerciseResource, len(items))
	for i, item := range items {
		out[i] = NewWorkoutExerciseResource(item)
	}

	return out
}

func requiredEquipment(items []WorkoutExercise) []ExerciseEquipment {
	seen := map[int64]ExerciseEquipment{}
	for _, item := range items {
		for _, equipment := range item.Equipment {
			seen[equipment.ID] = ExerciseEquipment{ID: equipment.ID, Name: equipment.Name}
		}
	}

	out := make([]ExerciseEquipment, 0, len(seen))
	for _, equipment := range seen {
		out = append(out, equipment)
	}

	slices.SortFunc(out, func(a, b ExerciseEquipment) int {
		return cmp.Compare(a.ID, b.ID)
	})

	return out
}

// musclesWorked is the union of every linked exercise's primary and secondary
// muscles, sorted alphabetically so the list reads the same however the
// exercises were ordered.
func musclesWorked(items []WorkoutExercise) []Muscle {
	seen := map[Muscle]bool{}
	for _, item := range items {
		seen[item.PrimaryMuscle] = true
		for _, muscle := range secondaryMuscles(item.SecondaryMuscles) {
			seen[Muscle(muscle)] = true
		}
	}

	out := make([]Muscle, 0, len(seen))
	for muscle := range seen {
		out = append(out, muscle)
	}

	slices.SortFunc(out, func(a, b Muscle) int {
		return cmp.Compare(string(a), string(b))
	})

	return out
}
