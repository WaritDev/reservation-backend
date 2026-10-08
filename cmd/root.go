package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "reservation-backend",
	Short: "Hourly Room Reservation Multi-Tenant Backend Engine",
	Long: `Reservation Backend Engine built with Go Fiber, PostgreSQL, and sqlc.
Designed for high concurrency with PostgreSQL EXCLUDE constraints and RLS multi-tenancy.`,
	Run: func(cmd *cobra.Command, args []string) {
		serveCmd.Run(cmd, args)
	},
}

// Execute runs the root CLI command
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(serveCmd)
	rootCmd.AddCommand(migrateCmd)
	rootCmd.AddCommand(newMigrationCmd)
	rootCmd.AddCommand(printConfigCmd)
	rootCmd.AddCommand(generateSQLBuilderCmd)
	rootCmd.AddCommand(swaggerCmd)
	rootCmd.AddCommand(testAcceptanceCmd)
}
