package domain

import (
	"context"
	"time"
)

type ReservationStatus string

const (
	ReservationPending   ReservationStatus = "PENDING"
	ReservationConfirmed ReservationStatus = "CONFIRMED"
	ReservationCancelled ReservationStatus = "CANCELLED"
)

// Reservation represents the core business entity
type Reservation struct {
	ID          uint              `json:"id" gorm:"primaryKey"`
	CustomerName string           `json:"customer_name" gorm:"not null"`
	Email       string            `json:"email" gorm:"not null;index"`
	Phone       string            `json:"phone" gorm:"not null"`
	PartySize   int               `json:"party_size" gorm:"not null"`
	ReserveTime time.Time         `json:"reserve_time" gorm:"not null"`
	Status      ReservationStatus `json:"status" gorm:"default:'PENDING'"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

// ReservationRepository defines data access methods for reservations
type ReservationRepository interface {
	Create(ctx context.Context, reservation *Reservation) error
	GetByID(ctx context.Context, id uint) (*Reservation, error)
	List(ctx context.Context) ([]Reservation, error)
	Update(ctx context.Context, reservation *Reservation) error
	Delete(ctx context.Context, id uint) error
}

// ReservationUseCase defines the business logic operations for reservations
type ReservationUseCase interface {
	CreateReservation(ctx context.Context, r *Reservation) error
	GetReservation(ctx context.Context, id uint) (*Reservation, error)
	ListReservations(ctx context.Context) ([]Reservation, error)
	CancelReservation(ctx context.Context, id uint) error
}
