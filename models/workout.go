package models

import (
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
