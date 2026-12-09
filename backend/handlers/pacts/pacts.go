package pacts

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type StorePact struct {
	TribeID    *int64  `json:"tribe_id"`
	Title      string  `json:"title"`
	Days       int64   `json:"days"`
	Evidence   *string `json:"evidence"`
	FriendName *string `json:"friend_name"`
}

func (f *StorePact) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.TribeID, model.Exists[models.Tribe]()),
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Days, rule.Required, rule.Min(1), rule.Max(365)),
		rule.Field(&f.Evidence, rule.Max(500)),
		rule.Field(&f.FriendName, rule.Max(100)),
	)
}

func Index(r *web.Request) *web.Response {
	pacts, err := model.Query[models.Pact]().Latest("created_at").OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(pacts)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StorePact]()
	if err != nil {
		return web.Fail(err)
	}

	var userID *int64
	if auth.ID(r) != "" {
		if user := models.CurrentUser(r); user != nil {
			userID = &user.ID
		}
	}

	pact := models.Pact{
		UserID:     userID,
		TribeID:    form.TribeID,
		Title:      form.Title,
		Days:       form.Days,
		Evidence:   form.Evidence,
		FriendName: form.FriendName,
		Status:     "active",
	}

	if err := model.Create(r, &pact); err != nil {
		return web.Fail(err)
	}

	return web.JSON(pact).WithStatus(http.StatusCreated)
}

func Show(r *web.Request) *web.Response {
	pact, err := model.FromRoute[models.Pact](r, "pact")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(pact)
}
