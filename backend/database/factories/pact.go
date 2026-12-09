package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Pact = factory.New(func(fake *factory.Faker) models.Pact {
	return models.Pact{
		Title:      fake.Sentence(),
		Days:       14,
		Evidence:   new(fake.Sentence()),
		FriendName: new(fake.FirstName()),
		Status:     "active",
	}
})
