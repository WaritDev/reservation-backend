package repository

import "context"

// HealthRepository defines the interface for database health check verification
type HealthRepository interface {
	Ping(ctx context.Context) error
}
