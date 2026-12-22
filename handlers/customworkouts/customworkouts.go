package customworkouts

import (
	"context"
	"fmt"

	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// NewWorkout is the create payload for one custom workout. A client-supplied
// user_id or uuid never reaches the model: ownership always comes from the
// bearer token.
type NewWorkout struct {
	Name              string                  `json:"name"`
	Description       *string                 `json:"description"`
	Category          *models.WorkoutCategory `json:"category"`
	Difficulty        string                  `json:"difficulty"`
	EstimatedDuration *int64                  `json:"estimated_duration"`
	Notes             *string                 `json:"notes"`
	Exercises         []NewWorkoutExercise    `json:"exercises"`
}

// fieldRules builds the payload rules; nameRule scopes name uniqueness to the
// requester's own workouts.
func (f *NewWorkout) fieldRules(nameRule validation.Rule) []validation.FieldRules {
	return []validation.FieldRules{
		rule.Field(&f.Name, rule.Required, rule.Max(255), nameRule),
		rule.Field(&f.Description, rule.Max(1000)),
		rule.Field(&f.Category, rule.In(models.WorkoutCategories()...)),
		rule.Field(&f.Difficulty, rule.Required, rule.In(models.WorkoutDifficulties()...)),
		rule.Field(&f.EstimatedDuration, rule.Min(0)),
		rule.Field(&f.Notes, rule.Max(5000)),
		rule.Field(&f.Exercises, rule.Max(100)),
	}
}

// NewWorkoutExercise is one entry of the exercises list. ExerciseID carries no
// rule here: exerciseErrors checks it against the exercises the requester may
// link, and a non-UUID string fails binding before either runs.
type NewWorkoutExercise struct {
	ExerciseID   uuid.UUID `json:"exercise_id"`
	TargetSets   *int64    `json:"target_sets"`
	TargetReps   *int64    `json:"target_reps"`
	RestDuration *int64    `json:"rest_duration"`
	Notes        *string   `json:"notes"`
}

func (e *NewWorkoutExercise) Rules() validation.Rules {
	return validation.For(e,
		rule.Field(&e.TargetSets, rule.Min(0)),
		rule.Field(&e.TargetReps, rule.Min(0)),
		rule.Field(&e.RestDuration, rule.Min(0)),
		rule.Field(&e.Notes, rule.Max(2000)),
	)
}

// UpdateWorkout is the update payload: the create fields plus the row being
// edited, whose own name the per-owner check must skip.
type UpdateWorkout struct {
	NewWorkout
	workout models.Workout
}

func Index(r *web.Request) *web.Response {
	workouts, err := owned(r).
		WithCount("exercises").
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	data := make([]models.WorkoutResource, len(workouts))
	for i, workout := range workouts {
		data[i] = models.NewWorkoutListResource(workout)
	}

	return web.JSON(struct {
		Data []models.WorkoutResource `json:"data"`
	}{Data: data})
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	var form NewWorkout
	nameRule := rule.Unique("workouts", "name").Where("user_id", user.ID)
	if err := r.ValidateInto(&form, form.fieldRules(nameRule)...); err != nil {
		return web.Fail(err)
	}

	if fail := exerciseErrors(r, user, form.Exercises); fail != nil {
		return fail
	}

	workout := models.Workout{
		UserID:            &user.ID,
		Name:              form.Name,
		Description:       form.Description,
		Category:          form.Category,
		Difficulty:        models.WorkoutDifficulty(form.Difficulty),
		EstimatedDuration: form.EstimatedDuration,
		Notes:             form.Notes,
	}

	err := db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &workout); err != nil {
			return err
		}

		_, err := model.SyncWith(ctx, &workout, "exercises", exerciseLinks(form.Exercises))
		return err
	})
	if err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("name", "The name has already been taken.")
		}
		return web.Fail(err)
	}

	if err := loadWorkout(r, &workout); err != nil {
		return web.Fail(err)
	}

	return web.Created(struct {
		Data models.WorkoutResource `json:"data"`
	}{Data: models.NewWorkoutResource(workout)})
}

func Show(r *web.Request) *web.Response {
	workout, err := owned(r).
		WithCount("exercises").
		WithQuery("exercises", func(q *model.Builder[models.WorkoutExercise]) *model.Builder[models.WorkoutExercise] {
			return q.OrderBy("workout_exercise.position").With("equipment")
		}).
		FromRoute(r, "workout")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(struct {
		Data models.WorkoutResource `json:"data"`
	}{Data: models.NewWorkoutResource(workout)})
}

func Update(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	workout, err := owned(r).FromRoute(r, "workout")
	if err != nil {
		return web.Fail(err)
	}

	form := UpdateWorkout{workout: workout}
	nameRule := rule.Unique("workouts", "name").Where("user_id", user.ID).Ignore(workout.ID)
	if err := r.ValidateInto(&form, form.fieldRules(nameRule)...); err != nil {
		return web.Fail(err)
	}

	if fail := exerciseErrors(r, user, form.Exercises); fail != nil {
		return fail
	}

	workout.Name = form.Name
	workout.Description = form.Description
	workout.Category = form.Category
	workout.Difficulty = models.WorkoutDifficulty(form.Difficulty)
	workout.EstimatedDuration = form.EstimatedDuration
	workout.Notes = form.Notes

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Save(ctx, &workout); err != nil {
			return err
		}

		_, err := model.SyncWith(ctx, &workout, "exercises", exerciseLinks(form.Exercises))
		return err
	})
	if err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("name", "The name has already been taken.")
		}
		return web.Fail(err)
	}

	if err := loadWorkout(r, &workout); err != nil {
		return web.Fail(err)
	}

	return web.JSON(struct {
		Data models.WorkoutResource `json:"data"`
	}{Data: models.NewWorkoutResource(workout)})
}

func Destroy(r *web.Request) *web.Response {
	workout, err := owned(r).FromRoute(r, "workout")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &workout); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

// owned starts a query for the requester's own custom workouts, so another
// user's row resolves to nothing.
func owned(r *web.Request) *model.Builder[models.Workout] {
	return model.Related[models.Workout](models.CurrentUser(r), "workouts")
}

// exerciseLinks builds the SyncWith map from validated entries, keeping the
// submitted order as each exercise's position.
func exerciseLinks(entries []NewWorkoutExercise) map[uuid.UUID]db.Values {
	links := map[uuid.UUID]db.Values{}
	for i, entry := range entries {
		links[entry.ExerciseID] = db.Values{
			"position":      i,
			"target_sets":   entry.TargetSets,
			"target_reps":   entry.TargetReps,
			"rest_duration": entry.RestDuration,
			"notes":         entry.Notes,
		}
	}

	return links
}

// exerciseErrors validates every exercise reference: each id is present once
// and names a system exercise or one of the requester's own. It returns nil
// when valid, or the failed response to send instead.
func exerciseErrors(r *web.Request, user *models.User, entries []NewWorkoutExercise) *web.Response {
	if len(entries) == 0 {
		return nil
	}

	seen := map[uuid.UUID]bool{}
	for i, entry := range entries {
		if entry.ExerciseID == uuid.Nil() {
			return web.Invalid(fmt.Sprintf("exercises.%d.exercise_id", i), "The exercise id field is required.")
		}
		if seen[entry.ExerciseID] {
			return web.Invalid(fmt.Sprintf("exercises.%d.exercise_id", i), "The exercise is listed more than once.")
		}
		seen[entry.ExerciseID] = true
	}

	ids := make([]uuid.UUID, 0, len(entries))
	for _, entry := range entries {
		ids = append(ids, entry.ExerciseID)
	}

	valid, err := model.Query[models.Exercise]().
		WhereIn("id", ids).
		WhereGroup(func(q *model.Builder[models.Exercise]) *model.Builder[models.Exercise] {
			return q.WhereNull("user_id").OrWhereEq("user_id", user.ID)
		}).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	allowed := map[uuid.UUID]bool{}
	for _, exercise := range valid {
		allowed[exercise.ID] = true
	}
	for i, entry := range entries {
		if !allowed[entry.ExerciseID] {
			return web.Invalid(fmt.Sprintf("exercises.%d.exercise_id", i), "The selected exercise is invalid.")
		}
	}

	return nil
}

// loadWorkout loads the exercise count and the ordered exercises with their
// equipment into the workout, so the resource reports both.
func loadWorkout(r *web.Request, workout *models.Workout) error {
	if err := model.LoadCount(r, workout, "exercises"); err != nil {
		return err
	}

	exercises, err := model.Related[models.WorkoutExercise](workout, "exercises").
		OrderBy("workout_exercise.position").
		With("equipment").
		Get(r)
	if err != nil {
		return err
	}
	workout.Exercises = exercises

	return nil
}
