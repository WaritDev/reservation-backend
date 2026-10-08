package cmd

import (
	"fmt"
	"log"
	"os"
	"os/exec"

	"github.com/spf13/cobra"
)

var swaggerCmd = &cobra.Command{
	Use:   "swagger",
	Short: "Generate OpenAPI / Swagger documentation from code annotations using swag",
	Run: func(cmd *cobra.Command, args []string) {
		log.Println("Generating Swagger documentation with swag init...")

		swagPath, err := exec.LookPath("swag")
		if err != nil {
			gopath := os.Getenv("GOPATH")
			if gopath == "" {
				home, _ := os.UserHomeDir()
				gopath = home + "/go"
			}
			swagPath = gopath + "/bin/swag"
			if _, statErr := os.Stat(swagPath); statErr != nil {
				log.Fatalf("swag CLI not found in PATH or GOPATH/bin. Please run: go install github.com/swaggo/swag/cmd/swag@latest")
			}
		}

		c := exec.Command(swagPath, "init", "--parseInternal", "-g", "main.go", "-o", "docs")
		c.Stdout = os.Stdout
		c.Stderr = os.Stderr

		if err := c.Run(); err != nil {
			log.Fatalf("Failed to generate swagger docs: %v", err)
		}

		fmt.Println("✅ Swagger documentation generated successfully into docs/ (docs.go, swagger.json, swagger.yaml)")
	},
}
