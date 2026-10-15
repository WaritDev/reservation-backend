package cmd

import (
	"context"
	"fmt"
	"log"
	"time"

	"reservation-backend/internal/config"
	infraDB "reservation-backend/internal/infra/db"
	"reservation-backend/internal/infra/db/seed"

	"github.com/spf13/cobra"
)

var seedCmd = &cobra.Command{
	Use:   "seed",
	Short: "Seed initial pilot data idempotently",
	Long:  "Seeds the database with pilot room types, rooms, operating hours, time slots, and staff admin idempotently.",
	Run: func(cmd *cobra.Command, args []string) {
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

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		res, err := seed.Run(ctx, conn)
		if err != nil {
			log.Fatalf("Seed failed: %v", err)
		}

		if res.AlreadySeeded {
			fmt.Println("Seed completed: database already contained seed data, no modifications made.")
		} else {
			fmt.Printf("Seed completed successfully: %d room types, %d rooms, %d operating hours, %d time slots, %d staff admins created.\n",
				res.RoomTypesCreated, res.RoomsCreated, res.OperatingHoursCreated, res.TimeSlotsCreated, res.StaffAdminCreated)
		}
	},
}

func init() {
	rootCmd.AddCommand(seedCmd)
}
