package repository

import (
	"context"
	"database/sql"
	"time"

	"reservation-backend/internal/domain/entity"
)

// FreeRoomResult represents room availability result for a date and time slot
type FreeRoomResult struct {
	RoomID     string `json:"room_id"`
	RoomNumber string `json:"room_number"`
	Capacity   int    `json:"capacity"`
	HourlyRate int    `json:"hourly_rate"`
}

// ReservationRepository defines persistence operations for reservations
type ReservationRepository interface {
	WithTx(tx *sql.Tx) ReservationRepository
	GetFreeRooms(ctx context.Context, reservationDate time.Time, timeSlotID string) ([]FreeRoomResult, error)
	CreateReservation(ctx context.Context, res *entity.Reservation) (*entity.Reservation, error)
	GetReservationByID(ctx context.Context, id string) (*entity.Reservation, error)
	ListReservations(ctx context.Context) ([]entity.Reservation, error)
	ListReservationsByDate(ctx context.Context, reservationDate time.Time) ([]entity.Reservation, error)
	UpdateStatus(ctx context.Context, id string, status entity.ReservationStatus) (*entity.Reservation, error)
	CancelAndRebook(ctx context.Context, originalReservationID string, newRes *entity.Reservation) (*entity.Reservation, error)
}
