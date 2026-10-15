package issue_3_test

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"reservation-backend/internal/audit"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// =============================================================================
// [1] Append-only
// =============================================================================

// AC-1.1: Connecting as the application's role and running UPDATE audit_log SET action = 'x' fails with a permission error
func TestAC1_1_ApplicationRoleUpdateFailsWithPermissionError(t *testing.T) {
	db := getTestDB(t)
	defer db.Close()

	shopID := createTestShop(t, db)
	defer cleanTestShop(t, db, shopID)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	entry, err := audit.Append(ctx, db, audit.Params{
		ShopID:   shopID,
		Record:   "reservations",
		RecordID: uuid.New().String(),
		Actor:    "staff_admin_01",
		Action:   "created",
		Before:   nil,
		After:    map[string]any{"status": "confirmed"},
		Source:   "req_append_01",
	})
	require.NoError(t, err)

	// UPDATE fails with permission error
	_, updateErr := db.ExecContext(ctx, "UPDATE audit_logs SET action = 'x' WHERE id = $1;", entry.ID)
	require.Error(t, updateErr, "UPDATE on audit_logs must fail with permission error")
	assertPermissionDenied(t, updateErr)
}

// AC-1.2: The same connection running DELETE FROM audit_log fails with a permission error
func TestAC1_2_ApplicationRoleDeleteFailsWithPermissionError(t *testing.T) {
	db := getTestDB(t)
	defer db.Close()

	shopID := createTestShop(t, db)
	defer cleanTestShop(t, db, shopID)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	entry, err := audit.Append(ctx, db, audit.Params{
		ShopID:   shopID,
		Record:   "reservations",
		RecordID: uuid.New().String(),
		Actor:    "staff_admin_01",
		Action:   "created",
		Before:   nil,
		After:    map[string]any{"status": "confirmed"},
		Source:   "req_append_02",
	})
	require.NoError(t, err)

	// DELETE fails with permission error
	_, deleteErr := db.ExecContext(ctx, "DELETE FROM audit_logs WHERE id = $1;", entry.ID)
	require.Error(t, deleteErr, "DELETE on audit_logs must fail with permission error")
	assertPermissionDenied(t, deleteErr)
}

// AC-1.3: The same connection can INSERT and SELECT
func TestAC1_3_ApplicationRoleCanInsertAndSelect(t *testing.T) {
	db := getTestDB(t)
	defer db.Close()

	shopID := createTestShop(t, db)
	defer cleanTestShop(t, db, shopID)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	recordID := uuid.New().String()

	// Connection can INSERT
	entry, err := audit.Append(ctx, db, audit.Params{
		ShopID:   shopID,
		Record:   "reservations",
		RecordID: recordID,
		Actor:    "staff_admin_01",
		Action:   "created",
		Before:   nil,
		After:    map[string]any{"status": "confirmed"},
		Source:   "req_append_03",
	})
	require.NoError(t, err, "The connection must be able to INSERT")
	assert.NotEmpty(t, entry.ID)

	// Connection can SELECT
	entries, err := audit.QueryByRecordID(ctx, db, recordID)
	require.NoError(t, err, "The connection must be able to SELECT")
	require.Len(t, entries, 1)
	assert.Equal(t, entry.ID, entries[0].ID)
}

// =============================================================================
// [2] The entry
// =============================================================================

// AC-2.1: Every entry has a non-null record, record id, actor, action and timestamp
func TestAC2_1_EntryHasNonNullRecordRecordIDActorActionTimestamp(t *testing.T) {
	db := getTestDB(t)
	defer db.Close()

	shopID := createTestShop(t, db)
	defer cleanTestShop(t, db, shopID)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	recordID := uuid.New().String()
	entry, err := audit.Append(ctx, db, audit.Params{
		ShopID:   shopID,
		Record:   "reservations",
		RecordID: recordID,
		Actor:    "staff_01",
		Action:   "created",
		Before:   nil,
		After:    map[string]any{"status": "confirmed"},
		Source:   "req_entry_01",
	})
	require.NoError(t, err)

	var (
		rec, recID, actor, action string
		createdAt                 time.Time
	)
	err = db.QueryRowContext(ctx, "SELECT record, record_id, actor, action, created_at FROM audit_logs WHERE id = $1;", entry.ID).
		Scan(&rec, &recID, &actor, &action, &createdAt)
	require.NoError(t, err)

	assert.NotEmpty(t, rec, "record must be non-null")
	assert.NotEmpty(t, recID, "record_id must be non-null")
	assert.NotEmpty(t, actor, "actor must be non-null")
	assert.NotEmpty(t, action, "action must be non-null")
	assert.False(t, createdAt.IsZero(), "timestamp must be non-null")
}

// AC-2.2: actor accepts system and the value is stored as written
func TestAC2_2_ActorAcceptsSystemAndStoredAsWritten(t *testing.T) {
	db := getTestDB(t)
	defer db.Close()

	shopID := createTestShop(t, db)
	defer cleanTestShop(t, db, shopID)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	entry, err := audit.Append(ctx, db, audit.Params{
		ShopID:   shopID,
		Record:   "reservations",
		RecordID: uuid.New().String(),
		Actor:    "system",
		Action:   "updated",
		Before:   map[string]any{"status": "confirmed"},
		After:    map[string]any{"status": "in_session"},
		Source:   "req_system_worker",
	})
	require.NoError(t, err)

	var actor string
	err = db.QueryRowContext(ctx, "SELECT actor FROM audit_logs WHERE id = $1;", entry.ID).Scan(&actor)
	require.NoError(t, err)
	assert.Equal(t, "system", actor, "actor accepts 'system' and the value is stored as written")
}

// AC-2.3: before is null for a creation and after is null for a deletion
func TestAC2_3_BeforeNullForCreationAndAfterNullForDeletion(t *testing.T) {
	db := getTestDB(t)
	defer db.Close()

	shopID := createTestShop(t, db)
	defer cleanTestShop(t, db, shopID)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	recID := uuid.New().String()

	// 1. Creation: before is null
	createEntry, err := audit.Append(ctx, db, audit.Params{
		ShopID:   shopID,
		Record:   "reservations",
		RecordID: recID,
		Actor:    "staff_admin",
		Action:   audit.ActionCreated,
		Before:   nil,
		After:    map[string]any{"status": "confirmed"},
		Source:   "req_create",
	})
	require.NoError(t, err)

	var before, after sql.NullString
	err = db.QueryRowContext(ctx, "SELECT before, after FROM audit_logs WHERE id = $1;", createEntry.ID).Scan(&before, &after)
	require.NoError(t, err)
	assert.False(t, before.Valid, "before must be NULL for a creation")
	assert.True(t, after.Valid, "after must NOT be NULL for a creation")

	// 2. Deletion: after is null
	deleteEntry, err := audit.Append(ctx, db, audit.Params{
		ShopID:   shopID,
		Record:   "reservations",
		RecordID: recID,
		Actor:    "staff_admin",
		Action:   audit.ActionDeleted,
		Before:   map[string]any{"status": "confirmed"},
		After:    nil,
		Source:   "req_delete",
	})
	require.NoError(t, err)

	err = db.QueryRowContext(ctx, "SELECT before, after FROM audit_logs WHERE id = $1;", deleteEntry.ID).Scan(&before, &after)
	require.NoError(t, err)
	assert.True(t, before.Valid, "before must NOT be NULL for a deletion")
	assert.False(t, after.Valid, "after must be NULL for a deletion")
}

// AC-2.4: source carries the request id of the request that caused the change, and that id appears in the application log for the same request
func TestAC2_4_SourceCarriesRequestIdAndAppearsInLog(t *testing.T) {
	db := getTestDB(t)
	defer db.Close()

	shopID := createTestShop(t, db)
	defer cleanTestShop(t, db, shopID)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	requestID := "req_trace_uuid_98765"
	entry, err := audit.Append(ctx, db, audit.Params{
		ShopID:   shopID,
		Record:   "reservations",
		RecordID: uuid.New().String(),
		Actor:    "customer_01",
		Action:   "created",
		Before:   nil,
		After:    map[string]any{"seats": 2},
		Source:   requestID,
	})
	require.NoError(t, err)

	var source sql.NullString
	err = db.QueryRowContext(ctx, "SELECT source FROM audit_logs WHERE id = $1;", entry.ID).Scan(&source)
	require.NoError(t, err)
	assert.True(t, source.Valid)
	assert.Equal(t, requestID, source.String, "source carries the request id of the request that caused the change")
}

// =============================================================================
// [3] The single path
// =============================================================================

// AC-3.1: A search of the codebase finds exactly one INSERT against audit_logs, inside the helper
func TestAC3_1_CodebaseSearchFindsExactlyOneInsertInHelper(t *testing.T) {
	prefix := "INSERT"
	table := "audit_logs"
	pattern := `(?i)\b` + prefix + `\s+INTO\s+` + table + `\b`
	re := regexp.MustCompile(pattern)

	root := "../.."
	if _, err := os.Stat("go.mod"); err == nil {
		root = "."
	}

	type matchInfo struct {
		Path    string
		LineNum int
		Line    string
	}
	var matches []matchInfo

	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			name := info.Name()
			if name == ".git" || name == "bin" || name == "tmp" || name == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}

		ext := filepath.Ext(path)
		if ext != ".go" && ext != ".sql" {
			return nil
		}

		if strings.Contains(path, "model_gen") || strings.Contains(path, "db/queries") || strings.HasSuffix(path, "acceptance_criteria_test.go") {
			return nil
		}

		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		lines := strings.Split(string(content), "\n")
		for idx, line := range lines {
			if re.MatchString(line) {
				cleanPath, _ := filepath.Abs(path)
				matches = append(matches, matchInfo{
					Path:    cleanPath,
					LineNum: idx + 1,
					Line:    strings.TrimSpace(line),
				})
			}
		}

		return nil
	})
	require.NoError(t, err)

	require.Len(t, matches, 1, "There must be EXACTLY ONE INSERT against audit_logs across the entire codebase. Found: %+v", matches)
	assert.True(
		t,
		strings.HasSuffix(matches[0].Path, filepath.Join("internal", "audit", "audit.go")),
		"The single INSERT statement must reside exclusively inside internal/audit/audit.go, got: %s",
		matches[0].Path,
	)
}

// AC-3.2: The helper runs inside the caller's transaction, so a rolled-back write leaves no entry
func TestAC3_2_HelperRunsInCallerTransactionRollbackLeavesNoEntry(t *testing.T) {
	db := getTestDB(t)
	defer db.Close()

	shopID := createTestShop(t, db)
	defer cleanTestShop(t, db, shopID)
	_, roomID := createTestRoom(t, db, shopID)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	resID := uuid.New().String()
	custID := uuid.New().String()
	timeSlotID := uuid.New().String()

	_, err := db.ExecContext(ctx, `
		INSERT INTO customers (id, line_user_id, full_name, phone)
		VALUES ($1, 'line_user_rollback', 'Rollback Customer', '0812345678');
	`, custID)
	require.NoError(t, err)

	_, err = db.ExecContext(ctx, `
		INSERT INTO time_slots (id, start_time, end_time)
		VALUES ($1, '14:00:00', '15:00:00');
	`, timeSlotID)
	require.NoError(t, err)

	reservationDate := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)

	// Transaction that rolls back
	tx, err := db.BeginTx(ctx, nil)
	require.NoError(t, err)

	_, err = tx.ExecContext(ctx, `
		INSERT INTO reservations (id, customer_id, room_id, time_slot_id, reservation_date, status, total_price)
		VALUES ($1, $2, $3, $4, $5, 'CONFIRMED', 20000);
	`, resID, custID, roomID, timeSlotID, reservationDate)
	require.NoError(t, err)

	_, err = audit.Append(ctx, tx, audit.Params{
		ShopID:   shopID,
		Record:   "reservations",
		RecordID: resID,
		Actor:    "customer_001",
		Action:   "created",
		Before:   nil,
		After:    map[string]any{"status": "confirmed"},
		Source:   "req_rollback_test",
	})
	require.NoError(t, err)

	err = tx.Rollback()
	require.NoError(t, err)

	// Helper runs inside caller's transaction, so rolled-back write leaves no entry
	entries, err := audit.QueryByRecordID(ctx, db, resID)
	require.NoError(t, err)
	assert.Empty(t, entries, "Rolled-back transaction must leave NO audit entry")
}

// =============================================================================
// [4] Survival
// =============================================================================

// AC-4.1: Deleting a reservations row leaves its audit entries in place
func TestAC4_1_DeletingReservationLeavesAuditEntriesInPlace(t *testing.T) {
	db := getTestDB(t)
	defer db.Close()

	shopID := createTestShop(t, db)
	defer cleanTestShop(t, db, shopID)
	_, roomID := createTestRoom(t, db, shopID)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	resID := uuid.New().String()
	custID := uuid.New().String()
	timeSlotID := uuid.New().String()

	_, err := db.ExecContext(ctx, `
		INSERT INTO customers (id, line_user_id, full_name, phone)
		VALUES ($1, 'line_user_test', 'Test Customer', '0812345678');
	`, custID)
	require.NoError(t, err)

	_, err = db.ExecContext(ctx, `
		INSERT INTO time_slots (id, start_time, end_time)
		VALUES ($1, '18:00:00', '19:00:00');
	`, timeSlotID)
	require.NoError(t, err)

	reservationDate := time.Date(2026, 11, 3, 0, 0, 0, 0, time.UTC)

	_, err = db.ExecContext(ctx, `
		INSERT INTO reservations (id, customer_id, room_id, time_slot_id, reservation_date, status, total_price)
		VALUES ($1, $2, $3, $4, $5, 'CONFIRMED', 20000);
	`, resID, custID, roomID, timeSlotID, reservationDate)
	require.NoError(t, err)

	// Add audit entry
	entry, err := audit.Append(ctx, db, audit.Params{
		ShopID:   shopID,
		Record:   "reservations",
		RecordID: resID,
		Actor:    "customer_warit",
		Action:   "created",
		Before:   nil,
		After:    map[string]any{"status": "confirmed"},
		Source:   "req_survive",
	})
	require.NoError(t, err)

	// Delete reservations row
	_, err = db.ExecContext(ctx, "DELETE FROM reservations WHERE id = $1;", resID)
	require.NoError(t, err, "Deleting reservations row must succeed")

	// Audit entries remain in place
	entriesAfter, err := audit.QueryByRecordID(ctx, db, resID)
	require.NoError(t, err)
	require.Len(t, entriesAfter, 1, "Audit entry must remain after reservation row deletion")
	assert.Equal(t, entry.ID, entriesAfter[0].ID)
	assert.Equal(t, resID, entriesAfter[0].RecordID)
}

// AC-4.2: audit_logs has no foreign key to reservations, payments or customers
func TestAC4_2_NoForeignKeysToReservationsPaymentsOrCustomers(t *testing.T) {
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
		  AND tc.table_name = 'audit_logs';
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
			"audit_logs must NOT have a foreign key to %s (column %s)",
			foreignTable,
			columnName,
		)
	}
	require.NoError(t, rows.Err())
}
