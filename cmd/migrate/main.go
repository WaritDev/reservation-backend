package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"reservation-backend/internal/config"
	"reservation-backend/internal/database"
	"reservation-backend/internal/database/migration"
)

func main() {
	flag.Usage = func() {
		fmt.Println("Usage: go run cmd/migrate/main.go [command] [args]")
		fmt.Println("\nCommands:")
		fmt.Println("  up              Run all pending migrations")
		fmt.Println("  down            Rollback the last migration")
		fmt.Println("  status          Show status of all migrations")
		fmt.Println("  to <version>    Migrate up to a specific version")
		fmt.Println("  rollback-to <v> Rollback down to a specific version")
	}
	flag.Parse()

	args := flag.Args()
	cmd := "up"
	if len(args) > 0 {
		cmd = args[0]
	}

	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	db, err := database.NewDatabase(cfg)
	if err != nil {
		log.Fatalf("Database connection failed: %v", err)
	}

	switch cmd {
	case "up":
		log.Println("Running all pending migrations...")
		if err := migration.Up(db); err != nil {
			log.Fatalf("Migration up failed: %v", err)
		}

	case "down", "rollback":
		log.Println("Rolling back the last migration...")
		if err := migration.RollbackLast(db); err != nil {
			log.Fatalf("Rollback failed: %v", err)
		}

	case "status":
		statuses, err := migration.Status(db)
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

	case "to":
		if len(args) < 2 {
			log.Fatal("Error: please specify migration version ID. Example: go run cmd/migrate/main.go to 202609240001_create_reservations_table")
		}
		target := args[1]
		log.Printf("Migrating up to: %s\n", target)
		if err := migration.MigrateTo(db, target); err != nil {
			log.Fatalf("Migrate to %s failed: %v", target, err)
		}

	case "rollback-to":
		if len(args) < 2 {
			log.Fatal("Error: please specify migration version ID. Example: go run cmd/migrate/main.go rollback-to 202609240001_create_reservations_table")
		}
		target := args[1]
		log.Printf("Rolling back to: %s\n", target)
		if err := migration.RollbackTo(db, target); err != nil {
			log.Fatalf("Rollback to %s failed: %v", target, err)
		}

	default:
		fmt.Printf("Unknown command: %s\n\n", cmd)
		flag.Usage()
		os.Exit(1)
	}
}
