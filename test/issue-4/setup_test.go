package issue_4_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"reservation-backend/internal/config"
	infraDB "reservation-backend/internal/infra/db"
	"reservation-backend/internal/infra/db/migration"
	"reservation-backend/internal/infra/db/seed"

	"github.com/stretchr/testify/require"
)

// getTestDB connects to the PostgreSQL database for ISSUE-4 acceptance testing.
func getTestDB(t *testing.T) *sql.DB {
	t.Helper()
	cfg, err := config.LoadConfig()
	require.NoError(t, err, "Config must load successfully")

	conn, err := infraDB.NewConnection(cfg)
	if err != nil {
		t.Skipf("Skipping database test: PostgreSQL unavailable (%v)", err)
	}

	// Ensure migrations are up to date
	err = migration.Up(conn, "../../db/migrations")
	if err != nil {
		// Try relative to workspace root if running from root
		_ = migration.Up(conn, "db/migrations")
	}

	return conn
}

// ensureSeeded runs the seed command to guarantee pilot data is loaded
func ensureSeeded(t *testing.T, db *sql.DB) *seed.Result {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	res, err := seed.Run(ctx, db)
	require.NoError(t, err, "Seed must succeed without error")
	return res
}
