package audit

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// Well-known actors
const (
	ActorSystem = "system"
)

// Well-known actions
const (
	ActionCreated   = "created"
	ActionUpdated   = "updated"
	ActionCancelled = "cancelled"
	ActionDeleted   = "deleted"
)

type contextKey string

const (
	requestIDContextKey contextKey = "audit_request_id"
)

// WithRequestID returns a new context carrying the request ID
func WithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, requestIDContextKey, requestID)
}

// RequestIDFromContext retrieves the request ID from the context if available
func RequestIDFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if v, ok := ctx.Value(requestIDContextKey).(string); ok && v != "" {
		return v
	}
	if v, ok := ctx.Value("request_id").(string); ok && v != "" {
		return v
	}
	return ""
}

// SQLExecer abstracts database execution across *sql.Tx and *sql.DB
type SQLExecer interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

// Params defines the input for creating an audit log entry
type Params struct {
	ShopID   string
	Record   string
	RecordID string
	Actor    string
	Action   string
	Before   any
	After    any
	Source   string
}

// Entry represents a persisted audit log record
type Entry struct {
	ID        string    `json:"id"`
	ShopID    string    `json:"shop_id"`
	Record    string    `json:"record"`
	RecordID  string    `json:"record_id"`
	Actor     string    `json:"actor"`
	Action    string    `json:"action"`
	Before    []byte    `json:"before,omitempty"`
	After     []byte    `json:"after,omitempty"`
	Source    string    `json:"source,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// Exactly one INSERT statement against audit_logs across the entire codebase (FR-38, FR-39, ISSUE-3).
const insertAuditLogQuery = `INSERT INTO audit_logs (
    shop_id,
    record,
    record_id,
    actor,
    action,
    before,
    after,
    source,
    target_entity,
    target_id
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $2, $3::uuid)
RETURNING id, created_at;`

// Append is the single write helper through which every audit log entry is persisted.
// It executes inside the caller's transaction or connection.
func Append(ctx context.Context, execer SQLExecer, params Params) (*Entry, error) {
	if execer == nil {
		return nil, errors.New("audit: execer is required")
	}
	if params.ShopID == "" {
		return nil, errors.New("audit: shop_id is required")
	}
	if params.Record == "" {
		return nil, errors.New("audit: record is required")
	}
	if params.RecordID == "" {
		return nil, errors.New("audit: record_id is required")
	}
	if params.Actor == "" {
		return nil, errors.New("audit: actor is required")
	}
	if params.Action == "" {
		return nil, errors.New("audit: action is required")
	}

	beforeBytes, err := serializeJSON(params.Before)
	if err != nil {
		return nil, fmt.Errorf("audit: failed to serialize before state: %w", err)
	}

	afterBytes, err := serializeJSON(params.After)
	if err != nil {
		return nil, fmt.Errorf("audit: failed to serialize after state: %w", err)
	}

	source := params.Source
	if source == "" {
		source = RequestIDFromContext(ctx)
	}

	var beforeArg any
	if len(beforeBytes) > 0 {
		beforeArg = string(beforeBytes)
	}

	var afterArg any
	if len(afterBytes) > 0 {
		afterArg = string(afterBytes)
	}

	var varSource any
	if source != "" {
		varSource = source
	}

	entry := &Entry{
		ShopID:   params.ShopID,
		Record:   params.Record,
		RecordID: params.RecordID,
		Actor:    params.Actor,
		Action:   params.Action,
		Before:   beforeBytes,
		After:    afterBytes,
		Source:   source,
	}

	err = execer.QueryRowContext(
		ctx,
		insertAuditLogQuery,
		params.ShopID,
		params.Record,
		params.RecordID,
		params.Actor,
		params.Action,
		beforeArg,
		afterArg,
		varSource,
	).Scan(&entry.ID, &entry.CreatedAt)

	if err != nil {
		return nil, fmt.Errorf("audit: insert failed: %w", err)
	}

	return entry, nil
}

// Log is an alias to Append for callers who prefer the verb Log
func Log(ctx context.Context, execer SQLExecer, params Params) (*Entry, error) {
	return Append(ctx, execer, params)
}

// QueryByRecordID returns all audit log entries for a given record_id ordered by created_at ASC
func QueryByRecordID(ctx context.Context, execer SQLExecer, recordID string) ([]Entry, error) {
	query := `SELECT id, shop_id, record, record_id, actor, action, before, after, source, created_at
              FROM audit_logs
              WHERE record_id = $1
              ORDER BY created_at ASC;`

	rows, err := execer.QueryContext(ctx, query, recordID)
	if err != nil {
		return nil, fmt.Errorf("audit: query failed: %w", err)
	}
	defer rows.Close()

	var entries []Entry
	for rows.Next() {
		var e Entry
		var beforeRaw, afterRaw []byte
		var sourceNull sql.NullString

		if err := rows.Scan(
			&e.ID,
			&e.ShopID,
			&e.Record,
			&e.RecordID,
			&e.Actor,
			&e.Action,
			&beforeRaw,
			&afterRaw,
			&sourceNull,
			&e.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("audit: scan failed: %w", err)
		}

		e.Before = beforeRaw
		e.After = afterRaw
		if sourceNull.Valid {
			e.Source = sourceNull.String
		}

		entries = append(entries, e)
	}

	return entries, rows.Err()
}

func serializeJSON(v any) ([]byte, error) {
	if v == nil {
		return nil, nil
	}
	switch val := v.(type) {
	case []byte:
		if len(val) == 0 {
			return nil, nil
		}
		if !json.Valid(val) {
			return nil, fmt.Errorf("invalid json payload: %s", string(val))
		}
		return val, nil
	case string:
		if val == "" {
			return nil, nil
		}
		b := []byte(val)
		if !json.Valid(b) {
			return json.Marshal(val)
		}
		return b, nil
	default:
		return json.Marshal(v)
	}
}
