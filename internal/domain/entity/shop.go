package entity

import "time"

// Shop represents a merchant / branch tenant
type Shop struct {
	ID        string    `json:"id"`
	Slug      string    `json:"slug"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

// Customer represents customer record
type Customer struct {
	ID         string  `json:"id"`
	LineUserID string  `json:"line_user_id"`
	FullName   string  `json:"full_name"`
	Phone      *string `json:"phone,omitempty"`
}
