package test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"reservation-backend/internal/config"
	infraDB "reservation-backend/internal/infra/db"
	"reservation-backend/internal/infra/db/model_gen"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func getTestDatabase(t *testing.T) *sql.DB {
	t.Helper()
	cfg, err := config.LoadConfig()
	require.NoError(t, err)

	db, err := infraDB.NewConnection(cfg)
	if err != nil {
		t.Skipf("Skipping test: PostgreSQL unavailable (%v)", err)
	}
	return db
}

func TestKaraokeRoomFinalSchemaAndOperations(t *testing.T) {
	db := getTestDatabase(t)
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	q := model_gen.New(db)

	// Clean tables before test (audit_logs is append-only and preserved)
	_, err := db.ExecContext(ctx, `
		DELETE FROM reservations;
		DELETE FROM rooms;
		DELETE FROM room_types;
		DELETE FROM time_slots;
		DELETE FROM operating_hours;
		DELETE FROM staff;
		DELETE FROM customers;
	`)
	require.NoError(t, err)

	// -------------------------------------------------------------------------
	// 1. Operating Hours Queries
	// -------------------------------------------------------------------------
	t.Run("A. Operating Hours & Time Slots", func(t *testing.T) {
		// Seed operating hours
		// Monday (1) is closed; Sunday (0) & Tuesday (2) open 12:00-23:00
		_, err := q.InsertOperatingHour(ctx, model_gen.InsertOperatingHourParams{
			DayOfWeek: 0,
			OpenTime:  sql.NullString{String: "12:00:00", Valid: true},
			CloseTime: sql.NullString{String: "23:00:00", Valid: true},
			IsClosed:  false,
		})
		require.NoError(t, err)

		_, err = q.InsertOperatingHour(ctx, model_gen.InsertOperatingHourParams{
			DayOfWeek: 1, // Monday CLOSED
			OpenTime:  sql.NullString{Valid: false},
			CloseTime: sql.NullString{Valid: false},
			IsClosed:  true,
		})
		require.NoError(t, err)

		_, err = q.InsertOperatingHour(ctx, model_gen.InsertOperatingHourParams{
			DayOfWeek: 2, // Tuesday
			OpenTime:  sql.NullString{String: "12:00:00", Valid: true},
			CloseTime: sql.NullString{String: "23:00:00", Valid: true},
			IsClosed:  false,
		})
		require.NoError(t, err)

		// Check venue status for Monday: 2026-10-19
		mondayDate, _ := time.Parse("2006-01-02", "2026-10-19")
		monStatus, err := q.GetOperatingHoursByDate(ctx, mondayDate)
		require.NoError(t, err)
		assert.Equal(t, int32(1), monStatus.DayOfWeek)
		assert.True(t, monStatus.IsClosed, "Monday must be closed")

		// Check venue status for Tuesday: 2026-10-20
		tueDate, _ := time.Parse("2006-01-02", "2026-10-20")
		tueStatus, err := q.GetOperatingHoursByDate(ctx, tueDate)
		require.NoError(t, err)
		assert.Equal(t, int32(2), tueStatus.DayOfWeek)
		assert.False(t, tueStatus.IsClosed, "Tuesday must be open")
		assert.Equal(t, "12:00:00", tueStatus.OpenTime.String)
		assert.Equal(t, "23:00:00", tueStatus.CloseTime.String)

		// Seed Time Slots
		// Slot 1: 10:00 - 11:00 (outside operating hours)
		_, err = q.InsertTimeSlot(ctx, model_gen.InsertTimeSlotParams{
			StartTime: "10:00:00",
			EndTime:   "11:00:00",
		})
		require.NoError(t, err)

		// Slot 2: 13:00 - 14:00 (inside operating hours 12:00 - 23:00)
		slot2, err := q.InsertTimeSlot(ctx, model_gen.InsertTimeSlotParams{
			StartTime: "13:00:00",
			EndTime:   "14:00:00",
		})
		require.NoError(t, err)

		// Filter time slots for Tuesday 2026-10-20
		availableSlots, err := q.ListAvailableTimeSlotsByDate(ctx, tueDate)
		require.NoError(t, err)
		require.Len(t, availableSlots, 1, "Only slot inside operating hours should be returned")
		assert.Equal(t, slot2.ID, availableSlots[0].ID)
		assert.Equal(t, "13:00:00", availableSlots[0].StartTime)
		assert.Equal(t, "14:00:00", availableSlots[0].EndTime)
	})

	// -------------------------------------------------------------------------
	// 2. Room Booking & Free Room Query
	// -------------------------------------------------------------------------
	t.Run("B. Room Booking & Free Rooms Check", func(t *testing.T) {
		// Create Customer
		cust, err := q.CreateCustomer(ctx, model_gen.CreateCustomerParams{
			LineUserID: "U1234567890abcdef",
			FullName:   "Somchai Prasert",
			Phone:      sql.NullString{String: "0812345678", Valid: true},
		})
		require.NoError(t, err)

		// Create Staff
		staffMember, err := q.CreateStaff(ctx, model_gen.CreateStaffParams{
			GoogleUserID: "google_10987654321",
			Email:        "staff.somying@karaoke.local",
			FullName:     "Somying Jai-dee",
			Role:         "STAFF",
		})
		require.NoError(t, err)

		// Create Room Type
		roomType, err := q.CreateRoomType(ctx, model_gen.CreateRoomTypeParams{
			Capacity:   6,
			HourlyRate: 600,
		})
		require.NoError(t, err)

		// Create 2 Rooms of this type: Room 101, Room 102
		room101, err := q.CreateRoom(ctx, model_gen.CreateRoomParams{
			RoomTypeID: roomType.ID,
			RoomNumber: "KARA-101",
			Status:     sql.NullString{String: "AVAILABLE", Valid: true},
		})
		require.NoError(t, err)

		room102, err := q.CreateRoom(ctx, model_gen.CreateRoomParams{
			RoomTypeID: roomType.ID,
			RoomNumber: "KARA-102",
			Status:     sql.NullString{String: "AVAILABLE", Valid: true},
		})
		require.NoError(t, err)

		// Time slot for booking: 18:00 - 19:00
		slotEvening, err := q.InsertTimeSlot(ctx, model_gen.InsertTimeSlotParams{
			StartTime: "18:00:00",
			EndTime:   "19:00:00",
		})
		require.NoError(t, err)

		targetDate, _ := time.Parse("2006-01-02", "2026-10-20")

		// Prior to booking: both room 101 and 102 are free
		freeRoomsBefore, err := q.GetFreeRoomsForSlot(ctx, model_gen.GetFreeRoomsForSlotParams{
			ReservationDate: targetDate,
			TimeSlotID:      slotEvening.ID,
		})
		require.NoError(t, err)
		require.Len(t, freeRoomsBefore, 2, "Both rooms should be free initially")

		// Create booking for room 101
		res, err := q.CreateReservation(ctx, model_gen.CreateReservationParams{
			CustomerID:            cust.ID,
			StaffID:               uuid.NullUUID{UUID: staffMember.ID, Valid: true},
			RoomID:                room101.ID,
			TimeSlotID:            slotEvening.ID,
			ReservationDate:       targetDate,
			Status:                sql.NullString{String: "CONFIRMED", Valid: true},
			TotalPrice:            600,
			OriginalReservationID: uuid.NullUUID{Valid: false},
		})
		require.NoError(t, err)
		assert.Equal(t, room101.ID, res.RoomID)
		assert.Equal(t, int32(600), res.TotalPrice)

		// After booking room 101: only room 102 should be free
		freeRoomsAfter, err := q.GetFreeRoomsForSlot(ctx, model_gen.GetFreeRoomsForSlotParams{
			ReservationDate: targetDate,
			TimeSlotID:      slotEvening.ID,
		})
		require.NoError(t, err)
		require.Len(t, freeRoomsAfter, 1, "Only room 102 should remain free")
		assert.Equal(t, room102.ID, freeRoomsAfter[0].RoomID)
	})

	// -------------------------------------------------------------------------
	// 3. Cancellation & Re-booking Workflow
	// -------------------------------------------------------------------------
	t.Run("C. Cancellation and Re-booking Transaction", func(t *testing.T) {
		cust, err := q.CreateCustomer(ctx, model_gen.CreateCustomerParams{
			LineUserID: "U9999999999",
			FullName:   "Wichai S.",
			Phone:      sql.NullString{String: "0899999999", Valid: true},
		})
		require.NoError(t, err)

		rt, err := q.CreateRoomType(ctx, model_gen.CreateRoomTypeParams{
			Capacity:   4,
			HourlyRate: 500,
		})
		require.NoError(t, err)

		room, err := q.CreateRoom(ctx, model_gen.CreateRoomParams{
			RoomTypeID: rt.ID,
			RoomNumber: "KARA-201",
			Status:     sql.NullString{String: "AVAILABLE", Valid: true},
		})
		require.NoError(t, err)

		slot1, err := q.InsertTimeSlot(ctx, model_gen.InsertTimeSlotParams{
			StartTime: "14:00:00",
			EndTime:   "15:00:00",
		})
		require.NoError(t, err)

		slot2, err := q.InsertTimeSlot(ctx, model_gen.InsertTimeSlotParams{
			StartTime: "16:00:00",
			EndTime:   "17:00:00",
		})
		require.NoError(t, err)

		origDate, _ := time.Parse("2006-01-02", "2026-10-21")
		newDate, _ := time.Parse("2006-01-02", "2026-10-22")

		// Create original booking
		origRes, err := q.CreateReservation(ctx, model_gen.CreateReservationParams{
			CustomerID:            cust.ID,
			StaffID:               uuid.NullUUID{Valid: false},
			RoomID:                room.ID,
			TimeSlotID:            slot1.ID,
			ReservationDate:       origDate,
			Status:                sql.NullString{String: "CONFIRMED", Valid: true},
			TotalPrice:            500,
			OriginalReservationID: uuid.NullUUID{Valid: false},
		})
		require.NoError(t, err)

		// Execute Cancellation & Re-booking in a single transaction
		tx, err := db.BeginTx(ctx, nil)
		require.NoError(t, err)
		defer tx.Rollback()

		qTx := q.WithTx(tx)

		// Step 1: Cancel original
		cancelledRes, err := qTx.CancelReservation(ctx, origRes.ID)
		require.NoError(t, err)
		assert.Equal(t, "CANCELLED", cancelledRes.Status.String)

		// Step 2: Create new reservation referencing original
		newRes, err := qTx.CreateReservation(ctx, model_gen.CreateReservationParams{
			CustomerID:            cust.ID,
			StaffID:               uuid.NullUUID{Valid: false},
			RoomID:                room.ID,
			TimeSlotID:            slot2.ID,
			ReservationDate:       newDate,
			Status:                sql.NullString{String: "CONFIRMED", Valid: true},
			TotalPrice:            500,
			OriginalReservationID: uuid.NullUUID{UUID: origRes.ID, Valid: true},
		})
		require.NoError(t, err)
		assert.Equal(t, origRes.ID, newRes.OriginalReservationID.UUID)

		err = tx.Commit()
		require.NoError(t, err)

		// Confirm persisted states
		persistedOrig, err := q.GetReservationByID(ctx, origRes.ID)
		require.NoError(t, err)
		assert.Equal(t, "CANCELLED", persistedOrig.Status.String)

		persistedNew, err := q.GetReservationByID(ctx, newRes.ID)
		require.NoError(t, err)
		assert.Equal(t, "CONFIRMED", persistedNew.Status.String)
		assert.Equal(t, origRes.ID, persistedNew.OriginalReservationID.UUID)
	})

	// -------------------------------------------------------------------------
	// 4. Audit Logs Table
	// -------------------------------------------------------------------------
	t.Run("D. Audit Logs Record Creation", func(t *testing.T) {
		custID := uuid.New()
		targetResID := uuid.New()

		auditLog, err := q.CreateAuditLog(ctx, model_gen.CreateAuditLogParams{
			UserID:       uuid.NullUUID{UUID: custID, Valid: true},
			UserType:     sql.NullString{String: "CUSTOMER", Valid: true},
			Action:       "CREATE_RESERVATION",
			TargetEntity: "reservations",
			TargetID:     targetResID,
		})
		require.NoError(t, err)
		assert.Equal(t, "CREATE_RESERVATION", auditLog.Action)
		assert.Equal(t, "reservations", auditLog.TargetEntity)
		assert.Equal(t, targetResID, auditLog.TargetID)

		logs, err := q.ListAuditLogsByTarget(ctx, model_gen.ListAuditLogsByTargetParams{
			TargetEntity: "reservations",
			TargetID:     targetResID,
		})
		require.NoError(t, err)
		require.Len(t, logs, 1)
		assert.Equal(t, auditLog.ID, logs[0].ID)
	})
}
