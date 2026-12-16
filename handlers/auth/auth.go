package auth

import (
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

const defaultDeviceName = "mobile"

var errInvalidCredentials = web.Errorf(http.StatusUnauthorized, "The provided credentials are incorrect.")

type register struct {
	Name       string `json:"name"`
	Email      string `json:"email" transform:"lowercase"`
	Password   string `json:"password"`
	DeviceName string `json:"device_name"`
}

func (f *register) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), rule.Unique("users", "email").IgnoreCase()),
		rule.Field(&f.Password, rule.Required, rule.Password, hash.Password),
		rule.Field(&f.DeviceName, rule.Max(255)),
	)
}

type login struct {
	Email      string `json:"email" transform:"lowercase"`
	Password   string `json:"password"`
	DeviceName string `json:"device_name"`
}

func (f *login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Password, rule.Required),
		rule.Field(&f.DeviceName, rule.Max(255)),
	)
}

func Register(r *web.Request) *web.Response {
	form, err := r.Validate[register]()
	if err != nil {
		return web.Fail(err)
	}

	password, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{Name: form.Name, Email: form.Email, Password: password}
	if err := model.Create(r, &user); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("email", "The email has already been taken.")
		}

		return web.Fail(err)
	}

	return issueResponse(r, &user, deviceName(form.DeviceName), "Registration successful.", http.StatusCreated)
}

func Login(r *web.Request) *web.Response {
	form, err := r.Validate[login]()
	if err != nil {
		return web.Fail(err)
	}

	limit := rate.PerMinute(5)
	key := "login:" + form.Email + "|" + r.IP()

	if _, err := rate.Check(r, key, limit); err != nil {
		return web.Fail(err)
	}

	user, err := userByEmail(r, form.Email)
	if err != nil {
		return web.Fail(err)
	}

	if user == nil || !hash.Check(form.Password, user.Password) {
		rate.Hit(r, key, limit)

		return web.Fail(errInvalidCredentials)
	}

	_ = rate.Clear(r, key)

	return issueResponse(r, user, deviceName(form.DeviceName), "Login successful.", http.StatusOK)
}

func Logout(r *web.Request) *web.Response {
	if err := revoke(r, r.BearerToken()); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"message": "Logged out successfully."})
}

func CurrentUser(r *web.Request) *web.Response {
	return web.JSON(models.CurrentUser(r))
}

func userByEmail(r *web.Request, email string) (*models.User, error) {
	user, err := model.Query[models.User]().WhereRaw("LOWER(email) = LOWER(?)", email).First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, nil
		}

		return nil, fmt.Errorf("find user by email: %w", err)
	}

	return &user, nil
}

func deviceName(name string) string {
	if name == "" {
		return defaultDeviceName
	}

	return name
}
