package stub

import (
	"fmt"
	"strings"

	"github.com/gofiber/fiber/v2"
)

// RouteEntry represents a stubbed endpoint in the registry
type RouteEntry struct {
	Method      string `json:"method"`
	Path        string `json:"path"`
	Role        string `json:"role"`
	Description string `json:"description"`
}

// Registry holds all Phase 1 Shelf stubbed routes (twenty-three in total)
var Registry = []RouteEntry{
	// Customer Routes (8)
	{Method: "GET", Path: "/api/v1/shop", Role: "customer", Description: "Shop info & rate"},
	{Method: "GET", Path: "/api/v1/auth/:provider/start", Role: "customer", Description: "OAuth start"},
	{Method: "GET", Path: "/api/v1/auth/:provider/callback", Role: "customer", Description: "OAuth callback"},
	{Method: "GET", Path: "/api/v1/availability", Role: "customer", Description: "Operating day & available hours"},
	{Method: "POST", Path: "/api/v1/reservations", Role: "customer", Description: "Create customer reservation"},
	{Method: "GET", Path: "/api/v1/reservations", Role: "customer", Description: "List customer bookings"},
	{Method: "GET", Path: "/api/v1/reservations/:id", Role: "customer", Description: "Get customer booking detail"},
	{Method: "POST", Path: "/api/v1/reservations/:id/cancel", Role: "customer", Description: "Cancel customer reservation"},

	// Staff Routes (9)
	{Method: "GET", Path: "/api/v1/auth/staff/start", Role: "staff", Description: "Google staff login start"},
	{Method: "GET", Path: "/api/v1/auth/staff/callback", Role: "staff", Description: "Google staff login callback"},
	{Method: "DELETE", Path: "/api/v1/staff/session", Role: "staff", Description: "Staff sign out"},
	{Method: "GET", Path: "/api/v1/staff/bookings", Role: "staff", Description: "List staff bookings for date"},
	{Method: "GET", Path: "/api/v1/staff/bookings/:id", Role: "staff", Description: "Get staff booking with messages"},
	{Method: "POST", Path: "/api/v1/staff/bookings", Role: "staff", Description: "Staff create phone/walk-in booking"},
	{Method: "POST", Path: "/api/v1/staff/bookings/:id/check-in", Role: "staff", Description: "Staff check in customer"},
	{Method: "POST", Path: "/api/v1/staff/bookings/:id/close", Role: "staff", Description: "Staff close session"},
	{Method: "POST", Path: "/api/v1/staff/bookings/:id/cancel", Role: "staff", Description: "Staff cancel booking with reason"},

	// Staff Admin Routes (6)
	{Method: "GET", Path: "/api/v1/staff/closures", Role: "staff_admin", Description: "List closures"},
	{Method: "POST", Path: "/api/v1/staff/closures", Role: "staff_admin", Description: "Create closure"},
	{Method: "DELETE", Path: "/api/v1/staff/closures/:id", Role: "staff_admin", Description: "Delete closure"},
	{Method: "GET", Path: "/api/v1/staff/people", Role: "staff_admin", Description: "List staff members"},
	{Method: "POST", Path: "/api/v1/staff/people", Role: "staff_admin", Description: "Add staff member"},
	{Method: "PATCH", Path: "/api/v1/staff/people/:id", Role: "staff_admin", Description: "Update staff in_service status"},
}

// HeaderMiddleware adds the X-Stub: true header on every response
func HeaderMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		c.Set("X-Stub", "true")
		return c.Next()
	}
}

// Count returns the number of active stub routes in registry
func Count() int {
	return len(Registry)
}

// FormatStubList returns a formatted bulleted list of all remaining stub routes
func FormatStubList() string {
	var sb strings.Builder
	for i, r := range Registry {
		sb.WriteString(fmt.Sprintf("  %2d. [%-6s] %-35s (%s - %s)\n", i+1, r.Method, r.Path, r.Role, r.Description))
	}
	return sb.String()
}

// ValidateReleaseBuild checks if the stub registry is empty.
// If not, it returns an error describing the failure and listing the remaining stubs.
func ValidateReleaseBuild() error {
	if len(Registry) > 0 {
		return fmt.Errorf("RELEASE GUARD FAILURE: stub registry is non-empty (%d stubs remaining):\n%s", len(Registry), FormatStubList())
	}
	return nil
}
