package healthcheck

import (
	"context"
	"database/sql"
	"fmt"

	"reservation-backend/internal/domain/repository"
	"reservation-backend/internal/infra/db/model_gen"
)

type healthRepository struct {
	db      *sql.DB
	queries *model_gen.Queries
}

// NewHealthRepository creates a new HealthRepository using raw postgres and sqlc queries
func NewHealthRepository(db *sql.DB) repository.HealthRepository {
	var q *model_gen.Queries
	if db != nil {
		q = model_gen.New(db)
	}
	return &healthRepository{
		db:      db,
		queries: q,
	}
}

// Ping checks if the database is reachable
func (r *healthRepository) Ping(ctx context.Context) error {
	if r.db == nil {
		return fmt.Errorf("database connection is nil")
	}
	if r.queries != nil {
		_, err := r.queries.HealthCheck(ctx)
		return err
	}
	return r.db.PingContext(ctx)
}
