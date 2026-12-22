package feature_test

import (
	"slices"
	"strings"
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

type checkResponse struct {
	Existing []string `json:"existing"`
}

func TestCheckReturnsOnlyTheUsersOwnExistingHashes(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	mine := client.Create(factories.Photo, func(p *models.Photo) { p.UserID = user.ID })
	theirs := client.Create(factories.Photo, func(p *models.Photo) { p.UserID = other.ID })
	unknown := strings.Repeat("f", 64)

	body := client.WithToken(signIn(client, user.Email)).
		PostJSON("/api/photos/check", map[string]any{"sha256": []string{unknown, mine.SHA256, theirs.SHA256}}).
		AssertOK().
		JSON[checkResponse]()

	if !slices.Equal(body.Existing, []string{mine.SHA256}) {
		t.Fatalf("existing = %v, want only %s", body.Existing, mine.SHA256)
	}
}

func TestCheckRejectsMalformedHashes(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	token := signIn(client, user.Email)

	for _, hashes := range [][]string{
		{},
		{"not-a-hash"},
		{strings.Repeat("A", 64)},
		{strings.Repeat("a", 64), strings.Repeat("a", 64)},
	} {
		client.WithToken(token).PostJSON("/api/photos/check", map[string]any{"sha256": hashes}).AssertUnprocessable()
	}
}
