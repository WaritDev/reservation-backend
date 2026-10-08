package db

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	"reservation-backend/internal/config"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// NewConnection initializes a raw PostgreSQL connection pool using pgx stdlib
func NewConnection(cfg *config.Config) (*sql.DB, error) {
	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.DBName,
		cfg.Database.SSLMode,
	)

	conn, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open raw postgres connection: %w", err)
	}

	conn.SetMaxIdleConns(10)
	conn.SetMaxOpenConns(50)
	conn.SetConnMaxLifetime(time.Hour)
	conn.SetConnMaxIdleTime(15 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := conn.PingContext(ctx); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("failed to ping raw postgres: %w", err)
	}

	log.Printf("[Database] Connected successfully to Raw PostgreSQL (%s:%s/%s)",
		cfg.Database.Host, cfg.Database.Port, cfg.Database.DBName)
	return conn, nil
}
