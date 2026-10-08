package repository

import (
	"context"
	"time"

	"reservation-backend/internal/domain/entity"
)

// ReservationRepository defines persistence operations for reservations
type ReservationRepository interface {
	AllocateRoom(ctx context.Context, roomTypeID string, startTime, endTime time.Time) (string, error)
	CreateReservation(ctx context.Context, res *entity.Reservation) (*entity.Reservation, error)
	GetReservationByID(ctx context.Context, id string) (*entity.Reservation, error)
	ListReservations(ctx context.Context) ([]entity.Reservation, error)
	UpdateStatus(ctx context.Context, id string, status entity.ReservationStatus) (*entity.Reservation, error)
}
