package healthcheck

import (
	"context"
	"fmt"
	"time"

	"reservation-backend/internal/config"
	"reservation-backend/internal/domain/repository"
)

type DatabaseHealth struct {
	Status  string `json:"status"`
	Driver  string `json:"driver"`
	Message string `json:"message"`
}

type HealthResponse struct {
	Status      string         `json:"status"`
	Service     string         `json:"service"`
	Version     string         `json:"version"`
	Environment string         `json:"environment"`
	Uptime      string         `json:"uptime"`
	Timestamp   time.Time      `json:"timestamp"`
	Database    DatabaseHealth `json:"database"`
}

type UseCase interface {
	Check(ctx context.Context) (*HealthResponse, error)
}

type healthUseCase struct {
	healthRepo repository.HealthRepository
	cfg        *config.Config
	startTime  time.Time
}

func New(repo repository.HealthRepository, cfg *config.Config, startTime time.Time) UseCase {
	return &healthUseCase{
		healthRepo: repo,
		cfg:        cfg,
		startTime:  startTime,
	}
}

func (u *healthUseCase) Check(ctx context.Context) (*HealthResponse, error) {
	dbStatus := "UP"
	dbMessage := "Database connection is operational"

	if u.healthRepo == nil {
		dbStatus = "DOWN"
		dbMessage = "Database offline (standalone Phase 1 shelf mode)"
	} else if err := u.healthRepo.Ping(ctx); err != nil {
		dbStatus = "DOWN"
		dbMessage = fmt.Sprintf("Database unreachable: %v", err)
	}

	overallStatus := "healthy"
	if dbStatus == "DOWN" {
		overallStatus = "degraded"
	}

	uptime := time.Since(u.startTime).Round(time.Second).String()

	return &HealthResponse{
		Status:      overallStatus,
		Service:     u.cfg.App.Name,
		Version:     u.cfg.App.Version,
		Environment: u.cfg.App.Env,
		Uptime:      uptime,
		Timestamp:   time.Now().UTC(),
		Database: DatabaseHealth{
			Status:  dbStatus,
			Driver:  u.cfg.Database.Driver,
			Message: dbMessage,
		},
	}, nil
}
