package reservation

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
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

func (r *reservationRepository) AllocateRoom(ctx context.Context, roomTypeID string, startTime, endTime time.Time) (string, error) {
	if r.queries == nil {
		return "", errs.ErrDatabaseUnavailable
	}

	rtUUID, err := uuid.Parse(roomTypeID)
	if err != nil {
		return "", fmt.Errorf("%w: invalid room_type_id", errs.ErrInvalidInput)
	}

	roomUUID, err := r.queries.AllocateRoom(ctx, model_gen.AllocateRoomParams{
		RoomTypeID: rtUUID,
		StartTime:  startTime,
		EndTime:    endTime,
	})
	if err != nil {
		if strings.Contains(err.Error(), "no rows in result set") || strings.Contains(err.Error(), "23P01") {
			return "", errs.ErrSlotUnavailable
		}
		return "", err
	}
	return roomUUID.String(), nil
}

func (r *reservationRepository) CreateReservation(ctx context.Context, res *entity.Reservation) (*entity.Reservation, error) {
	if r.queries == nil {
		return nil, errs.ErrDatabaseUnavailable
	}

	shopUUID, err := uuid.Parse(res.ShopID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid shop_id", errs.ErrInvalidInput)
	}
	roomUUID, err := uuid.Parse(res.RoomID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid room_id", errs.ErrInvalidInput)
	}

	var custUUID uuid.NullUUID
	if res.CustomerID != nil && *res.CustomerID != "" {
		if u, err := uuid.Parse(*res.CustomerID); err == nil {
			custUUID = uuid.NullUUID{UUID: u, Valid: true}
		}
	}

	tsRange := fmt.Sprintf("[%s, %s)", res.BookedStartTime.Format(time.RFC3339), res.BookedEndTime.Format(time.RFC3339))

	row, err := r.queries.CreateReservation(ctx, model_gen.CreateReservationParams{
		ShopID:              shopUUID,
		RoomID:              roomUUID,
		CustomerID:          custUUID,
		Status:              string(res.Status),
		SlotRange:           tsRange,
		BookedStartTime:     res.BookedStartTime,
		BookedEndTime:       res.BookedEndTime,
		DepositAmountSatang: int32(res.DepositAmountSatang),
	})
	if err != nil {
		// PostgreSQL exclusion constraint 23P01 mapping per FR-28, FR-64
		if strings.Contains(err.Error(), "23P01") || strings.Contains(err.Error(), "no_overlapping_reservations") {
			return nil, errs.ErrSlotUnavailable
		}
		return nil, err
	}

	res.ID = row.ID.String()
	res.CreatedAt = row.CreatedAt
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

	var custID *string
	if row.CustomerID.Valid {
		s := row.CustomerID.UUID.String()
		custID = &s
	}

	return &entity.Reservation{
		ID:                  row.ID.String(),
		ShopID:              row.ShopID.String(),
		RoomID:              row.RoomID.String(),
		CustomerID:          custID,
		Status:              entity.ReservationStatus(row.Status),
		BookedStartTime:     row.BookedStartTime,
		BookedEndTime:       row.BookedEndTime,
		DepositAmountSatang: int(row.DepositAmountSatang),
		CreatedAt:           row.CreatedAt,
	}, nil
}

func (r *reservationRepository) ListReservations(ctx context.Context) ([]entity.Reservation, error) {
	if r.queries == nil {
		return nil, errs.ErrDatabaseUnavailable
	}

	rows, err := r.queries.ListReservationsByShop(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]entity.Reservation, len(rows))
	for i, row := range rows {
		var custID *string
		if row.CustomerID.Valid {
			s := row.CustomerID.UUID.String()
			custID = &s
		}
		result[i] = entity.Reservation{
			ID:                  row.ID.String(),
			ShopID:              row.ShopID.String(),
			RoomID:              row.RoomID.String(),
			CustomerID:          custID,
			Status:              entity.ReservationStatus(row.Status),
			BookedStartTime:     row.BookedStartTime,
			BookedEndTime:       row.BookedEndTime,
			DepositAmountSatang: int(row.DepositAmountSatang),
			CreatedAt:           row.CreatedAt,
		}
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
		Status: string(status),
	})
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errs.ErrNotFound
		}
		return nil, err
	}

	var custID *string
	if row.CustomerID.Valid {
		s := row.CustomerID.UUID.String()
		custID = &s
	}

	return &entity.Reservation{
		ID:                  row.ID.String(),
		ShopID:              row.ShopID.String(),
		RoomID:              row.RoomID.String(),
		CustomerID:          custID,
		Status:              entity.ReservationStatus(row.Status),
		BookedStartTime:     row.BookedStartTime,
		BookedEndTime:       row.BookedEndTime,
		DepositAmountSatang: int(row.DepositAmountSatang),
		CreatedAt:           row.CreatedAt,
	}, nil
}
