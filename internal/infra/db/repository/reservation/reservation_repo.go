package reservation

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"reservation-backend/internal/domain/entity"
	"reservation-backend/internal/domain/errs"
	"reservation-backend/internal/domain/repository"
	"reservation-backend/internal/infra/db/model_gen"

	"github.com/google/uuid"
)

type reservationRepository struct {
	db      *sql.DB
	queries *model_gen.Queries
}

// NewReservationRepository creates a new ReservationRepository using sqlc
func NewReservationRepository(db *sql.DB) repository.ReservationRepository {
	var q *model_gen.Queries
	if db != nil {
		q = model_gen.New(db)
	}
	return &reservationRepository{
		db:      db,
		queries: q,
	}
}

func (r *reservationRepository) WithTx(tx *sql.Tx) repository.ReservationRepository {
	if tx == nil || r.queries == nil {
		return r
	}
	return &reservationRepository{
		db:      r.db,
		queries: r.queries.WithTx(tx),
	}
}

func (r *reservationRepository) GetFreeRooms(ctx context.Context, reservationDate time.Time, timeSlotID string) ([]repository.FreeRoomResult, error) {
	if r.queries == nil {
		return nil, errs.ErrDatabaseUnavailable
	}

	slotUUID, err := uuid.Parse(timeSlotID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid time_slot_id", errs.ErrInvalidInput)
	}

	rows, err := r.queries.GetFreeRoomsForSlot(ctx, model_gen.GetFreeRoomsForSlotParams{
		ReservationDate: reservationDate,
		TimeSlotID:      slotUUID,
	})
	if err != nil {
		return nil, err
	}

	result := make([]repository.FreeRoomResult, len(rows))
	for i, row := range rows {
		result[i] = repository.FreeRoomResult{
			RoomID:     row.RoomID.String(),
			RoomNumber: row.RoomNumber,
			Capacity:   int(row.Capacity),
			HourlyRate: int(row.HourlyRate),
		}
	}
	return result, nil
}

func (r *reservationRepository) CreateReservation(ctx context.Context, res *entity.Reservation) (*entity.Reservation, error) {
	if r.queries == nil {
		return nil, errs.ErrDatabaseUnavailable
	}

	custUUID, err := uuid.Parse(res.CustomerID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid customer_id", errs.ErrInvalidInput)
	}
	roomUUID, err := uuid.Parse(res.RoomID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid room_id", errs.ErrInvalidInput)
	}
	slotUUID, err := uuid.Parse(res.TimeSlotID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid time_slot_id", errs.ErrInvalidInput)
	}

	var staffUUID uuid.NullUUID
	if res.StaffID != nil && *res.StaffID != "" {
		if u, err := uuid.Parse(*res.StaffID); err == nil {
			staffUUID = uuid.NullUUID{UUID: u, Valid: true}
		}
	}

	var origResUUID uuid.NullUUID
	if res.OriginalReservationID != nil && *res.OriginalReservationID != "" {
		if u, err := uuid.Parse(*res.OriginalReservationID); err == nil {
			origResUUID = uuid.NullUUID{UUID: u, Valid: true}
		}
	}

	statusStr := string(res.Status)
	if statusStr == "" {
		statusStr = string(entity.StatusConfirmed)
	}

	var delAfter sql.NullTime
	if !res.DeleteAfter.IsZero() {
		delAfter = sql.NullTime{Time: res.DeleteAfter, Valid: true}
	}

	row, err := r.queries.CreateReservation(ctx, model_gen.CreateReservationParams{
		CustomerID:            custUUID,
		StaffID:               staffUUID,
		RoomID:                roomUUID,
		TimeSlotID:            slotUUID,
		ReservationDate:       res.ReservationDate,
		Status:                sql.NullString{String: statusStr, Valid: true},
		TotalPrice:            int32(res.TotalPrice),
		OriginalReservationID: origResUUID,
		DeleteAfter:           delAfter,
	})
	if err != nil {
		return nil, err
	}

	res.ID = row.ID.String()
	res.DeleteAfter = row.DeleteAfter
	return res, nil
}

func (r *reservationRepository) GetReservationByID(ctx context.Context, id string) (*entity.Reservation, error) {
	if r.queries == nil {
		return nil, errs.ErrDatabaseUnavailable
	}

	u, err := uuid.Parse(id)
	if err != nil {
		return nil, errs.ErrNotFound
	}

	row, err := r.queries.GetReservationByID(ctx, u)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errs.ErrNotFound
		}
		return nil, err
	}

	return toEntityReservation(row), nil
}

func (r *reservationRepository) ListReservations(ctx context.Context) ([]entity.Reservation, error) {
	if r.queries == nil {
		return nil, errs.ErrDatabaseUnavailable
	}

	rows, err := r.queries.ListReservations(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]entity.Reservation, len(rows))
	for i, row := range rows {
		result[i] = *toEntityReservation(row)
	}
	return result, nil
}

func (r *reservationRepository) ListReservationsByDate(ctx context.Context, reservationDate time.Time) ([]entity.Reservation, error) {
	if r.queries == nil {
		return nil, errs.ErrDatabaseUnavailable
	}

	rows, err := r.queries.ListReservationsByDate(ctx, reservationDate)
	if err != nil {
		return nil, err
	}

	result := make([]entity.Reservation, len(rows))
	for i, row := range rows {
		result[i] = *toEntityReservation(row)
	}
	return result, nil
}

func (r *reservationRepository) UpdateStatus(ctx context.Context, id string, status entity.ReservationStatus) (*entity.Reservation, error) {
	if r.queries == nil {
		return nil, errs.ErrDatabaseUnavailable
	}

	u, err := uuid.Parse(id)
	if err != nil {
		return nil, errs.ErrNotFound
	}

	row, err := r.queries.UpdateReservationStatus(ctx, model_gen.UpdateReservationStatusParams{
		ID:     u,
		Status: sql.NullString{String: string(status), Valid: true},
	})
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errs.ErrNotFound
		}
		return nil, err
	}

	return toEntityReservation(row), nil
}

func (r *reservationRepository) CancelAndRebook(ctx context.Context, originalReservationID string, newRes *entity.Reservation) (*entity.Reservation, error) {
	if r.db == nil || r.queries == nil {
		return nil, errs.ErrDatabaseUnavailable
	}

	origUUID, err := uuid.Parse(originalReservationID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid original_reservation_id", errs.ErrInvalidInput)
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	q := r.queries.WithTx(tx)

	// Step 1: Cancel the original reservation
	if _, err := q.CancelReservation(ctx, origUUID); err != nil {
		return nil, err
	}

	// Step 2: Create the new reservation with reference to the cancelled one
	custUUID, err := uuid.Parse(newRes.CustomerID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid customer_id", errs.ErrInvalidInput)
	}
	roomUUID, err := uuid.Parse(newRes.RoomID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid room_id", errs.ErrInvalidInput)
	}
	slotUUID, err := uuid.Parse(newRes.TimeSlotID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid time_slot_id", errs.ErrInvalidInput)
	}

	var staffUUID uuid.NullUUID
	if newRes.StaffID != nil && *newRes.StaffID != "" {
		if u, err := uuid.Parse(*newRes.StaffID); err == nil {
			staffUUID = uuid.NullUUID{UUID: u, Valid: true}
		}
	}

	statusStr := string(newRes.Status)
	if statusStr == "" {
		statusStr = string(entity.StatusConfirmed)
	}

	var delAfter sql.NullTime
	if !newRes.DeleteAfter.IsZero() {
		delAfter = sql.NullTime{Time: newRes.DeleteAfter, Valid: true}
	}

	row, err := q.CreateReservation(ctx, model_gen.CreateReservationParams{
		CustomerID:            custUUID,
		StaffID:               staffUUID,
		RoomID:                roomUUID,
		TimeSlotID:            slotUUID,
		ReservationDate:       newRes.ReservationDate,
		Status:                sql.NullString{String: statusStr, Valid: true},
		TotalPrice:            int32(newRes.TotalPrice),
		OriginalReservationID: uuid.NullUUID{UUID: origUUID, Valid: true},
		DeleteAfter:           delAfter,
	})
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	newRes.ID = row.ID.String()
	newRes.DeleteAfter = row.DeleteAfter
	newRes.OriginalReservationID = &originalReservationID
	return newRes, nil
}

func toEntityReservation(row model_gen.Reservation) *entity.Reservation {
	var staffID *string
	if row.StaffID.Valid {
		s := row.StaffID.UUID.String()
		staffID = &s
	}

	var origResID *string
	if row.OriginalReservationID.Valid {
		s := row.OriginalReservationID.UUID.String()
		origResID = &s
	}

	status := entity.StatusConfirmed
	if row.Status.Valid {
		status = entity.ReservationStatus(row.Status.String)
	}

	return &entity.Reservation{
		ID:                    row.ID.String(),
		CustomerID:            row.CustomerID.String(),
		StaffID:               staffID,
		RoomID:                row.RoomID.String(),
		TimeSlotID:            row.TimeSlotID.String(),
		ReservationDate:       row.ReservationDate,
		Status:                status,
		TotalPrice:            int(row.TotalPrice),
		OriginalReservationID: origResID,
		DeleteAfter:           row.DeleteAfter,
	}
}
