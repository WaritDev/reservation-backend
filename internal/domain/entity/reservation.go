package entity

import "time"

// ReservationStatus represents valid states of a reservation
type ReservationStatus string

const (
	StatusPending   ReservationStatus = "PENDING"
	StatusConfirmed ReservationStatus = "CONFIRMED"
	StatusCheckedIn ReservationStatus = "CHECKED_IN"
	StatusCompleted ReservationStatus = "COMPLETED"
	StatusCancelled ReservationStatus = "CANCELLED"
)

// Reservation represents a room reservation entity
type Reservation struct {
	ID                    string            `json:"id"`
	CustomerID            string            `json:"customer_id"`
	StaffID               *string           `json:"staff_id,omitempty"`
	RoomID                string            `json:"room_id"`
	TimeSlotID            string            `json:"time_slot_id"`
	ReservationDate       time.Time         `json:"reservation_date"`
	Status                ReservationStatus `json:"status"`
	TotalPrice            int               `json:"total_price"`
	OriginalReservationID *string           `json:"original_reservation_id,omitempty"`
	DeleteAfter           time.Time         `json:"delete_after"`
}

// Room represents physical room
type Room struct {
	ID         string `json:"id"`
	RoomTypeID string `json:"room_type_id"`
	RoomNumber string `json:"room_number"`
	Status     string `json:"status"`
}

// RoomType represents room tier / category
type RoomType struct {
	ID         string `json:"id"`
	Capacity   int    `json:"capacity"`
	HourlyRate int    `json:"hourly_rate"`
}

// TimeSlot represents a time slot
type TimeSlot struct {
	ID        string    `json:"id"`
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
}

// OperatingHour represents daily operating hours
type OperatingHour struct {
	ID        string     `json:"id"`
	DayOfWeek int        `json:"day_of_week"`
	OpenTime  *time.Time `json:"open_time,omitempty"`
	CloseTime *time.Time `json:"close_time,omitempty"`
	IsClosed  bool       `json:"is_closed"`
}

// Staff represents staff member
type Staff struct {
	ID           string `json:"id"`
	GoogleUserID string `json:"google_user_id"`
	Email        string `json:"email"`
	FullName     string `json:"full_name"`
	Role         string `json:"role"`
}
