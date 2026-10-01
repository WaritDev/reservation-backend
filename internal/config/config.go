package config

import (
	"os"

	"github.com/joho/godotenv"
)

type AppConfig struct {
	Name    string
	Port    string
	Env     string
	Version string
}

type DatabaseConfig struct {
	Driver      string // "sqlite" or "postgres"
	Host        string
	Port        string
	User        string
	Password    string
	DBName      string
	SSLMode     string
	SQLitePath  string
	AutoMigrate bool
}

type Config struct {
	App      AppConfig
	Database DatabaseConfig
}

func LoadConfig() (*Config, error) {
	// Load .env if it exists, ignore error if file not found
	_ = godotenv.Load()

	cfg := &Config{
		App: AppConfig{
			Name:    getEnv("APP_NAME", "reservation-backend"),
			Port:    getEnv("APP_PORT", "8081"),
			Env:     getEnv("APP_ENV", "development"),
			Version: getEnv("APP_VERSION", "1.0.0"),
		},
		Database: DatabaseConfig{
			Driver:      getEnv("DB_DRIVER", "sqlite"),
			Host:        getEnv("DB_HOST", "localhost"),
			Port:        getEnv("DB_PORT", "5432"),
			User:        getEnv("DB_USER", "postgres"),
			Password:    getEnv("DB_PASSWORD", "postgres"),
			DBName:      getEnv("DB_NAME", "reservation_db"),
			SSLMode:     getEnv("DB_SSLMODE", "disable"),
			SQLitePath:  getEnv("DB_SQLITE_PATH", "reservation.db"),
			AutoMigrate: getEnvAsBool("AUTO_MIGRATE", true),
		},
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists && value != "" {
		return value
	}
	return fallback
}

func getEnvAsBool(key string, fallback bool) bool {
	if value, exists := os.LookupEnv(key); exists {
		return value == "true" || value == "1" || value == "yes"
	}
	return fallback
}

