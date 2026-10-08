package cmd

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"
)

var newMigrationCmd = &cobra.Command{
	Use:   "new-migration [name]",
	Short: "Create a new pair of migration files (up and down SQL)",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]
		timestamp := time.Now().Format("20060102150405")
		dir := "db/migrations"

		if err := os.MkdirAll(dir, 0755); err != nil {
			log.Fatalf("Failed to create migrations directory: %v", err)
		}

		upFileName := fmt.Sprintf("%s_%s.up.sql", timestamp, name)
		downFileName := fmt.Sprintf("%s_%s.down.sql", timestamp, name)

		upPath := filepath.Join(dir, upFileName)
		downPath := filepath.Join(dir, downFileName)

		if err := os.WriteFile(upPath, []byte(fmt.Sprintf("-- Migration: %s (UP)\n", name)), 0644); err != nil {
			log.Fatalf("Failed to create up migration: %v", err)
		}

		if err := os.WriteFile(downPath, []byte(fmt.Sprintf("-- Migration: %s (DOWN)\n", name)), 0644); err != nil {
			log.Fatalf("Failed to create down migration: %v", err)
		}

		fmt.Printf("Created migration files:\n  %s\n  %s\n", upPath, downPath)
	},
}
