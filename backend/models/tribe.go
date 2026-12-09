package models

import (
	"time"

	"go.laravel.com/numeric"
)

type Tribe struct {
	ID          int64           `json:"id"`
	Slug        string          `json:"slug"`
	Name        string          `json:"name"`
	Goal        string          `json:"goal"`
	Description *string         `json:"description"`
	Days        int64           `json:"days" db:",default"`
	ProofType   string          `json:"proof_type"`
	StakeAmount numeric.Decimal `json:"stake_amount" db:",default"`
	InviteCode  string          `json:"invite_code"`
	OwnerID     int64           `json:"owner_id"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`

	Owner *User  `json:"owner,omitzero" model:"belongs_to"`
	Pacts []Pact `json:"pacts,omitzero" model:"has_many"`
}

func (Tribe) RouteKeyName() string {
	return "slug"
}
