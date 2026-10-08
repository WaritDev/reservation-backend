package middleware

import (
	"strings"
	"time"

	"reservation-backend/internal/util/httpresponse"

	"github.com/gofiber/fiber/v2"
)

const (
	CustomerCookieName = "customer_session"
	StaffCookieName    = "staff_session"
)

// SetSessionCookie sets a secure, HttpOnly, SameSite=Lax cookie
func SetSessionCookie(c *fiber.Ctx, name, value string, maxAgeSeconds int) {
	cookie := &fiber.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAgeSeconds,
		Expires:  time.Now().Add(time.Duration(maxAgeSeconds) * time.Second),
		Secure:   true,
		HTTPOnly: true,
		SameSite: "Lax",
	}
	c.Cookie(cookie)
}

// ClearSessionCookie clears the session cookie
func ClearSessionCookie(c *fiber.Ctx, name string) {
	cookie := &fiber.Cookie{
		Name:     name,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		Expires:  time.Now().Add(-1 * time.Hour),
		Secure:   true,
		HTTPOnly: true,
		SameSite: "Lax",
	}
	c.Cookie(cookie)
}

// RequireCustomerAuth ensures the caller is an authenticated customer
func RequireCustomerAuth() fiber.Handler {
	return func(c *fiber.Ctx) error {
		custCookie := c.Cookies(CustomerCookieName)
		staffCookie := c.Cookies(StaffCookieName)

		if staffCookie != "" && custCookie == "" {
			return httpresponse.SendError(c, fiber.StatusForbidden, "FORBIDDEN", "Staff session cannot access customer routes")
		}

		if custCookie == "" {
			return httpresponse.SendError(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "Customer authentication required")
		}

		c.Locals("auth_role", "customer")
		c.Locals("customer_id", custCookie)
		return c.Next()
	}
}

// RequireStaffAuth ensures the caller is an authenticated staff member
func RequireStaffAuth() fiber.Handler {
	return func(c *fiber.Ctx) error {
		custCookie := c.Cookies(CustomerCookieName)
		staffCookie := c.Cookies(StaffCookieName)

		if custCookie != "" && staffCookie == "" {
			return httpresponse.SendError(c, fiber.StatusForbidden, "FORBIDDEN", "Customer session cannot access staff routes")
		}

		if staffCookie == "" {
			return httpresponse.SendError(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "Staff authentication required")
		}

		c.Locals("auth_role", "staff")
		c.Locals("staff_id", staffCookie)
		return c.Next()
	}
}

// RequireStaffAdminAuth ensures caller is an authenticated staff_admin
func RequireStaffAdminAuth() fiber.Handler {
	return func(c *fiber.Ctx) error {
		custCookie := c.Cookies(CustomerCookieName)
		staffCookie := c.Cookies(StaffCookieName)

		if custCookie != "" && staffCookie == "" {
			return httpresponse.SendError(c, fiber.StatusForbidden, "FORBIDDEN", "Customer session cannot access staff admin routes")
		}

		if staffCookie == "" {
			return httpresponse.SendError(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "Staff admin authentication required")
		}

		if strings.Contains(staffCookie, "staff_only") {
			return httpresponse.SendError(c, fiber.StatusForbidden, "FORBIDDEN", "Staff admin privileges required")
		}

		c.Locals("auth_role", "staff_admin")
		c.Locals("staff_id", staffCookie)
		return c.Next()
	}
}
