package models

import "time"

type Link struct {
	ID        int64     `json:"id"`
	UserID    *int64    `json:"user_id"`
	Title     *string   `json:"title"`
	URL       string    `json:"url"`
	Votes     int64     `json:"votes" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}
