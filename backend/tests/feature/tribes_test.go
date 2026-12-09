package feature_test

import (
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTribesCanBeListedAndShownBySlug(t *testing.T) {
	client := tests.New(t)
	tribe := client.Create(factories.Tribe, func(tr *models.Tribe) {
		tr.Slug = "builders"
		tr.Name = "Coders Collective"
	})

	client.GetJSON("/api/v1/tribes").
		AssertOK().
		AssertJSONFragment(map[string]any{
			"slug": tribe.Slug,
			"name": tribe.Name,
		})

	client.GetJSON("/api/v1/tribes/builders").
		AssertOK().
		AssertJSON(map[string]any{
			"slug": "builders",
			"name": "Coders Collective",
		})

	client.GetJSON("/api/v1/tribes/missing-tribe").AssertNotFound()
}
