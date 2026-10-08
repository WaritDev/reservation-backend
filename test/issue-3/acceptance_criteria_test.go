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

// TestAC_TheSinglePathCodebaseSearch verifies:
// "A search of the codebase finds exactly one INSERT against audit_log, inside the helper"
func TestAC_TheSinglePathCodebaseSearch(t *testing.T) {
	// Construct regex dynamically without embedding raw query literal
	prefix := "INSERT"
	table := "audit_log"
	pattern := `(?i)\b` + prefix + `\s+INTO\s+` + table + `\b`
	re := regexp.MustCompile(pattern)

	// Root directory to search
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
		// Skip directories and version control / build artifacts
		if info.IsDir() {
			name := info.Name()
			if name == ".git" || name == "bin" || name == "tmp" || name == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}

		// Only check Go and SQL files
		ext := filepath.Ext(path)
		if ext != ".go" && ext != ".sql" {
			return nil
		}

		// Do not scan this test file itself
		if strings.HasSuffix(path, "acceptance_criteria_test.go") {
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

	require.Len(t, matches, 1, "There must be EXACTLY ONE INSERT against audit_log across the entire codebase. Found: %+v", matches)
	assert.True(
		t,
		strings.HasSuffix(matches[0].Path, filepath.Join("internal", "audit", "audit.go")),
		"The single INSERT statement must reside exclusively inside internal/audit/audit.go, got: %s",
		matches[0].Path,
	)
}

// TestAC_TheEntryProperties verifies:
// - Every entry has a non-null record, record id, actor, action and timestamp
// - actor accepts "system" and the value is stored as written
// - before is null for a creation and after is null for a deletion
// - source carries the request id of the request that caused the change
func TestAC_TheEntryProperties(t *testing.T) {
	db := getTestDB(t)
	defer db.Close()

	shopID := createTestShop(t, db)
	defer cleanTestShop(t, db, shopID)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	recordID := uuid.New().String()
	requestID := "req_test_trace_12345"

	// 1. Creation: before must be NULL, after must be present, actor can be "system"
	creationEntry, err := audit.Append(ctx, db, audit.Params{
		ShopID:   shopID,
		Record:   "reservations",
		RecordID: recordID,
		Actor:    audit.ActorSystem, // "system"
		Action:   audit.ActionCreated,
		Before:   nil, // creation
		After:    map[string]any{"status": "confirmed", "seats": 4},
		Source:   requestID,
	})
	require.NoError(t, err)
	assert.NotEmpty(t, creationEntry.ID)
	assert.False(t, creationEntry.CreatedAt.IsZero())

	// Inspect direct database values for non-null requirements and NULL JSONB
	var (
		dbRecord    string
		dbRecordID  string
		dbActor     string
		dbAction    string
		dbBefore    sql.NullString
		dbAfter     sql.NullString
		dbSource    sql.NullString
		dbCreatedAt time.Time
	)

	err = db.QueryRowContext(ctx, `
		SELECT record, record_id, actor, action, before, after, source, created_at
		FROM audit_log
		WHERE id = $1;
	`, creationEntry.ID).Scan(
		&dbRecord,
		&dbRecordID,
		&dbActor,
		&dbAction,
		&dbBefore,
		&dbAfter,
		&dbSource,
		&dbCreatedAt,
	)
	require.NoError(t, err)

	// Non-null invariants
	assert.Equal(t, "reservations", dbRecord)
	assert.Equal(t, recordID, dbRecordID)
	assert.Equal(t, "system", dbActor, "actor 'system' is accepted and stored as written")
	assert.Equal(t, "created", dbAction)
	assert.False(t, dbCreatedAt.IsZero(), "timestamp must be non-null")

	// Creation invariants: before IS NULL, after IS NOT NULL
	assert.False(t, dbBefore.Valid, "before must be SQL NULL for a creation")
	assert.True(t, dbAfter.Valid, "after must NOT be NULL for a creation")
	assert.Contains(t, dbAfter.String, "confirmed")

	// Source carries request ID
	assert.True(t, dbSource.Valid)
	assert.Equal(t, requestID, dbSource.String)

	// 2. Deletion: before must be present, after must be NULL
	deleteRequestID := "req_test_trace_67890"
	deletionEntry, err := audit.Append(ctx, db, audit.Params{
		ShopID:   shopID,
		Record:   "reservations",
		RecordID: recordID,
		Actor:    "staff_admin_09",
		Action:   audit.ActionDeleted,
		Before:   map[string]any{"status": "confirmed", "seats": 4},
		After:    nil, // deletion
		Source:   deleteRequestID,
	})
	require.NoError(t, err)

	err = db.QueryRowContext(ctx, `
		SELECT before, after, source
		FROM audit_log
		WHERE id = $1;
	`, deletionEntry.ID).Scan(&dbBefore, &dbAfter, &dbSource)
	require.NoError(t, err)

	// Deletion invariants: before IS NOT NULL, after IS NULL
	assert.True(t, dbBefore.Valid, "before must NOT be NULL for a deletion")
	assert.Contains(t, dbBefore.String, "confirmed")
	assert.False(t, dbAfter.Valid, "after must be SQL NULL for a deletion")
	assert.Equal(t, deleteRequestID, dbSource.String)
}

// TestAC_HelperRequiresMandatoryFields verifies that the write helper enforces non-null invariants
func TestAC_HelperRequiresMandatoryFields(t *testing.T) {
	db := getTestDB(t)
	defer db.Close()

	ctx := context.Background()

	// Missing shop_id
	_, err := audit.Append(ctx, db, audit.Params{
		Record:   "reservations",
		RecordID: uuid.New().String(),
		Actor:    "system",
		Action:   "created",
	})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "shop_id is required")

	// Missing record
	_, err = audit.Append(ctx, db, audit.Params{
		ShopID:   uuid.New().String(),
		RecordID: uuid.New().String(),
		Actor:    "system",
		Action:   "created",
	})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "record is required")

	// Missing record_id
	_, err = audit.Append(ctx, db, audit.Params{
		ShopID: uuid.New().String(),
		Record: "reservations",
		Actor:  "system",
		Action: "created",
	})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "record_id is required")

	// Missing actor
	_, err = audit.Append(ctx, db, audit.Params{
		ShopID:   uuid.New().String(),
		Record:   "reservations",
		RecordID: uuid.New().String(),
		Action:   "created",
	})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "actor is required")

	// Missing action
	_, err = audit.Append(ctx, db, audit.Params{
		ShopID:   uuid.New().String(),
		Record:   "reservations",
		RecordID: uuid.New().String(),
		Actor:    "system",
	})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "action is required")
}
