package issue_3_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"reservation-backend/internal/audit"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TS-3 — the log outlives the record
// Given a reservation with three audit entries
// When the reservation row is deleted
// Then the three entries remain and still name the record id
func TestTS3_TheLogOutlivesTheRecord(t *testing.T) {
	db := getTestDB(t)
	defer db.Close()

	shopID := createTestShop(t, db)
	defer cleanTestShop(t, db, shopID)

	_, roomID := createTestRoom(t, db, shopID)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	reservationID := uuid.New().String()
	startTime := time.Date(2026, 11, 3, 18, 0, 0, 0, time.FixedZone("ICT", 7*3600))
	endTime := startTime.Add(1 * time.Hour)

	// Set tenant context for initial setup
	_, err := db.ExecContext(ctx, fmt.Sprintf("SET LOCAL app.current_shop_id = '%s';", shopID))
	require.NoError(t, err)

	slotRange := fmt.Sprintf("[%s, %s)", startTime.Format(time.RFC3339), endTime.Format(time.RFC3339))
	_, err = db.ExecContext(ctx, `
		INSERT INTO reservations (id, shop_id, room_id, status, slot_range, booked_start_time, booked_end_time, deposit_amount_satang)
		VALUES ($1, $2, $3, 'confirmed', $4::tsrange, $5, $6, 0);
	`, reservationID, shopID, roomID, slotRange, startTime, endTime)
	require.NoError(t, err, "Reservation creation must succeed")

	// 1. Given: A reservation with three audit entries
	// Entry 1: Creation by customer
	e1, err := audit.Append(ctx, db, audit.Params{
		ShopID:   shopID,
		Record:   "reservations",
		RecordID: reservationID,
		Actor:    "cust_warit_01",
		Action:   "created",
		Before:   nil,
		After: map[string]any{
			"status":     "confirmed",
			"room_id":    roomID,
			"start_time": startTime.Format(time.RFC3339),
			"end_time":   endTime.Format(time.RFC3339),
		},
		Source: "req_customer_book_01",
	})
	require.NoError(t, err)

	// Entry 2: Check-in by staff
	e2, err := audit.Append(ctx, db, audit.Params{
		ShopID:   shopID,
		Record:   "reservations",
		RecordID: reservationID,
		Actor:    "staff_somchai_02",
		Action:   "updated",
		Before:   map[string]any{"status": "confirmed"},
		After:    map[string]any{"status": "in_session"},
		Source:   "req_staff_checkin_02",
	})
	require.NoError(t, err)

	// Entry 3: Auto-completion by system background worker
	e3, err := audit.Append(ctx, db, audit.Params{
		ShopID:   shopID,
		Record:   "reservations",
		RecordID: reservationID,
		Actor:    "system",
		Action:   "updated",
		Before:   map[string]any{"status": "in_session"},
		After:    map[string]any{"status": "complete"},
		Source:   "worker_reaper_03",
	})
	require.NoError(t, err)

	// Verify 3 entries exist before delete
	entriesBefore, err := audit.QueryByRecordID(ctx, db, reservationID)
	require.NoError(t, err)
	require.Len(t, entriesBefore, 3)

	// 2. When: The reservation row is deleted
	deleteRes, err := db.ExecContext(ctx, "DELETE FROM reservations WHERE id = $1;", reservationID)
	require.NoError(t, err, "Deleting the reservation record must succeed")
	rowsAffected, _ := deleteRes.RowsAffected()
	assert.Equal(t, int64(1), rowsAffected, "Exactly 1 reservation row should be deleted")

	// Verify reservation record is truly deleted
	var remainingCount int
	err = db.QueryRowContext(ctx, "SELECT count(*) FROM reservations WHERE id = $1;", reservationID).Scan(&remainingCount)
	require.NoError(t, err)
	assert.Equal(t, 0, remainingCount, "Reservation row must no longer exist")

	// 3. Then: The three entries remain and still name the record id
	entriesAfter, err := audit.QueryByRecordID(ctx, db, reservationID)
	require.NoError(t, err)
	require.Len(t, entriesAfter, 3, "All 3 audit entries must survive the deletion of the reservation")

	// Verify entries details and integrity
	assert.Equal(t, e1.ID, entriesAfter[0].ID)
	assert.Equal(t, reservationID, entriesAfter[0].RecordID)
	assert.Equal(t, "cust_warit_01", entriesAfter[0].Actor)
	assert.Equal(t, "created", entriesAfter[0].Action)

	assert.Equal(t, e2.ID, entriesAfter[1].ID)
	assert.Equal(t, reservationID, entriesAfter[1].RecordID)
	assert.Equal(t, "staff_somchai_02", entriesAfter[1].Actor)
	assert.Equal(t, "updated", entriesAfter[1].Action)

	assert.Equal(t, e3.ID, entriesAfter[2].ID)
	assert.Equal(t, reservationID, entriesAfter[2].RecordID)
	assert.Equal(t, "system", entriesAfter[2].Actor, "Actor system is stored as written (FR-39)")
	assert.Equal(t, "updated", entriesAfter[2].Action)
}

// TestTS3_NoForeignKeysToEntities asserts that audit_log has no foreign key to reservations,
// payments, or customers, guaranteeing that cascade deletes or parent drops never reach audit_log
func TestTS3_NoForeignKeysToEntities(t *testing.T) {
	db := getTestDB(t)
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	query := `
		SELECT ccu.table_name AS foreign_table_name, kcu.column_name
		FROM information_schema.table_constraints AS tc
		JOIN information_schema.key_column_usage AS kcu
		  ON tc.constraint_name = kcu.constraint_name
		  AND tc.table_schema = kcu.table_schema
		JOIN information_schema.constraint_column_usage AS ccu
		  ON ccu.constraint_name = tc.constraint_name
		  AND ccu.table_schema = tc.table_schema
		WHERE tc.constraint_type = 'FOREIGN KEY'
		  AND tc.table_name = 'audit_log';
	`

	rows, err := db.QueryContext(ctx, query)
	require.NoError(t, err, "Querying foreign key constraints must succeed")
	defer rows.Close()

	forbiddenFKTargets := map[string]bool{
		"reservations": true,
		"payments":     true,
		"customers":    true,
	}

	for rows.Next() {
		var foreignTable, columnName string
		err := rows.Scan(&foreignTable, &columnName)
		require.NoError(t, err)

		assert.False(
			t,
			forbiddenFKTargets[foreignTable],
			"audit_log must NOT have a foreign key to %s (column %s)",
			foreignTable,
			columnName,
		)
	}
	require.NoError(t, rows.Err())
}
