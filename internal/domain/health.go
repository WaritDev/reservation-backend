package domain

import (
	"context"
	"time"
)

type DatabaseStatus string

const (
	StatusUp   DatabaseStatus = "UP"
	StatusDown DatabaseStatus = "DOWN"
)

// DatabaseHealth holds database connection status details
type DatabaseHealth struct {
	Status  DatabaseStatus `json:"status"`
	Driver  string         `json:"driver"`
	Message string         `json:"message"`
}

// HealthStatus represents the overall application health model
type HealthStatus struct {
	Status    string         `json:"status"`
	Service   string         `json:"service"`
	Version   string         `json:"version"`
	Environment string       `json:"environment"`
	Uptime    string         `json:"uptime"`
	Timestamp time.Time      `json:"timestamp"`
	Database  DatabaseHealth `json:"database"`
}

// HealthRepository defines the interface for database health checking
type HealthRepository interface {
	Ping(ctx context.Context) error
}

// HealthUseCase defines the interface for health business logic
type HealthUseCase interface {
	Check(ctx context.Context) (*HealthStatus, error)
}
