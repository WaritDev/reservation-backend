package repository

import (
	"context"
	"errors"

	"reservation-backend/internal/domain"

	"gorm.io/gorm"
)

type healthRepository struct {
	db *gorm.DB
}

// NewHealthRepository creates a new instance of HealthRepository
func NewHealthRepository(db *gorm.DB) domain.HealthRepository {
	return &healthRepository{db: db}
}

// Ping verifies database connectivity through GORM's underlying sql.DB
func (r *healthRepository) Ping(ctx context.Context) error {
	if r.db == nil {
		return errors.New("database connection is nil")
	}

	sqlDB, err := r.db.DB()
	if err != nil {
		return err
	}

	return sqlDB.PingContext(ctx)
}
