package issue_3_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"reservation-backend/internal/audit"
	infraDB "reservation-backend/internal/infra/db"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TS-2 — a rolled-back write logs nothing
// Given a transaction that writes a reservation, calls the helper, then rolls back
// When the transaction ends
// Then audit_log has no entry for it
func TestTS2_ARolledBackWriteLogsNothing(t *testing.T) {
	db := getTestDB(t)
	defer db.Close()

	shopID := createTestShop(t, db)
	defer cleanTestShop(t, db, shopID)

	_, roomID := createTestRoom(t, db, shopID)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	reservationID := uuid.New().String()
	startTime := time.Date(2026, 11, 1, 14, 0, 0, 0, time.FixedZone("ICT", 7*3600))
	endTime := startTime.Add(2 * time.Hour)

	// 1. Given: A transaction that writes a reservation, calls the helper, then rolls back
	tx, err := db.BeginTx(ctx, nil)
	require.NoError(t, err, "Must be able to start transaction")

	// Set tenant context for RLS
	err = infraDB.SetTenantContext(ctx, tx, shopID)
	require.NoError(t, err)

	// Insert reservation within transaction
	slotRange := fmt.Sprintf("[%s, %s)", startTime.Format(time.RFC3339), endTime.Format(time.RFC3339))
	_, err = tx.ExecContext(ctx, `
		INSERT INTO reservations (id, shop_id, room_id, status, slot_range, booked_start_time, booked_end_time, deposit_amount_satang)
		VALUES ($1, $2, $3, 'confirmed', $4::tsrange, $5, $6, 0);
	`, reservationID, shopID, roomID, slotRange, startTime, endTime)
	require.NoError(t, err, "Writing reservation within transaction must succeed")

	// Call the write helper within the SAME transaction
	entry, err := audit.Append(ctx, tx, audit.Params{
		ShopID:   shopID,
		Record:   "reservations",
		RecordID: reservationID,
		Actor:    "customer_001",
		Action:   "created",
		Before:   nil,
		After: map[string]any{
			"id":         reservationID,
			"room_id":    roomID,
			"status":     "confirmed",
			"start_time": startTime.Format(time.RFC3339),
			"end_time":   endTime.Format(time.RFC3339),
		},
		Source: "req_booking_aborted_01",
	})
	require.NoError(t, err, "Helper must succeed within active transaction")
	assert.NotEmpty(t, entry.ID)

	// Explicitly ROLL BACK the transaction
	err = tx.Rollback()
	require.NoError(t, err, "Rollback must succeed")

	// 2. When the transaction ends:
	// Then audit_log has no entry for it
	entries, err := audit.QueryByRecordID(ctx, db, reservationID)
	require.NoError(t, err)
	assert.Empty(t, entries, "Rolled-back transaction must leave no entries in audit_log")

	// Verify the reservation row is also gone
	var resCount int
	err = db.QueryRowContext(ctx, "SELECT count(*) FROM reservations WHERE id = $1;", reservationID).Scan(&resCount)
	require.NoError(t, err)
	assert.Equal(t, 0, resCount, "Rolled-back transaction must leave no reservation row")
}

// TestTS2_ACommittedWritePersists verifies the counterpart: when the transaction commits,
// the audit entry is durably persisted
func TestTS2_ACommittedWritePersists(t *testing.T) {
	db := getTestDB(t)
	defer db.Close()

	shopID := createTestShop(t, db)
	defer cleanTestShop(t, db, shopID)

	_, roomID := createTestRoom(t, db, shopID)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	reservationID := uuid.New().String()
	startTime := time.Date(2026, 11, 2, 10, 0, 0, 0, time.FixedZone("ICT", 7*3600))
	endTime := startTime.Add(1 * time.Hour)

	tx, err := db.BeginTx(ctx, nil)
	require.NoError(t, err)

	err = infraDB.SetTenantContext(ctx, tx, shopID)
	require.NoError(t, err)

	slotRange := fmt.Sprintf("[%s, %s)", startTime.Format(time.RFC3339), endTime.Format(time.RFC3339))
	_, err = tx.ExecContext(ctx, `
		INSERT INTO reservations (id, shop_id, room_id, status, slot_range, booked_start_time, booked_end_time, deposit_amount_satang)
		VALUES ($1, $2, $3, 'confirmed', $4::tsrange, $5, $6, 0);
	`, reservationID, shopID, roomID, slotRange, startTime, endTime)
	require.NoError(t, err)

	entry, err := audit.Append(ctx, tx, audit.Params{
		ShopID:   shopID,
		Record:   "reservations",
		RecordID: reservationID,
		Actor:    "staff_007",
		Action:   "created",
		Before:   nil,
		After: map[string]any{
			"status": "confirmed",
		},
		Source: "req_booking_committed_02",
	})
	require.NoError(t, err)

	err = tx.Commit()
	require.NoError(t, err)

	// After commit, audit entry exists
	entries, err := audit.QueryByRecordID(ctx, db, reservationID)
	require.NoError(t, err)
	require.Len(t, entries, 1)
	assert.Equal(t, entry.ID, entries[0].ID)
	assert.Equal(t, "staff_007", entries[0].Actor)
	assert.Equal(t, "req_booking_committed_02", entries[0].Source)
}
