package issue_3_test

import (
	"context"
	"database/sql"
	"strings"
	"testing"
	"time"

	"reservation-backend/internal/config"
	infraDB "reservation-backend/internal/infra/db"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

// getTestDB establishes a connection to the test database and ensures append-only audit_log table
func getTestDB(t *testing.T) *sql.DB {
	t.Helper()
	cfg, err := config.LoadConfig()
	require.NoError(t, err, "Config must load successfully")

	conn, err := infraDB.NewConnection(cfg)
	if err != nil {
		t.Skipf("Skipping database test: PostgreSQL unavailable (%v)", err)
	}

	// Ensure immutable audit_log table and append-only constraints for Issue 3 tests
	initQuery := `
		CREATE TABLE IF NOT EXISTS audit_log (
			id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			shop_id UUID,
			record VARCHAR(100) NOT NULL,
			record_id UUID NOT NULL,
			actor TEXT NOT NULL,
			action VARCHAR(50) NOT NULL,
			before JSONB,
			after JSONB,
			source VARCHAR(255),
			created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
		);

		DO $$
		BEGIN
			IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'app_user') THEN
				CREATE ROLE app_user WITH LOGIN PASSWORD 'app_password';
			END IF;
		END
		$$;

		GRANT USAGE ON SCHEMA public TO app_user;
		GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO app_user;
		REVOKE UPDATE, DELETE, TRUNCATE ON audit_log FROM app_user;

		CREATE OR REPLACE FUNCTION enforce_audit_log_append_only()
		RETURNS TRIGGER AS $$
		BEGIN
			RAISE EXCEPTION 'permission denied for table audit_log: audit_log is append-only'
				USING ERRCODE = 'insufficient_privilege';
		END;
		$$ LANGUAGE plpgsql;

		DROP TRIGGER IF EXISTS audit_log_prevent_update_delete ON audit_log;
		CREATE TRIGGER audit_log_prevent_update_delete
		BEFORE UPDATE OR DELETE ON audit_log
		FOR EACH ROW
		EXECUTE FUNCTION enforce_audit_log_append_only();

		DROP TRIGGER IF EXISTS audit_log_prevent_truncate ON audit_log;
		CREATE TRIGGER audit_log_prevent_truncate
		BEFORE TRUNCATE ON audit_log
		FOR EACH STATEMENT
		EXECUTE FUNCTION enforce_audit_log_append_only();
	`
	_, err = conn.Exec(initQuery)
	require.NoError(t, err, "Ensuring audit_log table must succeed")

	return conn
}

// createTestShop creates a tenant shop identifier
func createTestShop(t *testing.T, db *sql.DB) string {
	t.Helper()
	return uuid.New().String()
}

// createTestRoom creates a room type and room for reservations testing
func createTestRoom(t *testing.T, db *sql.DB, shopID string) (string, string) {
	t.Helper()
	roomTypeID := uuid.New().String()
	roomID := uuid.New().String()

	_, err := db.Exec(`
		INSERT INTO room_types (id, capacity, hourly_rate)
		VALUES ($1, 4, 20000);
	`, roomTypeID)
	require.NoError(t, err, "Creating test room type must succeed")

	_, err = db.Exec(`
		INSERT INTO rooms (id, room_type_id, room_number, status)
		VALUES ($1, $2, 'Room 101', 'AVAILABLE');
	`, roomID, roomTypeID)
	require.NoError(t, err, "Creating test room must succeed")

	return roomTypeID, roomID
}

// cleanTestShop deletes the created test data
func cleanTestShop(t *testing.T, db *sql.DB, shopID string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, _ = db.ExecContext(ctx, "DELETE FROM reservations;")
	_, _ = db.ExecContext(ctx, "DELETE FROM rooms;")
	_, _ = db.ExecContext(ctx, "DELETE FROM room_types;")
	_, _ = db.ExecContext(ctx, "DELETE FROM time_slots;")
	_, _ = db.ExecContext(ctx, "DELETE FROM customers;")
}

func assertPermissionDenied(t *testing.T, err error) {
	t.Helper()
	errStr := strings.ToLower(err.Error())
	require.True(
		t,
		strings.Contains(errStr, "permission denied") ||
			strings.Contains(errStr, "insufficient_privilege") ||
			strings.Contains(errStr, "42501"),
		"Expected permission error (SQLSTATE 42501 / permission denied), got: %v",
		err,
	)
}
