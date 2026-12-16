package feature_test

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"

	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

type authResponse struct {
	Message string `json:"message"`
	User    struct {
		ID    int64  `json:"id"`
		Name  string `json:"name"`
		Email string `json:"email"`
	} `json:"user"`
	Token     string `json:"token"`
	TokenType string `json:"token_type"`
}

func registration(name, email string) map[string]any {
	return map[string]any{
		"name":     name,
		"email":    email,
		"password": "secret123",
	}
}

func registerUser(t *testing.T, client *laraveltest.Client, payload map[string]any) authResponse {
	t.Helper()

	body := client.PostJSON("/api/register", payload).AssertCreated().JSON[authResponse]()
	if body.Token == "" {
		t.Fatal("register returned no token")
	}

	return body
}

func findUser(t *testing.T, client *laraveltest.Client, id int64) models.User {
	t.Helper()

	user, err := model.Find[models.User](client.Context(), id)
	if err != nil {
		t.Fatalf("find user %d: %v", id, err)
	}

	return user
}

func findToken(t *testing.T, client *laraveltest.Client, userID int64, name string) models.PersonalAccessToken {
	t.Helper()

	tokens, err := model.Query[models.PersonalAccessToken]().WhereEq("user_id", userID).Get(client.Context())
	if err != nil {
		t.Fatalf("list tokens for user %d: %v", userID, err)
	}
	for _, token := range tokens {
		if token.Name == name {
			return token
		}
	}

	t.Fatalf("user %d has no token named %q", userID, name)

	return models.PersonalAccessToken{}
}

func TestRegisterCreatesAUserAndIssuesAWorkingToken(t *testing.T) {
	client := tests.New(t)

	body := registerUser(t, client, map[string]any{
		"name":        "Jane Doe",
		"email":       "jane@example.com",
		"password":    "secret123",
		"device_name": "iPhone",
	})

	if body.Message != "Registration successful." {
		t.Errorf("message %q, want Registration successful.", body.Message)
	}
	if body.TokenType != "Bearer" {
		t.Errorf("token_type %q, want Bearer", body.TokenType)
	}
	if body.User.ID == 0 || body.User.Name != "Jane Doe" || body.User.Email != "jane@example.com" {
		t.Errorf("user %+v, want id, Jane Doe, jane@example.com", body.User)
	}

	user := findUser(t, client, body.User.ID)
	if user.Email != "jane@example.com" {
		t.Errorf("stored email %q, want jane@example.com", user.Email)
	}
	if !hash.Check("secret123", user.Password) {
		t.Error("the password was not stored as a hash")
	}

	_, plain, _ := strings.Cut(body.Token, "|")
	sum := sha256.Sum256([]byte(plain))
	token := findToken(t, client, user.ID, "iPhone")
	if token.Token != hex.EncodeToString(sum[:]) {
		t.Error("the plain token was not stored as a SHA-256 hash")
	}

	client.WithToken(body.Token).GetJSON("/api/user").
		AssertOK().
		AssertJSONPath("id", user.ID).
		AssertJSONPath("email", "jane@example.com")
}

func TestRegisterNormalizesTheEmail(t *testing.T) {
	client := tests.New(t)

	body := registerUser(t, client, registration("John Doe", "JOHN@EXAMPLE.COM"))

	if body.User.Email != "john@example.com" {
		t.Errorf("response email %q, want john@example.com", body.User.Email)
	}
	if stored := findUser(t, client, body.User.ID); stored.Email != "john@example.com" {
		t.Errorf("stored email %q, want john@example.com", stored.Email)
	}
}

func TestRegisterValidatesItsInput(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/register", map[string]any{}).
		AssertUnprocessable().
		AssertInvalid("name", "email", "password")

	client.PostJSON("/api/register", map[string]any{
		"name":     "Jane Doe",
		"email":    "not-an-email",
		"password": "secret123",
	}).AssertUnprocessable().AssertInvalid("email")

	client.PostJSON("/api/register", map[string]any{
		"name":        "Jane Doe",
		"email":       "jane@example.com",
		"password":    "short",
		"device_name": strings.Repeat("x", 256),
	}).
		AssertUnprocessable().
		AssertInvalid("password", "device_name")
}

func TestRegisterRejectsDuplicateEmails(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User, func(user *models.User) {
		user.Email = "jane@example.com"
	})

	client.PostJSON("/api/register", registration("Jane Doe", "jane@example.com")).
		AssertUnprocessable().
		AssertInvalid("email").
		AssertInvalidMessage("email", "has already been taken")

	client.PostJSON("/api/register", registration("Jane Doe", "JANE@EXAMPLE.COM")).
		AssertUnprocessable().
		AssertInvalid("email").
		AssertInvalidMessage("email", "has already been taken")
}

// Two registrations racing past the validation-time unique check both reach
// the insert, where the unique index must translate into a 422 rather than a
// server error.
func TestConcurrentRegistrationsWithTheSameEmailNeverFailWithAServerError(t *testing.T) {
	client := tests.New(t)
	payload := registration("Jane Doe", "jane@example.com")

	const attempts = 6
	statuses := make([]int, attempts)

	var wg sync.WaitGroup
	for i := range attempts {
		wg.Add(1)
		go func() {
			defer wg.Done()
			statuses[i] = client.PostJSON("/api/register", payload).Status
		}()
	}
	wg.Wait()

	var created int
	for _, status := range statuses {
		switch status {
		case http.StatusCreated:
			created++
		case http.StatusUnprocessableEntity:
		default:
			t.Errorf("status %d, want 201 or 422", status)
		}
	}
	if created != 1 {
		t.Errorf("registered %d users, want exactly 1", created)
	}
}

func TestRegisterStoresTheDeviceName(t *testing.T) {
	client := tests.New(t)

	defaulted := registerUser(t, client, registration("Jane Doe", "jane@example.com"))
	findToken(t, client, defaulted.User.ID, "mobile")

	custom := registerUser(t, client, map[string]any{
		"name":        "John Doe",
		"email":       "john@example.com",
		"password":    "secret123",
		"device_name": "Pixel",
	})
	findToken(t, client, custom.User.ID, "Pixel")
}

func TestLoginIssuesADistinctToken(t *testing.T) {
	client := tests.New(t)
	registered := registerUser(t, client, registration("Jane Doe", "jane@example.com"))

	login := client.PostJSON("/api/login", map[string]any{
		"email":       "jane@example.com",
		"password":    "secret123",
		"device_name": "Pixel",
	}).AssertOK().JSON[authResponse]()

	if login.Message != "Login successful." {
		t.Errorf("message %q, want Login successful.", login.Message)
	}
	if login.TokenType != "Bearer" {
		t.Errorf("token_type %q, want Bearer", login.TokenType)
	}
	if login.Token == registered.Token {
		t.Error("login returned the token already issued at registration")
	}
	if login.User.ID != registered.User.ID {
		t.Errorf("login user id %d, want %d", login.User.ID, registered.User.ID)
	}

	findToken(t, client, registered.User.ID, "Pixel")
	client.WithToken(login.Token).GetJSON("/api/user").AssertOK()
}

func TestLoginHidesWhetherTheEmailExists(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User, func(user *models.User) {
		user.Email = "jane@example.com"
	})

	wrongPassword := client.PostJSON("/api/login", map[string]any{
		"email":    "jane@example.com",
		"password": "not-the-password",
	}).AssertUnauthorized()

	unknownEmail := client.PostJSON("/api/login", map[string]any{
		"email":    "nobody@example.com",
		"password": "secret123",
	}).AssertUnauthorized()

	wrongPassword.AssertJSON(map[string]any{"message": "The provided credentials are incorrect."})
	unknownEmail.AssertJSON(map[string]any{"message": "The provided credentials are incorrect."})

	if wrongPassword.Body != unknownEmail.Body {
		t.Errorf("bodies differ: %q vs %q", wrongPassword.Body, unknownEmail.Body)
	}
}

func TestLoginAcceptsMixedCaseEmails(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User, func(user *models.User) {
		user.Email = "jane@example.com"
	})

	client.PostJSON("/api/login", map[string]any{
		"email":    "JANE@EXAMPLE.COM",
		"password": "password",
	}).
		AssertOK().
		AssertJSONPath("user.email", "jane@example.com")
}

func TestLoginFindsUsersStoredWithMixedCaseEmails(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User, func(user *models.User) {
		user.Email = "Jane@Example.com"
	})

	client.PostJSON("/api/login", map[string]any{
		"email":    "jane@example.com",
		"password": "password",
	}).AssertOK().AssertJSONPath("user.email", "Jane@Example.com")
}

func TestRepeatedFailedAPILoginsAreThrottled(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	credentials := map[string]any{"email": user.Email, "password": "not-the-password"}

	for range 5 {
		client.WithIP("203.0.113.7").PostJSON("/api/login", credentials).AssertUnauthorized()
	}

	client.WithIP("203.0.113.7").PostJSON("/api/login", credentials).
		AssertTooManyRequests().
		AssertHeaderPresent("Retry-After").
		AssertJSON(map[string]any{"message": "Too Many Attempts."})
}

func TestSuccessfulAPILoginClearsTheThrottleCounter(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	wrong := map[string]any{"email": user.Email, "password": "not-the-password"}

	for range 4 {
		client.WithIP("203.0.113.8").PostJSON("/api/login", wrong).AssertUnauthorized()
	}

	client.WithIP("203.0.113.8").PostJSON("/api/login", map[string]any{
		"email":    user.Email,
		"password": "password",
	}).AssertOK()

	for range 4 {
		client.WithIP("203.0.113.8").PostJSON("/api/login", wrong).AssertUnauthorized()
	}
}

func TestProtectedEndpointsRejectBadTokens(t *testing.T) {
	client := tests.New(t)
	registered := registerUser(t, client, registration("Jane Doe", "jane@example.com"))
	id, secret, _ := strings.Cut(registered.Token, "|")

	unauthenticated := map[string]any{"message": "Unauthenticated."}

	client.GetJSON("/api/user").
		AssertUnauthorized().
		AssertJSON(unauthenticated)

	tokens := map[string]string{
		"missing id":       "|" + secret,
		"non-numeric id":   "abc|" + secret,
		"malformed":        "not-a-token",
		"multi-separator":  id + "|" + secret + "|extra",
		"empty secret":     id + "|",
		"oversized secret": id + "|" + strings.Repeat("a", 129),
		"unknown id":       "999999|" + secret,
		"wrong secret":     id + "|" + strings.Repeat("0", len(secret)),
	}

	for name, token := range tokens {
		t.Run(name, func(t *testing.T) {
			client.WithToken(token).GetJSON("/api/user").
				AssertUnauthorized().
				AssertJSON(unauthenticated)
			client.WithToken(token).PostJSON("/api/logout", nil).AssertUnauthorized()
		})
	}
}

func TestLogoutRevokesOnlyThePresentedToken(t *testing.T) {
	client := tests.New(t)

	first := registerUser(t, client, registration("Jane Doe", "jane@example.com"))
	second := client.PostJSON("/api/login", map[string]any{
		"email":       "jane@example.com",
		"password":    "secret123",
		"device_name": "Pixel",
	}).AssertOK().JSON[authResponse]()

	client.WithToken(first.Token).PostJSON("/api/logout", nil).
		AssertOK().
		AssertJSON(map[string]any{"message": "Logged out successfully."})

	client.WithToken(first.Token).GetJSON("/api/user").AssertUnauthorized()
	client.WithToken(second.Token).GetJSON("/api/user").AssertOK()
}

func TestTheCurrentUserHidesSecretFields(t *testing.T) {
	client := tests.New(t)
	registered := registerUser(t, client, registration("Jane Doe", "jane@example.com"))

	client.WithToken(registered.Token).GetJSON("/api/user").
		AssertOK().
		AssertJSONPath("id", registered.User.ID).
		AssertJSONPath("name", "Jane Doe").
		AssertJSONPath("email", "jane@example.com").
		AssertJSONMissingPath("password").
		AssertJSONMissingPath("remember_token")
}

func TestWebSessionsAndAPITokensStaySeparate(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/dashboard")

	client.GetJSON("/api/user").AssertUnauthorized()
	client.GetJSON("/api/version").AssertOK()

	registered := registerUser(t, client, registration("Jane Doe", "jane@example.com"))

	client.NewBrowser().WithToken(registered.Token).Get("/dashboard").AssertRedirect("/login")
}
