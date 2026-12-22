package workouts

import (
	"context"
	"uuid"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type workoutForm struct {
	Name              string                  `json:"name"`
	Description       *string                 `json:"description"`
	Category          *models.WorkoutCategory `json:"category"`
	Difficulty        string                  `json:"difficulty"`
	EstimatedDuration *int64                  `json:"estimated_duration"`
	Notes             *string                 `json:"notes"`
	ExerciseIDs       []uuid.UUID             `json:"exercise_ids"`
}

func (f *workoutForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Description, rule.Max(1000)),
		rule.Field(&f.Category, rule.In(models.WorkoutCategories()...)),
		rule.Field(&f.Difficulty, rule.Required, rule.In(models.WorkoutDifficulties()...)),
		rule.Field(&f.EstimatedDuration, rule.Min(0)),
		rule.Field(&f.Notes, rule.Max(5000)),
		rule.Field(&f.ExerciseIDs, rule.Max(100)),
	)
}

// systemExerciseIDs checks a submitted exercise list before it reaches the join
// table: no id may repeat, and every id must name a system exercise, so a
// private custom exercise never lands on a public workout. An empty list is
// valid, because a workout may hold no exercises.
func systemExerciseIDs(r *web.Request, ids []uuid.UUID) *web.Response {
	seen := map[uuid.UUID]bool{}
	for _, id := range ids {
		if seen[id] {
			return web.Invalid("exercise_ids", "The exercise is listed more than once.")
		}
		seen[id] = true
	}

	if len(ids) == 0 {
		return nil
	}

	exercises, err := model.Query[models.Exercise]().
		WhereIn("id", ids).
		WhereNull("user_id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	allowed := map[uuid.UUID]bool{}
	for _, exercise := range exercises {
		allowed[exercise.ID] = true
	}
	for _, id := range ids {
		if !allowed[id] {
			return web.Invalid("exercise_ids", "The selected exercise is invalid.")
		}
	}

	return nil
}

// systemWorkoutNameTaken reports whether a system workout other than workout
// already holds name. The composite (user_id, name) index treats NULL owners as
// distinct, so the dashboard is what keeps system names unique.
func systemWorkoutNameTaken(r *web.Request, name string, workout *models.Workout) (bool, error) {
	return model.Query[models.Workout]().
		WhereNull("user_id").
		Where("name", "=", name).
		When(workout != nil, func(q *model.Builder[models.Workout]) *model.Builder[models.Workout] {
			return q.Where("id", "!=", workout.ID)
		}).
		Exists(r)
}

type indexFilters struct {
	Search     string `json:"search"`
	Difficulty string `json:"difficulty"`
	Category   string `json:"category"`
}

type option struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

type workoutVocabularyProp struct {
	Difficulties []option `json:"difficulties"`
	Categories   []option `json:"categories"`
	Muscles      []option `json:"muscles"`
}

func workoutVocabulary() workoutVocabularyProp {
	return workoutVocabularyProp{
		Difficulties: options(models.WorkoutDifficulties()),
		Categories:   options(models.WorkoutCategories()),
		Muscles:      options(models.Muscles()),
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

func Index(r *web.Request) *web.Response {
	var filters indexFilters
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	workouts, err := model.Query[models.Workout]().
		WhereNull("user_id").
		When(filters.Search != "", func(q *model.Builder[models.Workout]) *model.Builder[models.Workout] {
			return q.Where("name", "like", "%"+filters.Search+"%")
		}).
		When(filters.Difficulty != "", func(q *model.Builder[models.Workout]) *model.Builder[models.Workout] {
			return q.Where("difficulty", "=", filters.Difficulty)
		}).
		When(filters.Category != "", func(q *model.Builder[models.Workout]) *model.Builder[models.Workout] {
			return q.Where("category", "=", filters.Category)
		}).
		WithCount("exercises").
		OrderBy("name").
		Paginate(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}

	props, fail := pageProps(r)
	if fail != nil {
		return fail
	}
	props["workouts"] = workouts.WithQueryString()
	props["filters"] = filters
	props["vocabulary"] = workoutVocabulary()

	return inertia.Render("Workouts/Index", props)
}

func Create(r *web.Request) *web.Response {
	props, fail := exerciseProps(r)
	if fail != nil {
		return fail
	}

	return inertia.Render("Workouts/Create", props)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[workoutForm]()
	if err != nil {
		return web.Fail(err)
	}

	if fail := systemExerciseIDs(r, form.ExerciseIDs); fail != nil {
		return fail
	}

	taken, err := systemWorkoutNameTaken(r, form.Name, nil)
	if err != nil {
		return web.Fail(err)
	}
	if taken {
		return web.Invalid("name", "A workout with that name already exists.")
	}

	workout := models.Workout{
		Name:              form.Name,
		Description:       form.Description,
		Category:          form.Category,
		Difficulty:        models.WorkoutDifficulty(form.Difficulty),
		EstimatedDuration: form.EstimatedDuration,
		Notes:             form.Notes,
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &workout); err != nil {
			return err
		}
		if len(form.ExerciseIDs) == 0 {
			return nil
		}

		return rewritePositions(ctx, &workout, form.ExerciseIDs)
	})
	if err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("name", "That name is already in use.")
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Workout created.")

	return web.RedirectRoute("workouts.index")
}

func Show(r *web.Request) *web.Response {
	workout, err := model.Query[models.Workout]().
		WhereNull("user_id").
		WithCount("exercises").
		WithQuery("exercises", func(q *model.Builder[models.WorkoutExercise]) *model.Builder[models.WorkoutExercise] {
			return q.OrderBy("workout_exercise.position").With("equipment")
		}).
		FromRoute(r, "workout")
	if err != nil {
		return web.Fail(err)
	}

	props, fail := exerciseProps(r)
	if fail != nil {
		return fail
	}
	props["workout"] = models.NewWorkoutResource(workout)

	return inertia.Render("Workouts/Show", props)
}

// exerciseProps carries the shared props plus every exercise an administrator
// may assign and the labels the workout forms render.
func exerciseProps(r *web.Request) (inertia.Props, *web.Response) {
	props, fail := pageProps(r)
	if fail != nil {
		return nil, fail
	}

	exercises, err := model.Query[models.Exercise]().WhereNull("user_id").OrderBy("name").Get(r)
	if err != nil {
		return nil, web.Fail(err)
	}

	props["exercise_options"] = exercises
	props["vocabulary"] = workoutVocabulary()

	return props, nil
}

func Edit(r *web.Request) *web.Response {
	workout, err := model.Query[models.Workout]().WhereNull("user_id").FromRoute(r, "workout")
	if err != nil {
		return web.Fail(err)
	}

	ids, err := orderedExerciseIDs(r, &workout)
	if err != nil {
		return web.Fail(err)
	}

	props, fail := exerciseProps(r)
	if fail != nil {
		return fail
	}
	props["workout"] = workoutFormView{Workout: workout, ExerciseIDs: ids}

	return inertia.Render("Workouts/Edit", props)
}

// workoutFormView is the workout the edit form opens: the stored row plus the
// ordered exercise ids the form starts from, which the row itself doesn't carry.
type workoutFormView struct {
	models.Workout
	ExerciseIDs []uuid.UUID `json:"exercise_ids"`
}

func Update(r *web.Request) *web.Response {
	workout, err := model.Query[models.Workout]().WhereNull("user_id").FromRoute(r, "workout")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[workoutForm]()
	if err != nil {
		return web.Fail(err)
	}

	if fail := systemExerciseIDs(r, form.ExerciseIDs); fail != nil {
		return fail
	}

	taken, err := systemWorkoutNameTaken(r, form.Name, &workout)
	if err != nil {
		return web.Fail(err)
	}
	if taken {
		return web.Invalid("name", "A workout with that name already exists.")
	}

	workout.Name = form.Name
	workout.Description = form.Description
	workout.Category = form.Category
	workout.Difficulty = models.WorkoutDifficulty(form.Difficulty)
	workout.EstimatedDuration = form.EstimatedDuration
	workout.Notes = form.Notes

	// The submitted list is the whole exercise set: ids that stay keep their
	// targets and take their new position, ids that vanish are detached, and
	// new ids are appended in the order given.
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Save(ctx, &workout); err != nil {
			return err
		}

		return rewritePositions(ctx, &workout, form.ExerciseIDs)
	})
	if err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("name", "That name is already in use.")
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Workout updated.")

	return web.RedirectRoute("workouts.index")
}

func Destroy(r *web.Request) *web.Response {
	workout, err := model.Query[models.Workout]().WhereNull("user_id").FromRoute(r, "workout")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &workout); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Workout deleted.")

	return web.RedirectRoute("workouts.index")
}

// orderedExerciseIDs reads a workout's exercise IDs in display order, so every
// caller works against positions 0..n-1.
func orderedExerciseIDs(ctx context.Context, workout *models.Workout) ([]uuid.UUID, error) {
	exercises, err := model.Related[models.WorkoutExercise](workout, "exercises").
		OrderBy("workout_exercise.position").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	ids := make([]uuid.UUID, len(exercises))
	for i, exercise := range exercises {
		ids[i] = exercise.ID
	}

	return ids, nil
}

// rewritePositions writes only the position column of each join row, so the
// target configuration an exercise carries survives a reorder. It links exactly
// ids, so an id left out is detached.
func rewritePositions(ctx context.Context, workout *models.Workout, ids []uuid.UUID) error {
	links := map[uuid.UUID]db.Values{}
	for i, id := range ids {
		links[id] = db.Values{"position": i}
	}

	_, err := model.SyncWith(ctx, workout, "exercises", links)

	return err
}

type assignForm struct {
	ExerciseIDs []uuid.UUID `json:"exercise_ids"`
}

func (f *assignForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ExerciseIDs, rule.Required, rule.Max(100)),
	)
}

func AssignExercises(r *web.Request) *web.Response {
	workout, err := model.Query[models.Workout]().WhereNull("user_id").FromRoute(r, "workout")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[assignForm]()
	if err != nil {
		return web.Fail(err)
	}

	if fail := systemExerciseIDs(r, form.ExerciseIDs); fail != nil {
		return fail
	}

	current, err := orderedExerciseIDs(r, &workout)
	if err != nil {
		return web.Fail(err)
	}

	existing := map[uuid.UUID]bool{}
	for _, id := range current {
		existing[id] = true
	}
	for _, id := range form.ExerciseIDs {
		if existing[id] {
			return web.Invalid("exercise_ids", "The exercise is already assigned to this workout.")
		}
	}

	if err := rewritePositions(r, &workout, append(current, form.ExerciseIDs...)); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Exercises added.")

	return web.RedirectRoute("workouts.show", "workout", workout.ID)
}

func RemoveExercise(r *web.Request) *web.Response {
	workout, err := model.Query[models.Workout]().WhereNull("user_id").FromRoute(r, "workout")
	if err != nil {
		return web.Fail(err)
	}

	exercise, err := model.FromRoute[models.Exercise](r, "exercise")
	if err != nil {
		return web.Fail(err)
	}

	current, err := orderedExerciseIDs(r, &workout)
	if err != nil {
		return web.Fail(err)
	}

	next := make([]uuid.UUID, 0, len(current))
	found := false
	for _, id := range current {
		if id == exercise.ID {
			found = true
			continue
		}
		next = append(next, id)
	}
	if !found {
		return web.Abort(404)
	}

	if err := rewritePositions(r, &workout, next); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Exercise removed.")

	return web.RedirectRoute("workouts.show", "workout", workout.ID)
}

type reorderForm struct {
	ExerciseIDs []uuid.UUID `json:"exercise_ids"`
}

func (f *reorderForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ExerciseIDs, rule.Max(100)),
	)
}

func ReorderExercises(r *web.Request) *web.Response {
	workout, err := model.Query[models.Workout]().WhereNull("user_id").FromRoute(r, "workout")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[reorderForm]()
	if err != nil {
		return web.Fail(err)
	}

	current, err := orderedExerciseIDs(r, &workout)
	if err != nil {
		return web.Fail(err)
	}

	if len(form.ExerciseIDs) != len(current) {
		return web.Invalid("exercise_ids", "The exercise order does not match the workout.")
	}

	existing := map[uuid.UUID]bool{}
	for _, id := range current {
		existing[id] = true
	}

	seen := map[uuid.UUID]bool{}
	for _, id := range form.ExerciseIDs {
		if seen[id] {
			return web.Invalid("exercise_ids", "The exercise is listed more than once.")
		}
		seen[id] = true

		if !existing[id] {
			return web.Invalid("exercise_ids", "The exercise order does not match the workout.")
		}
	}

	if err := rewritePositions(r, &workout, form.ExerciseIDs); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Exercise order updated.")

	return web.RedirectRoute("workouts.show", "workout", workout.ID)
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
