package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

func TestPactsCanBeValidatedCreatedAndRetrieved(t *testing.T) {
	client := tests.New(t)
	tribe := client.Create(factories.Tribe)

	client.PostJSON("/api/v1/pacts", map[string]any{
		"title": "",
		"days":  0,
	}).AssertUnprocessable()

	res := client.PostJSON("/api/v1/pacts", map[string]any{
		"tribe_id":    tribe.ID,
		"title":       "Ship one commit daily",
		"days":        30,
		"evidence":    "GitHub commit URL",
		"friend_name": "Sam",
	}).AssertCreated()

	created := res.JSON[struct {
		ID    int64  `json:"id"`
		Title string `json:"title"`
	}]()

	client.AssertDatabaseHas("pacts", db.Values{
		"id":       created.ID,
		"tribe_id": tribe.ID,
		"title":    "Ship one commit daily",
		"status":   "active",
	})

	client.GetJSON("/api/v1/pacts").
		AssertOK().
		AssertJSONFragment(map[string]any{
			"id":    created.ID,
			"title": "Ship one commit daily",
		})
}
