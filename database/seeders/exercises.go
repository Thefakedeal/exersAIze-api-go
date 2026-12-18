package seeders

import (
	"context"
	"fmt"
	"slices"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type exerciseSeed struct {
	Name             string                  `json:"name"`
	Description      string                  `json:"description"`
	ExerciseType     models.ExerciseType     `json:"exercise_type"`
	Category         models.ExerciseCategory `json:"category"`
	Difficulty       models.Difficulty       `json:"difficulty"`
	TrackOptions     []string                `json:"track_options"`
	PrimaryMuscle    models.Muscle           `json:"primary_muscle"`
	SecondaryMuscles []string                `json:"secondary_muscles"`
	Equipment        []string                `json:"equipment"`
}

func (e exerciseSeed) validate() error {
	if !slices.Contains(models.ExerciseTypes(), e.ExerciseType) {
		return fmt.Errorf("exercise %q has unknown type %q", e.Name, e.ExerciseType)
	}
	if !slices.Contains(models.ExerciseCategories(), e.Category) {
		return fmt.Errorf("exercise %q has unknown category %q", e.Name, e.Category)
	}
	if !slices.Contains(models.Difficulties(), e.Difficulty) {
		return fmt.Errorf("exercise %q has unknown difficulty %q", e.Name, e.Difficulty)
	}
	if !slices.Contains(models.Muscles(), e.PrimaryMuscle) {
		return fmt.Errorf("exercise %q has unknown primary muscle %q", e.Name, e.PrimaryMuscle)
	}
	for _, muscle := range e.SecondaryMuscles {
		if !slices.Contains(models.Muscles(), models.Muscle(muscle)) {
			return fmt.Errorf("exercise %q has unknown secondary muscle %q", e.Name, muscle)
		}
	}
	for _, option := range e.TrackOptions {
		if !slices.Contains(models.TrackOptions(), models.ExerciseTrackOption(option)) {
			return fmt.Errorf("exercise %q has unknown track option %q", e.Name, option)
		}
	}

	return nil
}

var exerciseCatalog = []exerciseSeed{
	{
		Name:             "Bench Press",
		Description:      "Barbell horizontal press on a flat bench.",
		ExerciseType:     models.ExerciseTypeWeighted,
		Category:         models.ExerciseCategoryStrength,
		Difficulty:       models.DifficultyMedium,
		TrackOptions:     []string{string(models.TrackOptionReps)},
		PrimaryMuscle:    models.MuscleChest,
		SecondaryMuscles: []string{"triceps", "shoulders"},
		Equipment:        []string{"Olympic Barbell", "Weight Plates"},
	},
	{
		Name:          "Bodyweight Squat",
		Description:   "Lower-body press driven by your own body weight.",
		ExerciseType:  models.ExerciseTypeBodyweight,
		Category:      models.ExerciseCategoryStrength,
		Difficulty:    models.DifficultyEasy,
		TrackOptions:  []string{string(models.TrackOptionReps)},
		PrimaryMuscle: models.MuscleQuads,
	},
	{
		Name:          "Treadmill Run",
		Description:   "Steady-state running on a motorised treadmill.",
		ExerciseType:  models.ExerciseTypeBodyweight,
		Category:      models.ExerciseCategoryCardio,
		Difficulty:    models.DifficultyMedium,
		TrackOptions:  []string{string(models.TrackOptionTime), string(models.TrackOptionDistance)},
		PrimaryMuscle: models.MuscleHamstrings,
		Equipment:     []string{"Treadmill"},
	},
	{
		Name:             "Assisted Pull-Up",
		Description:      "Vertical pull with a machine offsetting part of your body weight.",
		ExerciseType:     models.ExerciseTypeAssisted,
		Category:         models.ExerciseCategoryStrength,
		Difficulty:       models.DifficultyHard,
		TrackOptions:     []string{string(models.TrackOptionReps)},
		PrimaryMuscle:    models.MuscleBack,
		SecondaryMuscles: []string{"biceps", "forearms"},
		Equipment:        []string{"Assisted Pull-Up Machine"},
	},
	{
		Name:             "Cable Fly",
		Description:      "Horizontal adduction of the arms against cable resistance.",
		ExerciseType:     models.ExerciseTypeWeighted,
		Category:         models.ExerciseCategoryStrength,
		Difficulty:       models.DifficultyMedium,
		TrackOptions:     []string{string(models.TrackOptionReps)},
		PrimaryMuscle:    models.MuscleChest,
		SecondaryMuscles: []string{"shoulders"},
		Equipment:        []string{"Cable Crossover Machine", "D-Handle"},
	},
	{
		Name:          "Hamstring Stretch",
		Description:   "Static hold lengthening the back of the thigh.",
		ExerciseType:  models.ExerciseTypeBodyweight,
		Category:      models.ExerciseCategoryStretching,
		Difficulty:    models.DifficultyEasy,
		TrackOptions:  []string{string(models.TrackOptionTime)},
		PrimaryMuscle: models.MuscleHamstrings,
	},
	{
		Name:             "Plank",
		Description:      "Isometric hold keeping the body in a straight line.",
		ExerciseType:     models.ExerciseTypeBodyweight,
		Category:         models.ExerciseCategoryStrength,
		Difficulty:       models.DifficultyMedium,
		TrackOptions:     []string{string(models.TrackOptionTime)},
		PrimaryMuscle:    models.MuscleAbs,
		SecondaryMuscles: []string{"obliques", "lower_back"},
		Equipment:        []string{"Yoga Mat"},
	},
	{
		Name:             "Leg Press",
		Description:      "Seated sled press loading the hips and knees.",
		ExerciseType:     models.ExerciseTypeWeighted,
		Category:         models.ExerciseCategoryStrength,
		Difficulty:       models.DifficultyHard,
		TrackOptions:     []string{string(models.TrackOptionReps)},
		PrimaryMuscle:    models.MuscleQuads,
		SecondaryMuscles: []string{"glutes"},
		Equipment:        []string{"Leg Press Machine"},
	},
	{
		Name:          "Rowing Sprint",
		Description:   "High-intensity intervals on a rowing ergometer.",
		ExerciseType:  models.ExerciseTypeWeighted,
		Category:      models.ExerciseCategoryCardio,
		Difficulty:    models.DifficultyHard,
		TrackOptions:  []string{string(models.TrackOptionTime), string(models.TrackOptionDistance)},
		PrimaryMuscle: models.MuscleBack,
		Equipment:     []string{"Rowing Machine"},
	},
}

func seedExercises(ctx context.Context) error {
	if err := laravel.CallSeeder(ctx, "equipment"); err != nil {
		return err
	}

	for _, entry := range exerciseCatalog {
		if err := entry.validate(); err != nil {
			return err
		}

		values := db.Values{
			"exercise_type":  entry.ExerciseType,
			"category":       entry.Category,
			"difficulty":     entry.Difficulty,
			"track_options":  db.NewJSON(entry.TrackOptions),
			"primary_muscle": entry.PrimaryMuscle,
		}
		if entry.Description != "" {
			values["description"] = entry.Description
		}
		if len(entry.SecondaryMuscles) > 0 {
			values["secondary_muscles"] = db.NewJSON(entry.SecondaryMuscles)
		}

		exercise, _, err := model.FirstOrCreate[models.Exercise](ctx, db.Values{"name": entry.Name}, values)
		if err != nil {
			return err
		}

		ids, err := equipmentIDs(ctx, entry.Equipment)
		if err != nil {
			return err
		}

		if _, err := model.Sync(ctx, &exercise, "equipment", ids); err != nil {
			return err
		}
	}

	return nil
}

func equipmentIDs(ctx context.Context, names []string) ([]int64, error) {
	ids := make([]int64, 0, len(names))
	for _, name := range names {
		item, err := model.Query[models.Equipment]().Where("name", "=", name).First(ctx)
		if err != nil {
			return nil, fmt.Errorf("exercises: unknown equipment %q: %w", name, err)
		}
		ids = append(ids, item.ID)
	}

	return ids, nil
}
