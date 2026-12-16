package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

const (
	secretBytes     = 32
	maxSecretLength = 128
)

type tokenResponse struct {
	Message   string   `json:"message"`
	User      authUser `json:"user"`
	Token     string   `json:"token"`
	TokenType string   `json:"token_type"`
}

type authUser struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// Guard authenticates a request from its bearer token, returning nil when the
// token is missing, malformed, revoked, or belongs to no user.
func Guard(r *web.Request) (*models.User, error) {
	id, secret, ok := parseToken(r.BearerToken())
	if !ok {
		return nil, nil
	}

	token, err := model.Query[models.PersonalAccessToken]().WhereEq("id", id).First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, nil
		}

		return nil, fmt.Errorf("find access token: %w", err)
	}

	if subtle.ConstantTimeCompare([]byte(token.Token), []byte(hashSecret(secret))) != 1 {
		return nil, nil
	}

	user, err := model.Query[models.User]().WhereEq("id", token.UserID).First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, nil
		}

		return nil, fmt.Errorf("find access token owner: %w", err)
	}

	return &user, nil
}

// issueResponse stores a fresh token for user and answers with the documented
// authentication body, returning the plain token only from this response.
func issueResponse(r *web.Request, user *models.User, device, message string, status int) *web.Response {
	token, err := issue(r, user, device)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(tokenResponse{
		Message:   message,
		User:      authUser{ID: user.ID, Name: user.Name, Email: user.Email},
		Token:     token,
		TokenType: "Bearer",
	}).WithStatus(status)
}

func issue(r *web.Request, user *models.User, device string) (string, error) {
	secret := make([]byte, secretBytes)
	if _, err := rand.Read(secret); err != nil {
		return "", fmt.Errorf("generate access token: %w", err)
	}
	plain := hex.EncodeToString(secret)

	token := models.PersonalAccessToken{
		UserID: user.ID,
		Name:   device,
		Token:  hashSecret(plain),
	}
	if err := model.Create(r, &token); err != nil {
		return "", fmt.Errorf("store access token: %w", err)
	}

	return fmt.Sprintf("%d|%s", token.ID, plain), nil
}

// revoke deletes only the row matching the presented token, leaving every
// other token of the same user valid.
func revoke(r *web.Request, bearer string) error {
	id, secret, ok := parseToken(bearer)
	if !ok {
		return nil
	}

	if _, err := model.Query[models.PersonalAccessToken]().
		WhereEq("id", id).
		WhereEq("token", hashSecret(secret)).
		Delete(r); err != nil {
		return fmt.Errorf("revoke access token: %w", err)
	}

	return nil
}

// parseToken splits an "id|secret" token without touching the database, so
// obviously invalid input can never become a query.
func parseToken(bearer string) (int64, string, bool) {
	idText, secret, found := strings.Cut(bearer, "|")
	if !found || strings.Contains(secret, "|") {
		return 0, "", false
	}

	id, err := strconv.ParseInt(idText, 10, 64)
	if err != nil || id < 1 {
		return 0, "", false
	}

	if secret == "" || len(secret) > maxSecretLength {
		return 0, "", false
	}

	return id, secret, true
}

func hashSecret(secret string) string {
	sum := sha256.Sum256([]byte(secret))

	return hex.EncodeToString(sum[:])
}
