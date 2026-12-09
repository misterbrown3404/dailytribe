package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/queuetest"

	"app/database/factories"
	"app/jobs"
	"app/services"
	"app/tests"
)

func TestVerificationEngineValidatesAndVerifiesActivities(t *testing.T) {
	client := tests.New(t)
	pact := client.Create(factories.Pact)

	client.GetJSON("/api/v1/verify").
		AssertOK().
		AssertJSON(map[string]any{
			"status":  "online",
			"service": "dailytribe-laravel-go",
		})

	client.PostJSON("/api/v1/verify", map[string]any{
		"provider": "unknown",
		"username": "",
	}).AssertUnprocessable()

	client.PostJSON("/api/v1/verify", map[string]any{
		"pact_id":      pact.ID,
		"provider":     "github",
		"username":     "octocat",
		"goal_keyword": "commit",
	}).AssertOK().AssertJSON(map[string]any{
		"success":  true,
		"provider": "github",
	})

	client.AssertDatabaseHas("verifications", db.Values{
		"pact_id":  pact.ID,
		"provider": "github",
		"username": "octocat",
		"status":   "verified",
	})
}

func TestVerificationCanDispatchAsyncJobAndCallGitHubAPI(t *testing.T) {
	client := tests.New(t)
	pact := client.Create(factories.Pact)
	queued := queuetest.New(client)

	client.PostJSON("/api/v1/verify", map[string]any{
		"pact_id":  pact.ID,
		"provider": "github",
		"username": "octocat",
		"async":    true,
	}).AssertStatus(202)

	queued.AssertPushed(func(job queuetest.Job[jobs.VerifyPact]) bool {
		return job.Job.VerificationID > 0
	})

	httpFake := httpclienttest.New(client).Respond(
		"api.github.com/users/octocat/events/public",
		httpclienttest.JSON([]map[string]string{
			{"id": "evt_12345", "type": "PushEvent"},
		}),
	)

	services.From(client.Context()).Verifier.LiveAPI = true

	var recordID int64
	queued.AssertPushed(func(job queuetest.Job[jobs.VerifyPact]) bool {
		recordID = job.Job.VerificationID
		return true
	})

	client.Attempt(jobs.VerifyPact{VerificationID: recordID}).AssertSucceeded()

	httpFake.AssertSent(func(req *httpclienttest.Request) bool {
		return req.URL == "https://api.github.com/users/octocat/events/public"
	})

	client.AssertDatabaseHas("verifications", db.Values{
		"id":          recordID,
		"external_id": "evt_12345",
		"status":      "verified",
	})
}
