package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

const HeaderRequestID = "X-Request-Id"
const LocalsRequestID = "request_id"

// RequestID generates a fresh UUID per request, overwriting any incoming client-supplied value
func RequestID() fiber.Handler {
	return func(c *fiber.Ctx) error {
		reqID := uuid.New().String()
		c.Locals(LocalsRequestID, reqID)
		c.Set(HeaderRequestID, reqID)
		return c.Next()
	}
}
