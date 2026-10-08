package route

import (
	"os"
	"strings"
	"time"

	"reservation-backend/internal/api/http/handler/admin"
	"reservation-backend/internal/api/http/handler/customer"
	"reservation-backend/internal/api/http/handler/healthcheck"
	"reservation-backend/internal/api/http/handler/staff"
	"reservation-backend/internal/api/http/middleware"
	"reservation-backend/internal/stub"
	"reservation-backend/internal/util/httpresponse"

	_ "reservation-backend/docs"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/swagger"
)

type Handlers struct {
	Health   *healthcheck.Handler
	Customer *customer.Handler
	Staff    *staff.Handler
	Admin    *admin.Handler
}

type registeredRoute struct {
	Method string
	Path   string
}

var allRoutes = []registeredRoute{
	// Customer (8 routes)
	{Method: "GET", Path: "/api/v1/shop"},
	{Method: "GET", Path: "/api/v1/auth/line/start"},
	{Method: "GET", Path: "/api/v1/auth/line/callback"},
	{Method: "GET", Path: "/api/v1/availability"},
	{Method: "POST", Path: "/api/v1/reservations"},
	{Method: "GET", Path: "/api/v1/reservations"},
	{Method: "GET", Path: "/api/v1/reservations/:reservation_id"},
	{Method: "POST", Path: "/api/v1/reservations/:reservation_id/cancel"},

	// Staff (9 routes)
	{Method: "GET", Path: "/api/v1/auth/staff/start"},
	{Method: "GET", Path: "/api/v1/auth/staff/callback"},
	{Method: "DELETE", Path: "/api/v1/staff/session"},
	{Method: "GET", Path: "/api/v1/staff/bookings"},
	{Method: "GET", Path: "/api/v1/staff/bookings/:booking_id"},
	{Method: "POST", Path: "/api/v1/staff/bookings"},
	{Method: "POST", Path: "/api/v1/staff/bookings/:booking_id/check-in"},
	{Method: "POST", Path: "/api/v1/staff/bookings/:booking_id/close"},
	{Method: "POST", Path: "/api/v1/staff/bookings/:booking_id/cancel"},

	// Staff-Admin (6 routes)
	{Method: "GET", Path: "/api/v1/staff/closures"},
	{Method: "POST", Path: "/api/v1/staff/closures"},
	{Method: "DELETE", Path: "/api/v1/staff/closures/:closure_id"},
	{Method: "GET", Path: "/api/v1/staff/people"},
	{Method: "POST", Path: "/api/v1/staff/people"},
	{Method: "PATCH", Path: "/api/v1/staff/people/:user_id"},
}

// SetupRoutes mounts all endpoints, middlewares, 405 detector, and 404 envelope fallback
func SetupRoutes(app *fiber.App, h *Handlers) {
	// Global pre-routing middlewares
	app.Use(middleware.RequestID())
	app.Use(middleware.Logger())
	app.Use(middleware.RejectShopID())

	// System & Root Endpoints (outside /api/v1)
	app.Get("/", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"service": "Room Reservation Backend Engine",
			"status":  "running",
			"health":  "/health",
			"api_v1":  "/api/v1",
			"swagger": "/swagger",
		})
	})
	app.Get("/favicon.ico", func(c *fiber.Ctx) error {
		return c.SendStatus(fiber.StatusNoContent)
	})
	docsDir := "docs"
	if _, err := os.Stat(docsDir); os.IsNotExist(err) {
		if _, err := os.Stat("../docs"); err == nil {
			docsDir = "../docs"
		} else if _, err := os.Stat("../../docs"); err == nil {
			docsDir = "../../docs"
		}
	}
	app.Static("/docs", docsDir)

	// Interactive Swagger UI
	app.Get("/swagger", func(c *fiber.Ctx) error {
		return c.Redirect("/swagger/index.html", fiber.StatusMovedPermanently)
	})
	app.Get("/swagger/*", swagger.HandlerDefault)

	// Health check (outside /api/v1)
	if h.Health != nil {
		app.Get("/health", h.Health.Check)
		app.Get("/healthz", h.Health.Check)
	}

	// Rate limiter for unauthenticated requests
	rateLimiter := middleware.NewInMemoryRateLimiter(3, 10*time.Second)

	// API v1 route group
	v1 := app.Group("/api/v1")
	v1.Use(stub.HeaderMiddleware())

	// 1. Customer Public Routes (rate limited where appropriate)
	v1.Get("/shop", h.Customer.GetShop)
	v1.Get("/auth/line/start", h.Customer.AuthStart)
	v1.Get("/auth/line/callback", h.Customer.AuthCallback)
	v1.Get("/availability", h.Customer.GetAvailability)

	// 2. Customer Authenticated Routes
	v1.Post("/reservations", rateLimiter.Limit(), middleware.RequireCustomerAuth(), h.Customer.CreateReservation)
	v1.Get("/reservations", middleware.RequireCustomerAuth(), h.Customer.ListReservations)
	v1.Get("/reservations/:reservation_id", middleware.RequireCustomerAuth(), h.Customer.GetReservation)
	v1.Post("/reservations/:reservation_id/cancel", middleware.RequireCustomerAuth(), h.Customer.CancelReservation)

	// 3. Staff Auth Routes
	v1.Get("/auth/staff/start", h.Staff.AuthStaffStart)
	v1.Get("/auth/staff/callback", h.Staff.AuthStaffCallback)
	v1.Delete("/staff/session", h.Staff.DeleteStaffSession)

	// 4. Staff Authenticated Routes
	v1.Get("/staff/bookings", middleware.RequireStaffAuth(), h.Staff.GetBookings)
	v1.Get("/staff/bookings/:booking_id", middleware.RequireStaffAuth(), h.Staff.GetBookingDetail)
	v1.Post("/staff/bookings", middleware.RequireStaffAuth(), h.Staff.CreateBooking)
	v1.Post("/staff/bookings/:booking_id/check-in", middleware.RequireStaffAuth(), h.Staff.CheckIn)
	v1.Post("/staff/bookings/:booking_id/close", middleware.RequireStaffAuth(), h.Staff.CloseSession)
	v1.Post("/staff/bookings/:booking_id/cancel", middleware.RequireStaffAuth(), h.Staff.CancelBooking)

	// 5. Staff-Admin Authenticated Routes
	v1.Get("/staff/closures", middleware.RequireStaffAdminAuth(), h.Admin.ListClosures)
	v1.Post("/staff/closures", middleware.RequireStaffAdminAuth(), h.Admin.CreateClosure)
	v1.Delete("/staff/closures/:closure_id", middleware.RequireStaffAdminAuth(), h.Admin.DeleteClosure)
	v1.Get("/staff/people", middleware.RequireStaffAdminAuth(), h.Admin.ListPeople)
	v1.Post("/staff/people", middleware.RequireStaffAdminAuth(), h.Admin.CreatePerson)
	v1.Patch("/staff/people/:user_id", middleware.RequireStaffAdminAuth(), h.Admin.UpdatePerson)

	// 405 Method Not Allowed and 404 Fallback
	app.Use(func(c *fiber.Ctx) error {
		reqPath := c.Path()
		reqMethod := c.Method()

		// Check if path exists for another method under registered routes
		for _, r := range allRoutes {
			if matchRoutePattern(r.Path, reqPath) && r.Method != reqMethod {
				return httpresponse.SendError(c, fiber.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed for this route")
			}
		}

		return httpresponse.SendError(c, fiber.StatusNotFound, "NOT_FOUND", "The requested resource was not found")
	})
}

func matchRoutePattern(pattern, path string) bool {
	pSegs := strings.Split(strings.Trim(pattern, "/"), "/")
	uSegs := strings.Split(strings.Trim(path, "/"), "/")

	if len(pSegs) != len(uSegs) {
		return false
	}

	for i := range pSegs {
		if strings.HasPrefix(pSegs[i], ":") {
			continue
		}
		if pSegs[i] != uSegs[i] {
			return false
		}
	}
	return true
}
