package cmd

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

var newMigrationCmd = &cobra.Command{
	Use:   "new-migration [name]",
	Short: "Create a new pair of migration files (up and down SQL) with timestamp prefix",
	Args:  cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		var name string
		if len(args) > 0 {
			name = args[0]
		} else {
			fmt.Print("Enter migration name: ")
			scanner := bufio.NewScanner(os.Stdin)
			if scanner.Scan() {
				name = scanner.Text()
			}
		}

		name = strings.TrimSpace(name)
		if name == "" {
			log.Fatalf("Migration name cannot be empty")
		}

		// Sanitize migration name: lowercase and replace non-alphanumeric with underscore
		name = strings.ToLower(name)
		reg := regexp.MustCompile(`[^a-z0-9_]+`)
		name = reg.ReplaceAllString(name, "_")
		name = strings.Trim(name, "_")

		if name == "" {
			log.Fatalf("Migration name is invalid after sanitization")
		}

		// Asia/Bangkok or local 14-digit timestamp (YYYYMMDDHHMMSS)
		loc, err := time.LoadLocation("Asia/Bangkok")
		var timestamp string
		if err == nil {
			timestamp = time.Now().In(loc).Format("20060102150405")
		} else {
			timestamp = time.Now().Format("20060102150405")
		}

		dir := "db/migrations"
		if err := os.MkdirAll(dir, 0755); err != nil {
			log.Fatalf("Failed to create migrations directory: %v", err)
		}

		upFileName := fmt.Sprintf("%s_%s.up.sql", timestamp, name)
		downFileName := fmt.Sprintf("%s_%s.down.sql", timestamp, name)

		upPath := filepath.Join(dir, upFileName)
		downPath := filepath.Join(dir, downFileName)

		upHeader := fmt.Sprintf("-- Migration: %s (UP)\n-- Created at: %s\n\n", name, timestamp)
		downHeader := fmt.Sprintf("-- Migration: %s (DOWN)\n-- Created at: %s\n\n", name, timestamp)

		if err := os.WriteFile(upPath, []byte(upHeader), 0644); err != nil {
			log.Fatalf("Failed to create up migration: %v", err)
		}

		if err := os.WriteFile(downPath, []byte(downHeader), 0644); err != nil {
			log.Fatalf("Failed to create down migration: %v", err)
		}

		fmt.Printf("✅ Created migration files successfully:\n  Up:   %s\n  Down: %s\n", upPath, downPath)
	},
}
