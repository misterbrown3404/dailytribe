package factories

import (
	"go.laravel.com/factory"
	"go.laravel.com/numeric"

	"app/models"
)

var Tribe = factory.New(func(fake *factory.Faker) models.Tribe {
	return models.Tribe{
		Slug:        fake.Unique().Slug(),
		Name:        fake.Words(2),
		Goal:        fake.Sentence(),
		Description: new(fake.Paragraph()),
		Days:        14,
		ProofType:   "GitHub Commit",
		StakeAmount: numeric.FromInt(2500),
		InviteCode:  fake.Unique().Alphanumeric(8),
	}
}).For("owner", User)
