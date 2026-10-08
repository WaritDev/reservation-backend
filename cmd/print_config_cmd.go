package cmd

import (
	"fmt"
	"log"

	"reservation-backend/internal/config"

	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

var printConfigCmd = &cobra.Command{
	Use:   "print-config",
	Short: "Print the current loaded configuration",
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.LoadConfig()
		if err != nil {
			log.Fatalf("Failed to load config: %v", err)
		}

		// Mask password
		safeCfg := *cfg
		if safeCfg.Database.Password != "" {
			safeCfg.Database.Password = "********"
		}

		out, err := yaml.Marshal(safeCfg)
		if err != nil {
			log.Fatalf("Failed to serialize config: %v", err)
		}

		fmt.Println("=== Loaded Application Configuration ===")
		fmt.Println(string(out))
	},
}
