package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

type signInResponse struct {
	Token string      `json:"token"`
	User  models.User `json:"user"`
}

func signIn(client *laraveltest.Client, email string) string {
	return client.PostJSON("/api/tokens", map[string]string{
		"email":       email,
		"password":    "password",
		"device_name": "Test iPhone",
	}).AssertCreated().JSON[signInResponse]().Token
}

func TestUsersCanSignInWithTheirPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	body := client.PostJSON("/api/tokens", map[string]string{
		"email":       strings.ToUpper(user.Email),
		"password":    "password",
		"device_name": "Test iPhone",
	}).AssertCreated().JSON[signInResponse]()

	if !strings.HasPrefix(body.Token, "pxd_") {
		t.Fatalf("token %q should start with pxd_", body.Token)
	}
	if body.User.ID != user.ID {
		t.Fatalf("signed in as user %d, want %d", body.User.ID, user.ID)
	}
	client.AssertDatabaseHas("api_tokens", map[string]any{"user_id": user.ID, "name": "Test iPhone"})
	client.AssertDatabaseMissing("api_tokens", map[string]any{"token_hash": body.Token})
}

func TestSignInRejectsAWrongPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.PostJSON("/api/tokens", map[string]string{
		"email":       user.Email,
		"password":    "wrong-password",
		"device_name": "Test iPhone",
	}).AssertInvalid("email")

	client.AssertDatabaseCount("api_tokens", 0)
}

func TestSignInRequiresAllFields(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/tokens", map[string]string{}).AssertInvalid("email", "password", "device_name")
}

func TestProtectedRoutesRejectMissingAndUnknownTokens(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/photos/check", map[string]any{}).AssertUnauthorized()
	client.WithToken("pxd_not-a-real-token").PostJSON("/api/photos/check", map[string]any{}).AssertUnauthorized()
}

func TestSigningOutRevokesOnlyTheCurrentToken(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	phone := signIn(client, user.Email)
	laptop := signIn(client, user.Email)

	client.WithToken(phone).DeleteJSON("/api/tokens/current").AssertNoContent()

	client.WithToken(phone).DeleteJSON("/api/tokens/current").AssertUnauthorized()
	client.WithToken(laptop).PostJSON("/api/photos/check", map[string]any{"sha256": []string{strings.Repeat("a", 64)}}).AssertOK()
}
