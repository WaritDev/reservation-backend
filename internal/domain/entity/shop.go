package entity

import "time"

// Shop represents a merchant / branch tenant
type Shop struct {
	ID        string    `json:"id"`
	Slug      string    `json:"slug"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

// Customer represents a line or walk-in customer
type Customer struct {
	ID         string    `json:"id"`
	ShopID     string    `json:"shop_id"`
	LineUserID *string   `json:"line_user_id,omitempty"`
	Name       string    `json:"name"`
	Phone      *string   `json:"phone,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}
