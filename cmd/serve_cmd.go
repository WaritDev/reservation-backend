package cmd

import (
	"log"
	"time"

	"reservation-backend/internal/config"
	"reservation-backend/internal/infra/db/migration"
	"reservation-backend/internal/server"

	"github.com/spf13/cobra"
)

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the Fiber REST HTTP API server",
	Run: func(cmd *cobra.Command, args []string) {
		startTime := time.Now()

		// 1. Load configuration
		cfg, err := config.LoadConfig()
		if err != nil {
			log.Fatalf("Failed to load config: %v", err)
		}

		// 2. Validate runtime secrets (NFR-09, ISSUE-4)
		if err := cfg.ValidateSecrets(); err != nil {
			log.Fatalf("Runtime secrets validation failed: %v", err)
		}

		// 3. Wire dependencies
		deps := server.BuildDependencies(cfg, startTime)

		// 3. Auto-migrate if enabled and DB is available
		if deps.DB != nil && cfg.Database.AutoMigrate {
			log.Println("[Migration] Running auto-migrations...")
			if err := migration.Up(deps.DB, "db/migrations"); err != nil {
				log.Printf("Warning: Migration error: %v", err)
			}
		}

		// 4. Start HTTP server
		srv := server.NewServer(deps)
		if err := srv.Start(); err != nil {
			log.Fatalf("Server stopped with error: %v", err)
		}
	},
}
