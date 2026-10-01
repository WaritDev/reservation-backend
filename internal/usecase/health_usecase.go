package usecase

import (
	"context"
	"fmt"
	"time"

	"reservation-backend/internal/config"
	"reservation-backend/internal/domain"
)

type healthUseCase struct {
	healthRepo domain.HealthRepository
	cfg        *config.Config
	startTime  time.Time
}

// NewHealthUseCase creates a new HealthUseCase
func NewHealthUseCase(repo domain.HealthRepository, cfg *config.Config, startTime time.Time) domain.HealthUseCase {
	return &healthUseCase{
		healthRepo: repo,
		cfg:        cfg,
		startTime:  startTime,
	}
}

// Check evaluates the health of the application and its dependencies
func (u *healthUseCase) Check(ctx context.Context) (*domain.HealthStatus, error) {
	dbStatus := domain.StatusUp
	dbMessage := "Database connection is operational"

	// Ping the database
	if err := u.healthRepo.Ping(ctx); err != nil {
		dbStatus = domain.StatusDown
		dbMessage = fmt.Sprintf("Database unreachable: %v", err)
	}

	overallStatus := "healthy"
	if dbStatus == domain.StatusDown {
		overallStatus = "degraded"
	}

	uptime := time.Since(u.startTime).Round(time.Second).String()

	return &domain.HealthStatus{
		Status:      overallStatus,
		Service:     u.cfg.App.Name,
		Version:     u.cfg.App.Version,
		Environment: u.cfg.App.Env,
		Uptime:      uptime,
		Timestamp:   time.Now().UTC(),
		Database: domain.DatabaseHealth{
			Status:  dbStatus,
			Driver:  u.cfg.Database.Driver,
			Message: dbMessage,
		},
	}, nil
}
