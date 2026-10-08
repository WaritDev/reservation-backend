package entity

import "time"

// HealthStatus represents application health status information
type HealthStatus struct {
	Status    string    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
	Uptime    string    `json:"uptime"`
	Database  string    `json:"database"`
	Version   string    `json:"version"`
}
