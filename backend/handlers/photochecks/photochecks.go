package photochecks

import (
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Check struct {
	SHA256 []string `json:"sha256"`
}

func (f *Check) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SHA256, rule.Required, rule.Max(1000), rule.Each(rule.Regex("^[0-9a-f]{64}$"), rule.Distinct)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Check]()
	if err != nil {
		return web.Fail(err)
	}

	existing, err := model.Query[models.Photo]().
		WhereEq("user_id", r.User[models.User]().ID).
		WhereIn("sha256", form.SHA256).
		OrderBy("sha256").
		Pluck[string](r, "sha256")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"existing": existing})
}
