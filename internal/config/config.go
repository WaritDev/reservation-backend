package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"gopkg.in/yaml.v3"
)

type AppConfig struct {
	Name    string `yaml:"name"`
	Port    string `yaml:"port"`
	Env     string `yaml:"env"`
	Version string `yaml:"version"`
}

type DatabaseConfig struct {
	Driver      string `yaml:"driver"`
	Host        string `yaml:"host"`
	Port        string `yaml:"port"`
	User        string `yaml:"user"`
	Password    string `yaml:"password"`
	DBName      string `yaml:"dbname"`
	SSLMode     string `yaml:"sslmode"`
	AutoMigrate bool   `yaml:"auto_migrate"`
}

type GiscusConfig struct {
	Enabled          bool   `yaml:"enabled"`
	Repo             string `yaml:"repo"`
	RepoID           string `yaml:"repo_id"`
	Category         string `yaml:"category"`
	CategoryID       string `yaml:"category_id"`
	Mapping          string `yaml:"mapping"`
	Strict           string `yaml:"strict"`
	ReactionsEnabled string `yaml:"reactions_enabled"`
	EmitMetadata     string `yaml:"emit_metadata"`
	InputPosition    string `yaml:"input_position"`
	Theme            string `yaml:"theme"`
	Lang             string `yaml:"lang"`
}

type DocsConfig struct {
	Giscus GiscusConfig `yaml:"giscus"`
}

type Config struct {
	App      AppConfig      `yaml:"app"`
	Database DatabaseConfig `yaml:"database"`
	Docs     DocsConfig     `yaml:"docs"`
}

// LoadConfig loads configuration from env.yaml, .env, and environment variables
func LoadConfig() (*Config, error) {
	// 1. Defaults
	cfg := &Config{
		App: AppConfig{
			Name:    "reservation-backend",
			Port:    "8081",
			Env:     "development",
			Version: "1.0.0",
		},
		Database: DatabaseConfig{
			Driver:      "postgres",
			Host:        "localhost",
			Port:        "5432",
			User:        "postgres",
			Password:    "",
			DBName:      "reservation_db",
			SSLMode:     "disable",
			AutoMigrate: true,
		},
		Docs: DocsConfig{
			Giscus: GiscusConfig{
				Enabled:          true,
				Repo:             "WaritDev/reservation-backend",
				RepoID:           "",
				Category:         "General",
				CategoryID:       "",
				Mapping:          "pathname",
				ReactionsEnabled: "1",
				Theme:            "light",
				Lang:             "th",
			},
		},
	}

	// 2. Read env.yaml if present (search current or parent directories)
	for _, p := range []string{"env.yaml", "../env.yaml", "../../env.yaml"} {
		if data, err := os.ReadFile(p); err == nil {
			_ = yaml.Unmarshal(data, cfg)
			break
		}
	}

	// 3. Load .env if present (search current or parent directories)
	for _, p := range []string{".env", "../.env", "../../.env"} {
		if _, err := os.Stat(p); err == nil {
			_ = godotenv.Load(p)
			break
		}
	}

	// 4. Override with direct environment variables if set
	if v := os.Getenv("APP_NAME"); v != "" {
		cfg.App.Name = v
	}
	if v := os.Getenv("APP_PORT"); v != "" {
		cfg.App.Port = v
	}
	if v := os.Getenv("PORT"); v != "" {
		cfg.App.Port = v
	}
	if v := os.Getenv("APP_ENV"); v != "" {
		cfg.App.Env = v
	}
	if v := os.Getenv("APP_VERSION"); v != "" {
		cfg.App.Version = v
	}

	if v := os.Getenv("DB_DRIVER"); v != "" {
		cfg.Database.Driver = v
	}
	if v := os.Getenv("DB_HOST"); v != "" {
		cfg.Database.Host = v
	}
	if v := os.Getenv("DB_PORT"); v != "" {
		cfg.Database.Port = v
	}
	if v := os.Getenv("DB_USER"); v != "" {
		cfg.Database.User = v
	}
	if v := os.Getenv("DB_PASSWORD"); v != "" {
		cfg.Database.Password = v
	}
	if v := os.Getenv("DB_NAME"); v != "" {
		cfg.Database.DBName = v
	}
	if v := os.Getenv("DB_SSLMODE"); v != "" {
		cfg.Database.SSLMode = v
	}
	if v := os.Getenv("AUTO_MIGRATE"); v != "" {
		cfg.Database.AutoMigrate = v == "true" || v == "1" || v == "yes"
	}

	if v := os.Getenv("GISCUS_ENABLED"); v != "" {
		cfg.Docs.Giscus.Enabled = v == "true" || v == "1" || v == "yes"
	}
	if v := os.Getenv("GISCUS_REPO"); v != "" {
		cfg.Docs.Giscus.Repo = v
	}
	if v := os.Getenv("GISCUS_REPO_ID"); v != "" {
		cfg.Docs.Giscus.RepoID = v
	}
	if v := os.Getenv("GISCUS_CATEGORY"); v != "" {
		cfg.Docs.Giscus.Category = v
	}
	if v := os.Getenv("GISCUS_CATEGORY_ID"); v != "" {
		cfg.Docs.Giscus.CategoryID = v
	}
	if v := os.Getenv("GISCUS_MAPPING"); v != "" {
		cfg.Docs.Giscus.Mapping = v
	}
	if v := os.Getenv("GISCUS_STRICT"); v != "" {
		cfg.Docs.Giscus.Strict = v
	}
	if v := os.Getenv("GISCUS_REACTIONS_ENABLED"); v != "" {
		cfg.Docs.Giscus.ReactionsEnabled = v
	}
	if v := os.Getenv("GISCUS_EMIT_METADATA"); v != "" {
		cfg.Docs.Giscus.EmitMetadata = v
	}
	if v := os.Getenv("GISCUS_INPUT_POSITION"); v != "" {
		cfg.Docs.Giscus.InputPosition = v
	}
	if v := os.Getenv("GISCUS_THEME"); v != "" {
		cfg.Docs.Giscus.Theme = v
	}
	if v := os.Getenv("GISCUS_LANG"); v != "" {
		cfg.Docs.Giscus.Lang = v
	}

	return cfg, nil
}

// ValidateSecrets verifies that all runtime secrets are supplied via environment variables.
// If any required secret is missing or empty, it returns an error naming the missing variable (ISSUE-4, NFR-09).
func (c *Config) ValidateSecrets() error {
	if c.Database.Password == "" {
		return fmt.Errorf("missing required environment variable: DB_PASSWORD")
	}
	return nil
}
