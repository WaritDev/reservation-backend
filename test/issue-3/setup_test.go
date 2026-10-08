package issue_3_test

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"testing"
	"time"

	"reservation-backend/internal/config"
	infraDB "reservation-backend/internal/infra/db"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

// getTestDB establishes a connection to the test database
func getTestDB(t *testing.T) *sql.DB {
	t.Helper()
	cfg, err := config.LoadConfig()
	require.NoError(t, err, "Config must load successfully")

	conn, err := infraDB.NewConnection(cfg)
	if err != nil {
		t.Skipf("Skipping database test: PostgreSQL unavailable (%v)", err)
	}

	return conn
}

// createTestShop creates a tenant shop and returns its UUID
func createTestShop(t *testing.T, db *sql.DB) string {
	t.Helper()
	shopID := uuid.New().String()
	slug := "test-shop-" + shopID[:8]
	name := "Test Shop " + shopID[:8]

	_, err := db.Exec("INSERT INTO shops (id, slug, name) VALUES ($1, $2, $3);", shopID, slug, name)
	require.NoError(t, err, "Creating test shop must succeed")

	return shopID
}

// createTestRoom creates a room type and room for reservations testing
func createTestRoom(t *testing.T, db *sql.DB, shopID string) (string, string) {
	t.Helper()
	roomTypeID := uuid.New().String()
	roomID := uuid.New().String()

	_, err := db.Exec(`
		INSERT INTO room_types (id, shop_id, name, capacity, turnaround_minutes, hourly_rate_satang)
		VALUES ($1, $2, 'Standard Room', 4, 15, 20000);
	`, roomTypeID, shopID)
	require.NoError(t, err, "Creating test room type must succeed")

	_, err = db.Exec(`
		INSERT INTO rooms (id, shop_id, room_type_id, name, sort_order, is_active)
		VALUES ($1, $2, $3, 'Room 101', 1, true);
	`, roomID, shopID, roomTypeID)
	require.NoError(t, err, "Creating test room must succeed")

	return roomTypeID, roomID
}

// cleanTestShop deletes the created test shop (and cascades to rooms/reservations)
func cleanTestShop(t *testing.T, db *sql.DB, shopID string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Set tenant context to satisfy RLS if applicable
	_, _ = db.ExecContext(ctx, fmt.Sprintf("SET LOCAL app.current_shop_id = '%s';", shopID))
	_, _ = db.ExecContext(ctx, "DELETE FROM reservations WHERE shop_id = $1;", shopID)
	_, _ = db.ExecContext(ctx, "DELETE FROM rooms WHERE shop_id = $1;", shopID)
	_, _ = db.ExecContext(ctx, "DELETE FROM room_types WHERE shop_id = $1;", shopID)
	_, _ = db.ExecContext(ctx, "DELETE FROM shops WHERE id = $1;", shopID)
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
