package middleware

import (
	"encoding/json"
	"strings"

	"reservation-backend/internal/util/httpresponse"

	"github.com/gofiber/fiber/v2"
)

// RejectShopID blocks any request containing shop_id in query params or json body
func RejectShopID() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// 1. Check query params
		if c.Query("shop_id") != "" || c.Query("shop") != "" {
			return httpresponse.SendError(c, fiber.StatusBadRequest, "BAD_REQUEST", "shop identifier is not permitted in query parameters")
		}

		// 2. Check request body if JSON
		if strings.HasPrefix(c.Get("Content-Type"), "application/json") {
			body := c.Body()
			if len(body) > 0 {
				var topLevel map[string]json.RawMessage
				if err := json.Unmarshal(body, &topLevel); err == nil {
					if _, hasID := topLevel["shop_id"]; hasID {
						return httpresponse.SendError(c, fiber.StatusBadRequest, "BAD_REQUEST", "shop identifier is not permitted in request body")
					}
					if _, hasShop := topLevel["shop"]; hasShop {
						return httpresponse.SendError(c, fiber.StatusBadRequest, "BAD_REQUEST", "shop identifier is not permitted in request body")
					}
				}
			}
		}

		return c.Next()
	}
}
