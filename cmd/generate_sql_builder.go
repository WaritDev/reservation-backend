package cmd

import (
	"fmt"
	"log"
	"os"
	"os/exec"

	"github.com/spf13/cobra"
)

var generateSQLBuilderCmd = &cobra.Command{
	Use:   "generate-sql-builder",
	Short: "Run sqlc to generate Go database code from SQL schema and queries",
	Run: func(cmd *cobra.Command, args []string) {
		log.Println("Executing sqlc generate...")
		c := exec.Command("sqlc", "generate")
		c.Stdout = os.Stdout
		c.Stderr = os.Stderr

		if err := c.Run(); err != nil {
			log.Fatalf("Failed to run sqlc generate: %v", err)
		}
		fmt.Println("sqlc code generation completed successfully.")
	},
}
