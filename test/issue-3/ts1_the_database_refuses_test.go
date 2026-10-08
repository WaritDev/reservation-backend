package issue_3_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"reservation-backend/internal/audit"
	"reservation-backend/internal/config"
	infraDB "reservation-backend/internal/infra/db"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TS-1 — the database refuses
// Given a connection as the application's own role and one entry in audit_log
// When an UPDATE and then a DELETE are attempted on it
// Then both fail with a permission error and the row is unchanged
func TestTS1_TheDatabaseRefuses(t *testing.T) {
	db := getTestDB(t)
	defer db.Close()

	shopID := createTestShop(t, db)
	defer cleanTestShop(t, db, shopID)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// 1. Given: An entry in audit_log created via the write helper
	recordID := uuid.New().String()
	entry, err := audit.Append(ctx, db, audit.Params{
		ShopID:   shopID,
		Record:   "reservations",
		RecordID: recordID,
		Actor:    "staff_admin_01",
		Action:   "created",
		Before:   nil,
		After:    map[string]any{"status": "confirmed", "deposit": 0},
		Source:   "req_initial_001",
	})
	require.NoError(t, err, "Helper Append must successfully insert audit log entry")
	require.NotEmpty(t, entry.ID, "Created entry must have a valid UUID")

	// 2. When: An UPDATE is attempted on it
	_, updateErr := db.ExecContext(ctx, "UPDATE audit_log SET action = 'malicious_update' WHERE id = $1;", entry.ID)

	// Then: UPDATE fails with a permission error
	require.Error(t, updateErr, "UPDATE on audit_log must be rejected by database")
	assertPermissionDenied(t, updateErr)

	// 3. When: A DELETE is attempted on it
	_, deleteErr := db.ExecContext(ctx, "DELETE FROM audit_log WHERE id = $1;", entry.ID)

	// Then: DELETE fails with a permission error
	require.Error(t, deleteErr, "DELETE on audit_log must be rejected by database")
	assertPermissionDenied(t, deleteErr)

	// 4. Then: The row remains completely unchanged
	entries, err := audit.QueryByRecordID(ctx, db, recordID)
	require.NoError(t, err, "Querying audit entries must succeed")
	require.Len(t, entries, 1, "Exactly one audit entry must remain")
	assert.Equal(t, entry.ID, entries[0].ID)
	assert.Equal(t, "created", entries[0].Action, "Action must remain unchanged")
	assert.Equal(t, "staff_admin_01", entries[0].Actor)
	assert.Equal(t, "reservations", entries[0].Record)
	assert.Equal(t, recordID, entries[0].RecordID)

	// 5. Verify the same connection can INSERT and SELECT
	secondEntry, err := audit.Append(ctx, db, audit.Params{
		ShopID:   shopID,
		Record:   "reservations",
		RecordID: recordID,
		Actor:    "system",
		Action:   "updated",
		Before:   map[string]any{"status": "confirmed"},
		After:    map[string]any{"status": "in_session"},
		Source:   "req_subsequent_002",
	})
	require.NoError(t, err, "The connection must be able to INSERT additional entries")
	assert.NotEmpty(t, secondEntry.ID)

	allEntries, err := audit.QueryByRecordID(ctx, db, recordID)
	require.NoError(t, err, "The connection must be able to SELECT entries")
	assert.Len(t, allEntries, 2, "Both entries must be retrieved")
}

// TestTS1_AppRoleRevoke verifies that connecting specifically as the dedicated app_user
// also receives permission denied on UPDATE and DELETE via PostgreSQL REVOKE
func TestTS1_AppRoleRevoke(t *testing.T) {
	cfg, err := config.LoadConfig()
	require.NoError(t, err)

	// Override user to app_user
	cfg.Database.User = "app_user"
	cfg.Database.Password = "app_password"

	appDB, err := infraDB.NewConnection(cfg)
	if err != nil {
		t.Skipf("Skipping app_user test: connection failed (%v)", err)
	}
	defer appDB.Close()

	// Use superuser connection to setup shop
	adminDB := getTestDB(t)
	defer adminDB.Close()

	shopID := createTestShop(t, adminDB)
	defer cleanTestShop(t, adminDB, shopID)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// 1. app_user can INSERT within tenant transaction
	recordID := uuid.New().String()
	var entryID string

	txInsert, err := appDB.BeginTx(ctx, nil)
	require.NoError(t, err)
	require.NoError(t, infraDB.SetTenantContext(ctx, txInsert, shopID))

	entry, err := audit.Append(ctx, txInsert, audit.Params{
		ShopID:   shopID,
		Record:   "reservations",
		RecordID: recordID,
		Actor:    "app_user",
		Action:   "created",
		Before:   nil,
		After:    map[string]string{"state": "test"},
		Source:   "req_app_001",
	})
	require.NoError(t, err, "app_user connection must be able to append to audit log")
	require.NoError(t, txInsert.Commit())
	entryID = entry.ID

	// 2. app_user cannot UPDATE
	txUpdate, err := appDB.BeginTx(ctx, nil)
	require.NoError(t, err)
	require.NoError(t, infraDB.SetTenantContext(ctx, txUpdate, shopID))
	_, updateErr := txUpdate.ExecContext(ctx, "UPDATE audit_log SET action = 'x' WHERE id = $1;", entryID)
	require.Error(t, updateErr, "app_user UPDATE must fail")
	assertPermissionDenied(t, updateErr)
	_ = txUpdate.Rollback()

	// 3. app_user cannot DELETE
	txDelete, err := appDB.BeginTx(ctx, nil)
	require.NoError(t, err)
	require.NoError(t, infraDB.SetTenantContext(ctx, txDelete, shopID))
	_, deleteErr := txDelete.ExecContext(ctx, "DELETE FROM audit_log WHERE id = $1;", entryID)
	require.Error(t, deleteErr, "app_user DELETE must fail")
	assertPermissionDenied(t, deleteErr)
	_ = txDelete.Rollback()

	// 4. app_user can SELECT
	txSelect, err := appDB.BeginTx(ctx, nil)
	require.NoError(t, err)
	require.NoError(t, infraDB.SetTenantContext(ctx, txSelect, shopID))
	entries, err := audit.QueryByRecordID(ctx, txSelect, recordID)
	require.NoError(t, err, "app_user must be able to SELECT from audit_log")
	require.Len(t, entries, 1)
	assert.Equal(t, "created", entries[0].Action)
	_ = txSelect.Commit()
}

func assertPermissionDenied(t *testing.T, err error) {
	t.Helper()
	errStr := strings.ToLower(err.Error())
	assert.True(
		t,
		strings.Contains(errStr, "permission denied") ||
			strings.Contains(errStr, "insufficient_privilege") ||
			strings.Contains(errStr, "42501"),
		"Expected permission error (SQLSTATE 42501 / permission denied), got: %v",
		err,
	)
}
