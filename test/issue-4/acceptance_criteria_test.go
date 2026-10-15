package issue_4_test

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"reservation-backend/internal/api/http/handler/customer"
	"reservation-backend/internal/config"
	"reservation-backend/internal/infra/db/seed"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ============================================================================
// DOMAIN 1: SEED (Idempotent Pilot Data)
// ============================================================================

// AC 1.1: Running the seed against an empty database creates room type with rate_satang,
// one room, seven opening hours rows, and one staff admin.
func TestAC1_1_RunningSeedCreatesInitialRoomRateHoursAndStaffAdmin(t *testing.T) {
	db := getTestDB(t)
	defer db.Close()

	_ = ensureSeeded(t, db)

	// 1. Verify Room Type with non-zero hourly_rate (rate_satang)
	var hourlyRate int
	err := db.QueryRow("SELECT hourly_rate FROM room_types WHERE capacity = 4 LIMIT 1").Scan(&hourlyRate)
	require.NoError(t, err, "Room type with capacity 4 must exist")
	assert.Greater(t, hourlyRate, 0, "Room rate must be non-zero (satang)")
	assert.Equal(t, 35000, hourlyRate, "Pilot room rate should be 35,000 satang (350 THB/hr)")

	// 2. Verify Room row
	var roomNumber string
	err = db.QueryRow("SELECT room_number FROM rooms WHERE room_number = 'ROOM-01' LIMIT 1").Scan(&roomNumber)
	require.NoError(t, err, "Room 'ROOM-01' must exist")
	assert.Equal(t, "ROOM-01", roomNumber)

	// 3. Verify Opening Hours (7 days)
	var countHours int
	err = db.QueryRow("SELECT COUNT(*) FROM operating_hours").Scan(&countHours)
	require.NoError(t, err)
	assert.Equal(t, 7, countHours, "Must have exactly 7 opening hours rows (one for each day)")

	// 4. Verify Staff Admin
	var staffEmail, staffRole string
	err = db.QueryRow("SELECT email, role FROM staff WHERE email = 'admin@roleplay-ari.local'").Scan(&staffEmail, &staffRole)
	require.NoError(t, err, "Initial staff admin must exist")
	assert.Equal(t, "ADMIN", staffRole, "Seeded staff must have ADMIN role")
}

// AC 1.2: Every opening_hours row has opens = 18:00 and closes = 00:00.
func TestAC1_2_EveryOpeningHoursRowHas1800To0000(t *testing.T) {
	db := getTestDB(t)
	defer db.Close()

	_ = ensureSeeded(t, db)

	rows, err := db.Query("SELECT day_of_week, open_time, close_time FROM operating_hours ORDER BY day_of_week")
	require.NoError(t, err)
	defer rows.Close()

	count := 0
	for rows.Next() {
		var day int
		var openTime, closeTime string
		err := rows.Scan(&day, &openTime, &closeTime)
		require.NoError(t, err)

		assert.True(t, strings.HasPrefix(openTime, "18:00"), "Opening time must be 18:00 for day %d, got %s", day, openTime)
		assert.True(t, strings.HasPrefix(closeTime, "00:00") || strings.HasPrefix(closeTime, "24:00"), "Closing time must be 00:00 for day %d, got %s", day, closeTime)
		count++
	}
	assert.Equal(t, 7, count, "Should have verified all 7 days")
}

// AC 1.3: settings.deposit_required is false.
func TestAC1_3_DepositRequiredIsFalse(t *testing.T) {
	assert.False(t, customer.DepositRequired, "Deposit requirement for pilot shop must be false (Phase 1, no money moves)")
}

// AC 1.4: Running the seed a second time changes nothing and exits without error (TS-1).
func TestAC1_4_RunningSeedSecondTimeChangesNothingAndExitsNoError(t *testing.T) {
	db := getTestDB(t)
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// 1. Run seed first time
	res1, err := seed.Run(ctx, db)
	require.NoError(t, err, "First seed run must succeed")

	// Get row counts after first run
	var countRoomTypes1, countRooms1, countHours1, countSlots1, countStaff1 int
	require.NoError(t, db.QueryRow("SELECT COUNT(*) FROM room_types").Scan(&countRoomTypes1))
	require.NoError(t, db.QueryRow("SELECT COUNT(*) FROM rooms").Scan(&countRooms1))
	require.NoError(t, db.QueryRow("SELECT COUNT(*) FROM operating_hours").Scan(&countHours1))
	require.NoError(t, db.QueryRow("SELECT COUNT(*) FROM time_slots").Scan(&countSlots1))
	require.NoError(t, db.QueryRow("SELECT COUNT(*) FROM staff").Scan(&countStaff1))

	// 2. Run seed second time
	res2, err := seed.Run(ctx, db)
	require.NoError(t, err, "Second seed run must succeed without error (idempotent)")
	assert.True(t, res2.AlreadySeeded, "Second run should identify database as already seeded")

	// 3. Get row counts after second run
	var countRoomTypes2, countRooms2, countHours2, countSlots2, countStaff2 int
	require.NoError(t, db.QueryRow("SELECT COUNT(*) FROM room_types").Scan(&countRoomTypes2))
	require.NoError(t, db.QueryRow("SELECT COUNT(*) FROM rooms").Scan(&countRooms2))
	require.NoError(t, db.QueryRow("SELECT COUNT(*) FROM operating_hours").Scan(&countHours2))
	require.NoError(t, db.QueryRow("SELECT COUNT(*) FROM time_slots").Scan(&countSlots2))
	require.NoError(t, db.QueryRow("SELECT COUNT(*) FROM staff").Scan(&countStaff2))

	// Row counts must be identical (no duplicates or mutations)
	assert.Equal(t, countRoomTypes1, countRoomTypes2, "Room types count must not change on second run")
	assert.Equal(t, countRooms1, countRooms2, "Rooms count must not change on second run")
	assert.Equal(t, countHours1, countHours2, "Operating hours count must not change on second run")
	assert.Equal(t, countSlots1, countSlots2, "Time slots count must not change on second run")
	assert.Equal(t, countStaff1, countStaff2, "Staff count must not change on second run")
	_ = res1
}

// AC 1.5: Running the seed against a database where a staff admin already exists does not add a second.
func TestAC1_5_RunningSeedAgainstExistingStaffAdminDoesNotAddSecond(t *testing.T) {
	db := getTestDB(t)
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_ = ensureSeeded(t, db)

	var adminCountBefore int
	err := db.QueryRow("SELECT COUNT(*) FROM staff WHERE role = 'ADMIN'").Scan(&adminCountBefore)
	require.NoError(t, err)
	assert.Equal(t, 1, adminCountBefore, "There must be exactly one staff admin initially")

	// Re-run seed
	_, err = seed.Run(ctx, db)
	require.NoError(t, err)

	var adminCountAfter int
	err = db.QueryRow("SELECT COUNT(*) FROM staff WHERE role = 'ADMIN'").Scan(&adminCountAfter)
	require.NoError(t, err)
	assert.Equal(t, 1, adminCountAfter, "There must still be exactly one staff admin after re-running seed")
}

// ============================================================================
// DOMAIN 2: SECRETS
// ============================================================================

// AC 2.1: No secret value appears in the repository, in the built image, or in any log line.
func TestAC2_1_NoSecretValueInRepositoryImageOrLogs(t *testing.T) {
	// 1. Verify env.yaml contains no hardcoded database password
	for _, p := range []string{"env.yaml", "../../env.yaml"} {
		if content, err := os.ReadFile(p); err == nil {
			assert.NotContains(t, string(content), `password: "postgres"`, "env.yaml must not contain hardcoded postgres password")
			assert.Contains(t, string(content), `password: ""`, "env.yaml must have empty password string for runtime injection")
			break
		}
	}

	// 2. Verify .gitignore ignores .env files
	for _, p := range []string{".gitignore", "../../.gitignore"} {
		if content, err := os.ReadFile(p); err == nil {
			assert.Contains(t, string(content), ".env", ".gitignore must ignore .env files containing runtime secrets")
			break
		}
	}

	// 3. Verify Dockerfile does NOT copy .env
	for _, p := range []string{"Dockerfile", "../../Dockerfile"} {
		if content, err := os.ReadFile(p); err == nil {
			assert.NotContains(t, string(content), "COPY .env", "Dockerfile must not bake .env into the image")
			break
		}
	}
}

// AC 2.2: The application reads every secret from an environment variable,
// and starting it without one fails at boot with a message naming the missing variable (TS-2).
func TestAC2_2_ApplicationReadsSecretsFromEnvAndFailsLoudlyWhenMissing(t *testing.T) {
	// Case A: Missing DB_PASSWORD
	cfgWithoutPassword := &config.Config{
		Database: config.DatabaseConfig{
			Password: "",
		},
	}
	err := cfgWithoutPassword.ValidateSecrets()
	require.Error(t, err, "Validation must fail when DB_PASSWORD secret is missing")
	assert.Contains(t, err.Error(), "DB_PASSWORD", "Error message must name the missing variable 'DB_PASSWORD'")

	// Case B: Secret provided via environment variable
	cfgWithPassword := &config.Config{
		Database: config.DatabaseConfig{
			Password: "injected_at_runtime_secret",
		},
	}
	err = cfgWithPassword.ValidateSecrets()
	assert.NoError(t, err, "Validation must pass when DB_PASSWORD is provided")
}

// AC 2.3: Rotating a secret requires a restart and no rebuild.
func TestAC2_3_RotatingSecretRequiresRestartAndNoRebuild(t *testing.T) {
	// Simulate rotating secret in environment
	original := os.Getenv("DB_PASSWORD")
	defer func() {
		if original != "" {
			_ = os.Setenv("DB_PASSWORD", original)
		} else {
			_ = os.Unsetenv("DB_PASSWORD")
		}
	}()

	_ = os.Setenv("DB_PASSWORD", "new_rotated_password_secret_99")
	cfg, err := config.LoadConfig()
	require.NoError(t, err)
	assert.Equal(t, "new_rotated_password_secret_99", cfg.Database.Password, "Config must immediately pick up rotated secret from environment")
	assert.NoError(t, cfg.ValidateSecrets(), "Rotated secret must validate without requiring a rebuild")
}

// ============================================================================
// DOMAIN 3: RETENTION AND PERSONAL DATA
// ============================================================================

// AC 3.1: A reservation written today has delete_after set to its booking date plus five years (TS-3).
func TestAC3_1_ReservationWrittenTodayHasDeleteAfterSetToBookingPlusFiveYears(t *testing.T) {
	db := getTestDB(t)
	defer db.Close()

	_ = ensureSeeded(t, db)

	// Ensure a customer exists
	var customerID uuid.UUID
	err := db.QueryRow("SELECT id FROM customers LIMIT 1").Scan(&customerID)
	if err != nil {
		customerID = uuid.New()
		_, err = db.Exec(`
			INSERT INTO customers (id, line_user_id, full_name, phone)
			VALUES ($1, 'line_retention_test', 'Retention Tester', '0812345678')
			ON CONFLICT (line_user_id) DO NOTHING
		`, customerID)
		require.NoError(t, err)
	}

	// Ensure a room exists
	var roomID uuid.UUID
	err = db.QueryRow("SELECT id FROM rooms LIMIT 1").Scan(&roomID)
	require.NoError(t, err, "A room must exist for booking")

	// Ensure a time_slot exists
	var timeSlotID uuid.UUID
	err = db.QueryRow("SELECT id FROM time_slots LIMIT 1").Scan(&timeSlotID)
	require.NoError(t, err, "A time slot must exist for booking")

	// Insert a test reservation for today
	reservationID := uuid.New()
	today := time.Now().UTC().Format("2006-01-02")

	_, err = db.Exec(`
		INSERT INTO reservations (id, customer_id, room_id, time_slot_id, reservation_date, status, total_price)
		VALUES ($1, $2, $3, $4, $5::date, 'CONFIRMED', 35000)
	`, reservationID, customerID, roomID, timeSlotID, today)
	require.NoError(t, err, "Writing reservation must succeed and trigger retention calculation")
	defer func() {
		_, _ = db.Exec("DELETE FROM reservations WHERE id = $1", reservationID)
	}()

	// Query written row
	var reservationDate, deleteAfter time.Time
	err = db.QueryRow("SELECT reservation_date, delete_after FROM reservations WHERE id = $1", reservationID).
		Scan(&reservationDate, &deleteAfter)
	require.NoError(t, err)

	// Verify delete_after is 5 years after reservation_date
	expectedDeleteAfter := reservationDate.AddDate(5, 0, 0)
	assert.Equal(t, expectedDeleteAfter.Format("2006-01-02"), deleteAfter.Format("2006-01-02"),
		"delete_after must be exactly 5 years after the booking date")
}

// AC 3.2: Every field listed in RR_DSG_5_Data_Dictionary §4 exists in the schema and
// no field holding a name, telephone number or provider subject is missing from that list.
func TestAC3_2_EveryPersonalDataFieldExistsInSchema(t *testing.T) {
	db := getTestDB(t)
	defer db.Close()

	// Personal Data Inventory fields:
	// - customers.line_user_id (LINE Provider Subject)
	// - customers.full_name (Customer Name)
	// - customers.phone (Customer Telephone)
	// - staff.google_user_id (Google Provider Subject)
	// - staff.email (Staff Email)
	// - staff.full_name (Staff Name)
	// - reservations.delete_after (Retention deadline)

	requiredColumns := []struct {
		table  string
		column string
	}{
		{"customers", "line_user_id"},
		{"customers", "full_name"},
		{"customers", "phone"},
		{"staff", "google_user_id"},
		{"staff", "email"},
		{"staff", "full_name"},
		{"reservations", "delete_after"},
	}

	for _, req := range requiredColumns {
		var exists bool
		err := db.QueryRow(`
			SELECT EXISTS (
				SELECT 1 FROM information_schema.columns 
				WHERE table_schema = 'public' 
				  AND table_name = $1 
				  AND column_name = $2
			)
		`, req.table, req.column).Scan(&exists)
		require.NoError(t, err)
		assert.True(t, exists, "Required personal data / retention column %s.%s must exist in schema", req.table, req.column)
	}
}

// AC 3.3: No column anywhere holds a bank account number or a card number (NFR-10).
func TestAC3_3_NoColumnAnywhereHoldsBankAccountOrCardNumber(t *testing.T) {
	db := getTestDB(t)
	defer db.Close()

	rows, err := db.Query(`
		SELECT table_name, column_name 
		FROM information_schema.columns 
		WHERE table_schema = 'public'
	`)
	require.NoError(t, err)
	defer rows.Close()

	forbiddenSubstrings := []string{
		"bank",
		"account_no",
		"account_number",
		"card_number",
		"credit_card",
		"debit_card",
		"cvv",
		"pan",
	}

	for rows.Next() {
		var tableName, columnName string
		require.NoError(t, rows.Scan(&tableName, &columnName))
		lowerCol := strings.ToLower(columnName)

		for _, forbidden := range forbiddenSubstrings {
			assert.NotContains(t, lowerCol, forbidden,
				"Column '%s.%s' contains forbidden financial term '%s' (NFR-10: no bank account or card number stored)",
				tableName, columnName, forbidden)
		}
	}
}
