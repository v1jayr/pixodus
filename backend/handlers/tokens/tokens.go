package tokens

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type SignIn struct {
	Email      string `json:"email" transform:"lowercase"`
	Password   string `json:"password"`
	DeviceName string `json:"device_name"`
}

func (f *SignIn) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required, hash.Password),
		rule.Field(&f.DeviceName, rule.Required, rule.Max(255)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SignIn]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := auth.Validate[models.User](r, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		return web.Invalid("email", "These credentials do not match our records.")
	}

	plain := "pxd_" + rand.Text()
	token := models.APIToken{UserID: user.ID, Name: form.DeviceName, TokenHash: hashOf(plain)}
	if err := model.Create(r, &token); err != nil {
		return web.Fail(err)
	}

	return web.Created(map[string]any{"token": plain, "user": user})
}

func Destroy(r *web.Request) *web.Response {
	user := r.User[models.User]()

	deleted, err := model.Query[models.APIToken]().
		WhereEq("user_id", user.ID).
		WhereEq("token_hash", hashOf(r.BearerToken())).
		Delete(r)
	if err != nil {
		return web.Fail(err)
	}
	if deleted == 0 {
		return web.Abort(http.StatusNotFound)
	}

	return web.NoContent()
}

// User is the request guard for API routes: it finds the user by bearer token.
func User(r *web.Request) (*models.User, error) {
	plain := r.BearerToken()
	if plain == "" {
		return nil, nil
	}

	owners := model.Query[models.APIToken]().WhereEq("token_hash", hashOf(plain)).Select("user_id")
	user, err := model.Query[models.User]().WhereIn("id", owners).First(r)

	return auth.Found(&user, err)
}

func hashOf(plain string) string {
	sum := sha256.Sum256([]byte(plain))

	return hex.EncodeToString(sum[:])
}
