package seeders

import (
	"context"
	"fmt"
	"slices"

	"uuid"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type workoutExerciseSeed struct {
	Exercise     string  `json:"exercise"`
	TargetSets   *int64  `json:"target_sets"`
	TargetReps   *int64  `json:"target_reps"`
	RestDuration *int64  `json:"rest_duration"`
	Notes        *string `json:"notes"`
}

type workoutSeed struct {
	Name              string                   `json:"name"`
	Description       *string                  `json:"description"`
	Category          *models.WorkoutCategory  `json:"category"`
	Difficulty        models.WorkoutDifficulty `json:"difficulty"`
	EstimatedDuration *int64                   `json:"estimated_duration"`
	Notes             *string                  `json:"notes"`
	Exercises         []workoutExerciseSeed    `json:"exercises"`
}

func ptr[T any](v T) *T { return &v }

func (w workoutSeed) validate() error {
	if !slices.Contains(models.WorkoutDifficulties(), w.Difficulty) {
		return fmt.Errorf("workout %q has unknown difficulty %q", w.Name, w.Difficulty)
	}

	return nil
}

var workoutCatalog = []workoutSeed{
	{
		Name:              "Full Body",
		Description:       ptr("A balanced full-body strength workout."),
		Category:          ptr(models.WorkoutCategoryStrength),
		Difficulty:        models.WorkoutDifficultyBeginner,
		EstimatedDuration: ptr(int64(45)),
		Exercises: []workoutExerciseSeed{
			{Exercise: "Bench Press", TargetSets: ptr(int64(3)), TargetReps: ptr(int64(10)), RestDuration: ptr(int64(90))},
			{Exercise: "Bodyweight Squat", TargetSets: ptr(int64(3)), TargetReps: ptr(int64(15)), RestDuration: ptr(int64(60))},
			{Exercise: "Plank", RestDuration: ptr(int64(30))},
		},
	},
	{
		Name:              "Push Day",
		Category:          ptr(models.WorkoutCategoryStrength),
		Difficulty:        models.WorkoutDifficultyIntermediate,
		EstimatedDuration: ptr(int64(40)),
		Exercises: []workoutExerciseSeed{
			{Exercise: "Bench Press", TargetSets: ptr(int64(4)), TargetReps: ptr(int64(8)), RestDuration: ptr(int64(120))},
			{Exercise: "Cable Fly", TargetSets: ptr(int64(3)), TargetReps: ptr(int64(12)), RestDuration: ptr(int64(60))},
		},
	},
	{
		Name:              "Leg Day",
		Category:          ptr(models.WorkoutCategoryStrength),
		Difficulty:        models.WorkoutDifficultyAdvanced,
		EstimatedDuration: ptr(int64(50)),
		Exercises: []workoutExerciseSeed{
			{Exercise: "Bodyweight Squat", TargetSets: ptr(int64(4)), TargetReps: ptr(int64(12)), RestDuration: ptr(int64(60))},
			{Exercise: "Leg Press", TargetSets: ptr(int64(3)), TargetReps: ptr(int64(10)), RestDuration: ptr(int64(120))},
			{Exercise: "Hamstring Stretch", RestDuration: ptr(int64(15))},
		},
	},
}

func seedWorkouts(ctx context.Context) error {
	if err := laravel.CallSeeder(ctx, "exercises"); err != nil {
		return err
	}

	for _, entry := range workoutCatalog {
		if err := entry.validate(); err != nil {
			return err
		}

		workout, err := model.Query[models.Workout]().
			WhereNull("user_id").
			Where("name", "=", entry.Name).
			First(ctx)
		if err != nil && !db.IsNotFound(err) {
			return err
		}
		if db.IsNotFound(err) {
			workout = models.Workout{
				Name:              entry.Name,
				Description:       entry.Description,
				Category:          entry.Category,
				Difficulty:        entry.Difficulty,
				EstimatedDuration: entry.EstimatedDuration,
				Notes:             entry.Notes,
			}
			if err := model.Create(ctx, &workout); err != nil {
				return err
			}
		}

		links := map[uuid.UUID]db.Values{}
		for i, exercise := range entry.Exercises {
			id, err := exerciseIDByName(ctx, exercise.Exercise)
			if err != nil {
				return err
			}
			links[id] = db.Values{
				"position":      i,
				"target_sets":   exercise.TargetSets,
				"target_reps":   exercise.TargetReps,
				"rest_duration": exercise.RestDuration,
				"notes":         exercise.Notes,
			}
		}

		if _, err := model.SyncWith(ctx, &workout, "exercises", links); err != nil {
			return err
		}
	}

	return nil
}

func exerciseIDByName(ctx context.Context, name string) (uuid.UUID, error) {
	exercise, err := model.Query[models.Exercise]().Where("name", "=", name).WhereNull("user_id").First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return uuid.Nil(), fmt.Errorf("workouts: load exercise %q: %w", name, err)
	}
	if db.IsNotFound(err) {
		exercise = models.Exercise{
			Name:          name,
			ExerciseType:  models.ExerciseTypeBodyweight,
			Category:      models.ExerciseCategoryStrength,
			Difficulty:    models.DifficultyMedium,
			TrackOptions:  db.NewJSON([]string{string(models.TrackOptionReps)}),
			PrimaryMuscle: models.MuscleChest,
		}
		if err := model.Create(ctx, &exercise); err != nil {
			return uuid.Nil(), fmt.Errorf("workouts: create exercise %q: %w", name, err)
		}
	}

	return exercise.ID, nil
}
