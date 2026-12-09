package verifications

import (
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/jobs"
	"app/models"
	"app/services"
	"app/verification"
)

type StoreVerification struct {
	PactID      *int64  `json:"pact_id"`
	Provider    string  `json:"provider"`
	Username    string  `json:"username"`
	GoalKeyword *string `json:"goal_keyword"`
	Async       bool    `json:"async"`
}

func (f *StoreVerification) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PactID, model.Exists[models.Pact]()),
		rule.Field(&f.Provider, rule.Required, rule.In("github", "strava", "duolingo", "photo", "referee")),
		rule.Field(&f.Username, rule.Required, rule.Max(120)),
		rule.Field(&f.GoalKeyword, rule.Max(255)),
	)
}

func Index(r *web.Request) *web.Response {
	return web.JSON(map[string]any{
		"status":    "online",
		"service":   "dailytribe-laravel-go",
		"providers": []string{"github", "strava", "duolingo", "photo", "referee"},
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreVerification]()
	if err != nil {
		return web.Fail(err)
	}

	if form.Async {
		record := models.Verification{
			PactID:      form.PactID,
			Provider:    form.Provider,
			Username:    form.Username,
			GoalKeyword: form.GoalKeyword,
			Status:      "pending",
		}
		if err := model.Create(r, &record); err != nil {
			return web.Fail(err)
		}

		if _, err := queue.Dispatch(r, jobs.VerifyPact{VerificationID: record.ID}); err != nil {
			return web.Fail(err)
		}

		return web.JSON(record).WithStatus(http.StatusAccepted)
	}

	keyword := ""
	if form.GoalKeyword != nil {
		keyword = *form.GoalKeyword
	}

	result, err := services.From(r).Verifier.VerifyActivity(r, verification.Request{
		Provider:    form.Provider,
		Username:    form.Username,
		GoalKeyword: keyword,
	})
	if err != nil {
		return web.Fail(err)
	}

	if form.PactID != nil {
		now := date.Now(r)
		status := "rejected"
		if result.Success {
			status = "verified"
		}
		record := models.Verification{
			PactID:      form.PactID,
			Provider:    result.Provider,
			Username:    form.Username,
			GoalKeyword: form.GoalKeyword,
			ExternalID:  &result.ExternalID,
			Confidence:  result.Confidence,
			Status:      status,
			Message:     &result.Message,
			VerifiedAt:  &now,
		}
		if err := model.Create(r, &record); err != nil {
			return web.Fail(err)
		}
	}

	return web.JSON(result)
}
