package middleware

import (
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v2"
)

// Logger logs each request with structured attributes using slog
func Logger() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		err := c.Next()
		latency := time.Since(start)

		reqID, _ := c.Locals(LocalsRequestID).(string)
		status := c.Response().StatusCode()

		slog.Info("HTTP request",
			slog.Int("status", status),
			slog.Duration("latency", latency),
			slog.String("method", c.Method()),
			slog.String("path", c.OriginalURL()),
			slog.String("req_id", reqID),
		)

		return err
	}
}
