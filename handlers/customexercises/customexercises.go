package customexercises

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// NewCustomExercise is the create payload for one custom exercise. A
// client-supplied user_id or uuid never reaches the model: ownership always
// comes from the bearer token.
type NewCustomExercise struct {
	Name             string   `json:"name"`
	Description      *string  `json:"description"`
	ExerciseType     string   `json:"exercise_type"`
	Category         string   `json:"category"`
	Difficulty       string   `json:"difficulty"`
	TrackOptions     []string `json:"track_options"`
	PrimaryMuscle    string   `json:"primary_muscle"`
	SecondaryMuscles []string `json:"secondary_muscles"`
	Equipment        []int64  `json:"equipment"`
}

// fieldRules builds the shared payload rules; nameRule scopes name uniqueness
// to the requester's own exercises, and is the only rule the two payloads
// differ by.
func (f *NewCustomExercise) fieldRules(nameRule validation.Rule) []validation.FieldRules {
	return []validation.FieldRules{
		rule.Field(&f.Name, rule.Required, rule.Max(255), nameRule),
		rule.Field(&f.Description, rule.Max(1000)),
		rule.Field(&f.ExerciseType, rule.Required, rule.In(models.ExerciseTypes()...)),
		rule.Field(&f.Category, rule.Required, rule.In(models.ExerciseCategories()...)),
		rule.Field(&f.Difficulty, rule.Required, rule.In(models.Difficulties()...)),
		rule.Field(&f.TrackOptions, rule.Required, rule.Min(1), rule.Max(3), rule.Each(rule.Distinct, rule.In(models.TrackOptions()...))),
		rule.Field(&f.PrimaryMuscle, rule.Required, rule.In(models.Muscles()...)),
		rule.Field(&f.SecondaryMuscles, rule.Max(16), rule.Each(rule.Distinct, rule.In(models.Muscles()...))),
		rule.Field(&f.Equipment, rule.Max(50), rule.Each(rule.Distinct, model.Exists[models.Equipment]())),
	}
}

// UpdateCustomExercise is the update payload: the create fields plus the row
// being edited, whose own name the per-owner check must skip.
type UpdateCustomExercise struct {
	NewCustomExercise
	exercise models.Exercise
}

type exerciseResponse struct {
	Data models.ExerciseResource `json:"data"`
}

func Index(r *web.Request) *web.Response {
	exercises, err := owned(r).With("equipment").OrderBy("name").Paginate(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(exercises.Map(models.NewExerciseResource).WithQueryString())
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	var form NewCustomExercise
	nameRule := rule.Unique("exercises", "name").Where("user_id", user.ID)
	if err := r.ValidateInto(&form, form.fieldRules(nameRule)...); err != nil {
		return web.Fail(err)
	}

	exercise := models.Exercise{
		UserID:           &user.ID,
		Name:             form.Name,
		Description:      form.Description,
		ExerciseType:     models.ExerciseType(form.ExerciseType),
		Category:         models.ExerciseCategory(form.Category),
		Difficulty:       models.Difficulty(form.Difficulty),
		TrackOptions:     db.NewJSON(form.TrackOptions),
		PrimaryMuscle:    models.Muscle(form.PrimaryMuscle),
		SecondaryMuscles: secondaryMuscles(form.SecondaryMuscles),
	}

	err := db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &exercise); err != nil {
			return err
		}

		_, err := model.Sync(ctx, &exercise, "equipment", form.Equipment)
		return err
	})
	if err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("name", "The name has already been taken.")
		}
		return web.Fail(err)
	}

	if err := model.Load(r, &exercise, "equipment"); err != nil {
		return web.Fail(err)
	}

	return web.Created(exerciseResponse{Data: models.NewExerciseResource(exercise)})
}

func Show(r *web.Request) *web.Response {
	exercise, err := owned(r).With("equipment").FromRoute(r, "exercise")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(exerciseResponse{Data: models.NewExerciseResource(exercise)})
}

func Update(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	exercise, err := owned(r).FromRoute(r, "exercise")
	if err != nil {
		return web.Fail(err)
	}

	form := UpdateCustomExercise{exercise: exercise}
	nameRule := rule.Unique("exercises", "name").Where("user_id", user.ID).Ignore(form.exercise.ID)
	if err := r.ValidateInto(&form, form.fieldRules(nameRule)...); err != nil {
		return web.Fail(err)
	}

	exercise.Name = form.Name
	exercise.Description = form.Description
	exercise.ExerciseType = models.ExerciseType(form.ExerciseType)
	exercise.Category = models.ExerciseCategory(form.Category)
	exercise.Difficulty = models.Difficulty(form.Difficulty)
	exercise.TrackOptions = db.NewJSON(form.TrackOptions)
	exercise.PrimaryMuscle = models.Muscle(form.PrimaryMuscle)
	exercise.SecondaryMuscles = secondaryMuscles(form.SecondaryMuscles)

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Save(ctx, &exercise); err != nil {
			return err
		}

		_, err := model.Sync(ctx, &exercise, "equipment", form.Equipment)
		return err
	})
	if err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("name", "The name has already been taken.")
		}
		return web.Fail(err)
	}

	if err := model.Load(r, &exercise, "equipment"); err != nil {
		return web.Fail(err)
	}

	return web.JSON(exerciseResponse{Data: models.NewExerciseResource(exercise)})
}

func Destroy(r *web.Request) *web.Response {
	exercise, err := owned(r).FromRoute(r, "exercise")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &exercise); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

// owned starts a query for the requester's own custom exercises, so a system
// exercise or another user's row resolves to nothing.
func owned(r *web.Request) *model.Builder[models.Exercise] {
	return model.Related[models.Exercise](models.CurrentUser(r), "exercises")
}

func secondaryMuscles(values []string) *db.JSON[[]string] {
	if len(values) == 0 {
		return nil
	}

	muscles := db.NewJSON(values)

	return &muscles
}
