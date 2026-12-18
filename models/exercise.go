package models

import (
	"strings"
	"time"

	"go.laravel.com/db"
	"uuid"
)

type Exercise struct {
	ID               uuid.UUID          `json:"id"`
	UserID           *int64             `json:"user_id"`
	Name             string             `json:"name"`
	Description      *string            `json:"description"`
	ExerciseType     ExerciseType       `json:"exercise_type"`
	Category         ExerciseCategory   `json:"category"`
	Difficulty       Difficulty         `json:"difficulty"`
	TrackOptions     db.JSON[[]string]  `json:"track_options"`
	PrimaryMuscle    Muscle             `json:"primary_muscle"`
	SecondaryMuscles *db.JSON[[]string] `json:"secondary_muscles"`
	Equipment        []Equipment        `json:"equipment,omitzero" model:"belongs_to_many"`
	User             *User              `json:"user,omitzero" model:"belongs_to"`
	CreatedAt        time.Time          `json:"created_at"`
	UpdatedAt        time.Time          `json:"updated_at"`
}

func (e Exercise) IsSystem() bool { return e.UserID == nil }

func (e Exercise) IsCustom() bool { return e.UserID != nil }

type ExerciseType string

const (
	ExerciseTypeBodyweight ExerciseType = "bodyweight"
	ExerciseTypeWeighted   ExerciseType = "weighted"
	ExerciseTypeAssisted   ExerciseType = "assisted"
)

func ExerciseTypes() []ExerciseType {
	return []ExerciseType{ExerciseTypeBodyweight, ExerciseTypeWeighted, ExerciseTypeAssisted}
}

func (t ExerciseType) Label() string { return label(string(t)) }

type ExerciseCategory string

const (
	ExerciseCategoryCardio     ExerciseCategory = "cardio"
	ExerciseCategoryStretching ExerciseCategory = "stretching"
	ExerciseCategoryStrength   ExerciseCategory = "strength"
)

func ExerciseCategories() []ExerciseCategory {
	return []ExerciseCategory{ExerciseCategoryCardio, ExerciseCategoryStretching, ExerciseCategoryStrength}
}

func (c ExerciseCategory) Label() string { return label(string(c)) }

type ExerciseTrackOption string

const (
	TrackOptionReps     ExerciseTrackOption = "reps"
	TrackOptionTime     ExerciseTrackOption = "time"
	TrackOptionDistance ExerciseTrackOption = "distance"
)

func TrackOptions() []ExerciseTrackOption {
	return []ExerciseTrackOption{TrackOptionReps, TrackOptionTime, TrackOptionDistance}
}

func (t ExerciseTrackOption) Label() string { return label(string(t)) }

type Muscle string

const (
	MuscleChest      Muscle = "chest"
	MuscleBack       Muscle = "back"
	MuscleTraps      Muscle = "traps"
	MuscleShoulders  Muscle = "shoulders"
	MuscleBiceps     Muscle = "biceps"
	MuscleTriceps    Muscle = "triceps"
	MuscleForearms   Muscle = "forearms"
	MuscleAbs        Muscle = "abs"
	MuscleObliques   Muscle = "obliques"
	MuscleLowerBack  Muscle = "lower_back"
	MuscleGlutes     Muscle = "glutes"
	MuscleQuads      Muscle = "quads"
	MuscleHamstrings Muscle = "hamstrings"
	MuscleCalves     Muscle = "calves"
	MuscleAdductors  Muscle = "adductors"
	MuscleAbductors  Muscle = "abductors"
)

func Muscles() []Muscle {
	return []Muscle{
		MuscleChest, MuscleBack, MuscleTraps, MuscleShoulders, MuscleBiceps, MuscleTriceps,
		MuscleForearms, MuscleAbs, MuscleObliques, MuscleLowerBack, MuscleGlutes, MuscleQuads,
		MuscleHamstrings, MuscleCalves, MuscleAdductors, MuscleAbductors,
	}
}

func (m Muscle) Label() string { return label(string(m)) }

type Difficulty string

const (
	DifficultyEasy   Difficulty = "easy"
	DifficultyMedium Difficulty = "medium"
	DifficultyHard   Difficulty = "hard"
)

func Difficulties() []Difficulty {
	return []Difficulty{DifficultyEasy, DifficultyMedium, DifficultyHard}
}

func (d Difficulty) Label() string { return label(string(d)) }

// label humanises a vocabulary value, so lower_back reads as Lower Back.
func label(value string) string {
	words := strings.Fields(strings.ReplaceAll(value, "_", " "))
	for i, word := range words {
		words[i] = strings.ToUpper(word[:1]) + word[1:]
	}

	return strings.Join(words, " ")
}

// ExerciseEquipment is the trimmed equipment entry an exercise resource
// carries, so the public shape stays stable however the relation is loaded.
type ExerciseEquipment struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// ExerciseResource is the documented shape of an exercise, shared by the
// read-only API and the dashboard's detail page. It identifies the row by
// UUID, and omits equipment when the relation was never eager loaded.
type ExerciseResource struct {
	UUID             uuid.UUID           `json:"uuid"`
	IsCustom         bool                `json:"is_custom"`
	Name             string              `json:"name"`
	Description      *string             `json:"description"`
	ExerciseType     ExerciseType        `json:"exercise_type"`
	Category         ExerciseCategory    `json:"category"`
	Difficulty       Difficulty          `json:"difficulty"`
	TrackOptions     []string            `json:"track_options"`
	PrimaryMuscle    Muscle              `json:"primary_muscle"`
	SecondaryMuscles []string            `json:"secondary_muscles"`
	Equipment        []ExerciseEquipment `json:"equipment,omitzero"`
	CreatedAt        time.Time           `json:"created_at"`
	UpdatedAt        time.Time           `json:"updated_at"`
}

func NewExerciseResource(exercise Exercise) ExerciseResource {
	return ExerciseResource{
		UUID:             exercise.ID,
		IsCustom:         exercise.IsCustom(),
		Name:             exercise.Name,
		Description:      exercise.Description,
		ExerciseType:     exercise.ExerciseType,
		Category:         exercise.Category,
		Difficulty:       exercise.Difficulty,
		TrackOptions:     nonNil(exercise.TrackOptions.V),
		PrimaryMuscle:    exercise.PrimaryMuscle,
		SecondaryMuscles: nonNil(secondaryMuscles(exercise.SecondaryMuscles)),
		Equipment:        equipmentLinks(exercise.Equipment),
		CreatedAt:        exercise.CreatedAt,
		UpdatedAt:        exercise.UpdatedAt,
	}
}

func secondaryMuscles(value *db.JSON[[]string]) []string {
	if value == nil {
		return nil
	}

	return value.V
}

func nonNil(values []string) []string {
	if values == nil {
		return []string{}
	}

	return values
}

func equipmentLinks(equipment []Equipment) []ExerciseEquipment {
	if equipment == nil {
		return nil
	}

	links := make([]ExerciseEquipment, len(equipment))
	for i, item := range equipment {
		links[i] = ExerciseEquipment{ID: item.ID, Name: item.Name}
	}

	return links
}
