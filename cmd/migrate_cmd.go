package cmd

import (
	"fmt"
	"log"

	"reservation-backend/internal/config"
	infraDB "reservation-backend/internal/infra/db"
	"reservation-backend/internal/infra/db/migration"

	"github.com/spf13/cobra"
)

var migrateCmd = &cobra.Command{
	Use:   "migrate [up|down|status]",
	Short: "Run database migrations",
	Args:  cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		action := "up"
		if len(args) > 0 {
			action = args[0]
		}

		cfg, err := config.LoadConfig()
		if err != nil {
			log.Fatalf("Failed to load config: %v", err)
		}

		if err := cfg.ValidateSecrets(); err != nil {
			log.Fatalf("Runtime secrets validation failed: %v", err)
		}

		conn, err := infraDB.NewConnection(cfg)
		if err != nil {
			log.Fatalf("Database connection failed: %v", err)
		}
		defer conn.Close()

		migrationDir := "db/migrations"

		switch action {
		case "up":
			log.Println("Running all pending database migrations...")
			if err := migration.Up(conn, migrationDir); err != nil {
				log.Fatalf("Migration up failed: %v", err)
			}
			log.Println("Migrations applied successfully.")

		case "down":
			log.Println("Rolling back the last migration...")
			if err := migration.Down(conn, migrationDir); err != nil {
				log.Fatalf("Rollback failed: %v", err)
			}

		case "status":
			statuses, err := migration.Status(conn, migrationDir)
			if err != nil {
				log.Fatalf("Failed to retrieve migration status: %v", err)
			}
			fmt.Println("\n=== Database Migration Status ===")
			fmt.Printf("%-50s %s\n", "Migration ID", "Status")
			fmt.Println("----------------------------------------------------------------")
			for _, s := range statuses {
				state := "⏳ PENDING"
				if s.Applied {
					state = "✅ APPLIED"
				}
				fmt.Printf("%-50s %s\n", s.ID, state)
			}
			fmt.Println("=================================")

		default:
			log.Fatalf("Unknown migration action: %s (supported: up, down, status)", action)
		}
	},
}
