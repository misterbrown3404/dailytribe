package models

import "time"

type Pact struct {
	ID         int64     `json:"id"`
	UserID     *int64    `json:"user_id"`
	TribeID    *int64    `json:"tribe_id"`
	Title      string    `json:"title"`
	Days       int64     `json:"days" db:",default"`
	Evidence   *string   `json:"evidence"`
	FriendName *string   `json:"friend_name"`
	Status     string    `json:"status" db:",default"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	User          *User          `json:"user,omitzero" model:"belongs_to"`
	Tribe         *Tribe         `json:"tribe,omitzero" model:"belongs_to"`
	Verifications []Verification `json:"verifications,omitzero" model:"has_many"`
}
