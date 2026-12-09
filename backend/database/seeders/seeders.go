package seeders

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/database/factories"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
}

func database(ctx context.Context) error {
	owner, err := factories.User.Create(ctx, func(user *models.User) {
		user.Name = "Test User"
		user.Email = "test@example.com"
	})
	if err != nil {
		return err
	}

	tribes := []db.Values{
		{
			"slug":         "builders",
			"name":         "Coders Collective",
			"goal":         "Ship one small change",
			"description":  "Take your side project from the first sketch to something a friend can try.",
			"days":         30,
			"proof_type":   "GitHub Commit",
			"stake_amount": numeric.FromInt(2500),
			"invite_code":  "BUILD30",
			"owner_id":     owner.ID,
		},
		{
			"slug":         "runners",
			"name":         "Morning Miles",
			"goal":         "Get outside for a run",
			"description":  "Pick a route that fits your morning and give a friend a reason to ask how it went.",
			"days":         14,
			"proof_type":   "Strava GPS",
			"stake_amount": numeric.FromInt(1200),
			"invite_code":  "MILES14",
			"owner_id":     owner.ID,
		},
		{
			"slug":         "readers",
			"name":         "The Reading Room",
			"goal":         "Read ten pages",
			"description":  "Finish the book on your bedside table and bring one good thought back each day.",
			"days":         21,
			"proof_type":   "Photo / Summary",
			"stake_amount": numeric.FromInt(800),
			"invite_code":  "READ21",
			"owner_id":     owner.ID,
		},
	}

	for _, values := range tribes {
		slug := values["slug"]
		delete(values, "slug")
		if _, _, err := model.FirstOrCreate[models.Tribe](ctx, db.Values{"slug": slug}, values); err != nil {
			return err
		}
	}

	return nil
}
