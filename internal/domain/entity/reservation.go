package entity

import "time"

// ReservationStatus represents valid states of a reservation
type ReservationStatus string

const (
	StatusLocked    ReservationStatus = "locked"
	StatusConfirmed ReservationStatus = "confirmed"
	StatusInSession ReservationStatus = "in_session"
	StatusComplete  ReservationStatus = "complete"
	StatusCancelled ReservationStatus = "cancelled"
)

// Reservation represents a room reservation entity
type Reservation struct {
	ID                  string            `json:"id"`
	ShopID              string            `json:"shop_id"`
	RoomID              string            `json:"room_id"`
	CustomerID          *string           `json:"customer_id,omitempty"`
	Status              ReservationStatus `json:"status"`
	SlotRange           string            `json:"slot_range"`
	BookedStartTime     time.Time         `json:"booked_start_time"`
	BookedEndTime       time.Time         `json:"booked_end_time"`
	DepositAmountSatang int               `json:"deposit_amount_satang"`
	CreatedAt           time.Time         `json:"created_at"`
}

// Room represents physical room
type Room struct {
	ID         string    `json:"id"`
	ShopID     string    `json:"shop_id"`
	RoomTypeID string    `json:"room_type_id"`
	Name       string    `json:"name"`
	SortOrder  int       `json:"sort_order"`
	IsActive   bool      `json:"is_active"`
	CreatedAt  time.Time `json:"created_at"`
}

// RoomType represents room tier / category
type RoomType struct {
	ID                string    `json:"id"`
	ShopID            string    `json:"shop_id"`
	Name              string    `json:"name"`
	Capacity          int       `json:"capacity"`
	TurnaroundMinutes int       `json:"turnaround_minutes"`
	HourlyRateSatang  int       `json:"hourly_rate_satang"`
	CreatedAt         time.Time `json:"created_at"`
}
