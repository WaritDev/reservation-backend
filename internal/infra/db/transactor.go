package db

import (
	"context"
	"database/sql"
	"fmt"
)

// Transactor defines transaction management with tenant isolation support
type Transactor interface {
	WithinTransaction(ctx context.Context, fn func(tx *sql.Tx) error) error
	WithinTenantTransaction(ctx context.Context, shopID string, fn func(tx *sql.Tx) error) error
}

// SQLTransactor implements Transactor using *sql.DB
type SQLTransactor struct {
	db *sql.DB
}

// NewTransactor returns a new SQLTransactor
func NewTransactor(db *sql.DB) *SQLTransactor {
	return &SQLTransactor{db: db}
}

// SetTenantContext sets app.current_shop_id in the current session/transaction
// Enforces PostgreSQL Row Level Security (RLS) tenant isolation per NFR-02, NFR-03
func SetTenantContext(ctx context.Context, tx *sql.Tx, shopID string) error {
	_, err := tx.ExecContext(ctx, "SELECT set_config('app.current_shop_id', $1, true);", shopID)
	if err != nil {
		return fmt.Errorf("failed to set tenant context: %w", err)
	}
	return nil
}

// WithinTransaction executes a callback within a database transaction
func (t *SQLTransactor) WithinTransaction(ctx context.Context, fn func(tx *sql.Tx) error) error {
	tx, err := t.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}

	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p)
		}
	}()

	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}

	return tx.Commit()
}

// WithinTenantTransaction executes a callback within a transaction initialized with tenant isolation
func (t *SQLTransactor) WithinTenantTransaction(ctx context.Context, shopID string, fn func(tx *sql.Tx) error) error {
	return t.WithinTransaction(ctx, func(tx *sql.Tx) error {
		if shopID != "" {
			if err := SetTenantContext(ctx, tx, shopID); err != nil {
				return err
			}
		}
		return fn(tx)
	})
}
