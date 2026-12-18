package exercises

import (
	"context"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type exerciseForm struct {
	Name             string   `json:"name"`
	Description      *string  `json:"description"`
	ExerciseType     string   `json:"exercise_type"`
	Category         string   `json:"category"`
	Difficulty       string   `json:"difficulty"`
	TrackOptions     []string `json:"track_options"`
	PrimaryMuscle    string   `json:"primary_muscle"`
	SecondaryMuscles []string `json:"secondary_muscles"`
	EquipmentIDs     []int64  `json:"equipment_ids"`
}

func (f *exerciseForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Description, rule.Max(1000)),
		rule.Field(&f.ExerciseType, rule.Required, rule.In(models.ExerciseTypes()...)),
		rule.Field(&f.Category, rule.Required, rule.In(models.ExerciseCategories()...)),
		rule.Field(&f.Difficulty, rule.Required, rule.In(models.Difficulties()...)),
		rule.Field(&f.TrackOptions, rule.Required, rule.Min(1), rule.Max(3), rule.Each(rule.Distinct, rule.In(models.TrackOptions()...))),
		rule.Field(&f.PrimaryMuscle, rule.Required, rule.In(models.Muscles()...)),
		rule.Field(&f.SecondaryMuscles, rule.Max(16), rule.Each(rule.Distinct, rule.In(models.Muscles()...))),
		rule.Field(&f.EquipmentIDs, rule.Max(50), rule.Each(rule.Distinct, model.Exists[models.Equipment]())),
	)
}

// systemNameTaken reports whether a system exercise other than exercise already
// holds name. The composite (user_id, name) index treats NULL owners as
// distinct, so the dashboard is what keeps system names unique.
func systemNameTaken(r *web.Request, name string, exercise *models.Exercise) (bool, error) {
	return model.Query[models.Exercise]().
		WhereNull("user_id").
		Where("name", "=", name).
		When(exercise != nil, func(q *model.Builder[models.Exercise]) *model.Builder[models.Exercise] {
			return q.Where("id", "!=", exercise.ID)
		}).
		Exists(r)
}

type indexFilters struct {
	Search     string `json:"search"`
	Type       string `json:"type"`
	Difficulty string `json:"difficulty"`
}

type option struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

type vocabularyProp struct {
	ExerciseTypes []option `json:"exercise_types"`
	Categories    []option `json:"categories"`
	Difficulties  []option `json:"difficulties"`
	TrackOptions  []option `json:"track_options"`
	Muscles       []option `json:"muscles"`
}

func Index(r *web.Request) *web.Response {
	var filters indexFilters
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	exercises, err := model.Query[models.Exercise]().
		WhereNull("user_id").
		When(filters.Search != "", func(q *model.Builder[models.Exercise]) *model.Builder[models.Exercise] {
			return q.Where("name", "like", "%"+filters.Search+"%")
		}).
		When(filters.Type != "", func(q *model.Builder[models.Exercise]) *model.Builder[models.Exercise] {
			return q.Where("exercise_type", "=", filters.Type)
		}).
		When(filters.Difficulty != "", func(q *model.Builder[models.Exercise]) *model.Builder[models.Exercise] {
			return q.Where("difficulty", "=", filters.Difficulty)
		}).
		With("equipment").
		OrderBy("name").
		Paginate(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}

	props, fail := pageProps(r)
	if fail != nil {
		return fail
	}
	props["exercises"] = exercises.WithQueryString()
	props["filters"] = filters
	props["vocabulary"] = vocabulary()

	return inertia.Render("Exercises/Index", props)
}

func Create(r *web.Request) *web.Response {
	props, fail := formProps(r)
	if fail != nil {
		return fail
	}

	return inertia.Render("Exercises/Create", props)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[exerciseForm]()
	if err != nil {
		return web.Fail(err)
	}

	taken, err := systemNameTaken(r, form.Name, nil)
	if err != nil {
		return web.Fail(err)
	}
	if taken {
		return web.Invalid("name", "An exercise with that name already exists.")
	}

	exercise := models.Exercise{
		Name:             form.Name,
		Description:      form.Description,
		ExerciseType:     models.ExerciseType(form.ExerciseType),
		Category:         models.ExerciseCategory(form.Category),
		Difficulty:       models.Difficulty(form.Difficulty),
		TrackOptions:     db.NewJSON(form.TrackOptions),
		PrimaryMuscle:    models.Muscle(form.PrimaryMuscle),
		SecondaryMuscles: secondaryMuscles(form.SecondaryMuscles),
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &exercise); err != nil {
			return err
		}

		_, err := model.Sync(ctx, &exercise, "equipment", form.EquipmentIDs)
		return err
	})
	if err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("name", "That name is already in use.")
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Exercise created.")

	return web.RedirectRoute("exercises.index")
}

func Show(r *web.Request) *web.Response {
	exercise, err := model.Query[models.Exercise]().WhereNull("user_id").With("equipment").FromRoute(r, "exercise")
	if err != nil {
		return web.Fail(err)
	}

	props, fail := pageProps(r)
	if fail != nil {
		return fail
	}
	props["exercise"] = models.NewExerciseResource(exercise)
	props["vocabulary"] = vocabulary()

	return inertia.Render("Exercises/Show", props)
}

func Edit(r *web.Request) *web.Response {
	exercise, err := model.Query[models.Exercise]().WhereNull("user_id").With("equipment").FromRoute(r, "exercise")
	if err != nil {
		return web.Fail(err)
	}

	props, fail := formProps(r)
	if fail != nil {
		return fail
	}
	props["exercise"] = exercise

	return inertia.Render("Exercises/Edit", props)
}

func Update(r *web.Request) *web.Response {
	exercise, err := model.Query[models.Exercise]().WhereNull("user_id").FromRoute(r, "exercise")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[exerciseForm]()
	if err != nil {
		return web.Fail(err)
	}

	taken, err := systemNameTaken(r, form.Name, &exercise)
	if err != nil {
		return web.Fail(err)
	}
	if taken {
		return web.Invalid("name", "An exercise with that name already exists.")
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

		_, err := model.Sync(ctx, &exercise, "equipment", form.EquipmentIDs)
		return err
	})
	if err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("name", "That name is already in use.")
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Exercise updated.")

	return web.RedirectRoute("exercises.index")
}

func Destroy(r *web.Request) *web.Response {
	exercise, err := model.Query[models.Exercise]().WhereNull("user_id").FromRoute(r, "exercise")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &exercise); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Exercise deleted.")

	return web.RedirectRoute("exercises.index")
}

func vocabulary() vocabularyProp {
	return vocabularyProp{
		ExerciseTypes: options(models.ExerciseTypes()),
		Categories:    options(models.ExerciseCategories()),
		Difficulties:  options(models.Difficulties()),
		TrackOptions:  options(models.TrackOptions()),
		Muscles:       options(models.Muscles()),
	}
}

type labeller interface {
	~string
	Label() string
}

func options[T labeller](values []T) []option {
	opts := make([]option, 0, len(values))
	for _, value := range values {
		opts = append(opts, option{Value: string(value), Label: value.Label()})
	}

	return opts
}

func secondaryMuscles(values []string) *db.JSON[[]string] {
	if len(values) == 0 {
		return nil
	}

	muscles := db.NewJSON(values)

	return &muscles
}

// formProps carries the shared props plus every option the create and edit
// forms need to render their selects and checkboxes.
func formProps(r *web.Request) (inertia.Props, *web.Response) {
	props, fail := pageProps(r)
	if fail != nil {
		return nil, fail
	}

	equipment, err := model.Query[models.Equipment]().OrderBy("name").Get(r)
	if err != nil {
		return nil, web.Fail(err)
	}

	props["equipment"] = equipment
	props["vocabulary"] = vocabulary()

	return props, nil
}

func pageProps(r *web.Request) (inertia.Props, *web.Response) {
	user := models.CurrentUser(r)
	if user == nil {
		return nil, web.Abort(401)
	}

	return inertia.Props{
		"appName": config.From(r).App.Name,
		"user": struct {
			Name  string `json:"name"`
			Email string `json:"email"`
		}{Name: user.Name, Email: user.Email},
	}, nil
}
