package feature_test

import (
	"net/url"
	"testing"

	"app/access"
	"app/database/factories"
	"app/tests"
)

func TestGuestsAreRedirectedFromProtectedPagesToLogin(t *testing.T) {
	client := tests.New(t)

	client.Get("/dashboard").AssertRedirect("/login").AssertInertia("Auth/Login")
	client.Get("/").AssertRedirect("/login").AssertInertia("Auth/Login")
}

func TestTheLoginPageRendersWithoutRegistration(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").
		AssertOK().
		AssertInertia("Auth/Login").
		AssertDontSee("Sign up").
		AssertDontSee("Create an account")

	client.Get("/register").AssertNotFound()
	client.Post("/register", url.Values{"email": {"new@example.com"}, "password": {"secret"}}).AssertNotFound()
}

func TestLoginRejectsInvalidCredentials(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.From("/login").Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"not-the-password"},
	}).
		AssertRedirectBackWithErrors("email").
		AssertGuest()
}

func TestLoginRequiresEmailAndPassword(t *testing.T) {
	client := tests.New(t)

	client.From("/login").Post("/login", url.Values{}).
		AssertRedirectBackWithErrors("email", "password").
		AssertGuest()
}

func TestUsersCanLogInAndSeeTheDashboard(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"password"},
	}).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&user).
		AssertInertia("Dashboard").
		AssertProp("user.name", user.Name).
		AssertProp("user.email", user.Email)
}

func TestAuthenticatedUsersAreSentAwayFromLogin(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).WithoutRedirects().Get("/login").AssertRedirect("/dashboard")
	client.ActingAs(&user).WithoutRedirects().Get("/").AssertRedirect("/dashboard")
}

func TestUsersCanLogOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"password"},
	}).AssertRedirect("/dashboard")

	client.Post("/logout", nil).
		AssertRedirect("/login").
		AssertGuest()

	client.Get("/dashboard").AssertRedirect("/login")
}

func TestTheDashboardSharesTheCanMap(t *testing.T) {
	client := tests.New(t)
	client.Seed("access")

	viewer := grantUser(client, access.RolesView)

	can := map[string]bool{}
	for _, ability := range access.Catalog() {
		can[ability] = false
	}
	can[access.RolesView] = true

	client.ActingAs(&viewer).Get("/dashboard").
		AssertOK().
		AssertInertia("Dashboard").
		AssertProp("can", can)
}

func TestRepeatedFailedLoginsAreThrottled(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	credentials := url.Values{
		"email":    {user.Email},
		"password": {"not-the-password"},
	}

	for range 5 {
		client.From("/login").WithIP("203.0.113.7").Post("/login", credentials).
			AssertRedirectBackWithErrors("email").
			AssertGuest()
	}

	client.From("/login").WithIP("203.0.113.7").Post("/login", credentials).
		AssertRedirectBackWithErrors("email").
		AssertSee("Too many login attempts").
		AssertGuest()
}
