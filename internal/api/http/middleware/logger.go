package middleware

import (
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
)

// Logger logs each request with status, latency, and req_id
func Logger() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		err := c.Next()
		latency := time.Since(start)

		reqID, _ := c.Locals(LocalsRequestID).(string)
		status := c.Response().StatusCode()
		timestamp := time.Now().Format("2006-01-02 15:04:05")

		fmt.Printf("[%s] %d - %v %s %s (req_id: %s)\n",
			timestamp,
			status,
			latency,
			c.Method(),
			c.OriginalURL(),
			reqID,
		)

		return err
	}
}
