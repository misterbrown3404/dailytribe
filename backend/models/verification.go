package models

import "time"

type Verification struct {
	ID          int64      `json:"id"`
	PactID      *int64     `json:"pact_id"`
	Provider    string     `json:"provider"`
	Username    string     `json:"username"`
	GoalKeyword *string    `json:"goal_keyword"`
	ExternalID  *string    `json:"external_id"`
	Confidence  float64    `json:"confidence" db:",default"`
	Status      string     `json:"status" db:",default"`
	Message     *string    `json:"message"`
	VerifiedAt  *time.Time `json:"verified_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	Pact *Pact `json:"pact,omitzero" model:"belongs_to"`
}
