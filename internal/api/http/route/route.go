package route

import (
	"os"
	"strings"
	"time"

	"reservation-backend/internal/api/http/middleware"
	"reservation-backend/internal/config"
	"reservation-backend/internal/stub"
	"reservation-backend/internal/util/httpresponse"

	_ "reservation-backend/docs"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/swagger"
)

// Consumer-side interfaces (Interface Segregation & Dependency Inversion)
type HealthHandler interface {
	Check(c *fiber.Ctx) error
}

type CustomerHandler interface {
	GetShop(c *fiber.Ctx) error
	AuthStart(c *fiber.Ctx) error
	AuthCallback(c *fiber.Ctx) error
	GetAvailability(c *fiber.Ctx) error
	CreateReservation(c *fiber.Ctx) error
	ListReservations(c *fiber.Ctx) error
	GetReservation(c *fiber.Ctx) error
	CancelReservation(c *fiber.Ctx) error
}

type StaffHandler interface {
	AuthStaffStart(c *fiber.Ctx) error
	AuthStaffCallback(c *fiber.Ctx) error
	DeleteStaffSession(c *fiber.Ctx) error
	GetBookings(c *fiber.Ctx) error
	GetBookingDetail(c *fiber.Ctx) error
	CreateBooking(c *fiber.Ctx) error
	CheckIn(c *fiber.Ctx) error
	CloseSession(c *fiber.Ctx) error
	CancelBooking(c *fiber.Ctx) error
}

type AdminHandler interface {
	ListClosures(c *fiber.Ctx) error
	CreateClosure(c *fiber.Ctx) error
	DeleteClosure(c *fiber.Ctx) error
	ListPeople(c *fiber.Ctx) error
	CreatePerson(c *fiber.Ctx) error
	UpdatePerson(c *fiber.Ctx) error
}

// Handlers bundles the interface contracts required by the HTTP routing layer
type Handlers struct {
	Config   *config.Config
	Health   HealthHandler
	Customer CustomerHandler
	Staff    StaffHandler
	Admin    AdminHandler
}

// SetupRoutes registers all global middlewares, route groups, and fallback handlers
func SetupRoutes(app *fiber.App, h *Handlers) {
	// 1. Global Pre-routing Middlewares
	app.Use(middleware.RequestID())
	app.Use(middleware.Logger())
	app.Use(middleware.RejectShopID())

	// 2. System Endpoints & Documentation
	registerSystemRoutes(app, h)

	// 3. API v1 Routes
	registerAPIV1(app, h)

	// 4. Fallback: 405 Method Not Allowed & 404 Not Found (DRY: dynamic route inspection)
	app.Use(methodNotAllowedOrNotFound(app))
}

func registerSystemRoutes(app *fiber.App, h *Handlers) {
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

	// Static OpenAPI specs & Swagger UI
	docsDir := resolveDocsDir()
	app.Static("/docs", docsDir)

	app.Get("/swagger", func(c *fiber.Ctx) error {
		return c.Redirect("/swagger/index.html", fiber.StatusMovedPermanently)
	})

	swaggerCfg := swagger.Config{
		URL: "/docs/swagger.json",
	}
	if h != nil && h.Config != nil && h.Config.Docs.Giscus.Enabled {
		swaggerCfg.CustomScript = buildGiscusScript(h.Config.Docs.Giscus)
		swaggerCfg.CustomStyle = buildGiscusStyle()
	}

	app.Get("/swagger/*", swagger.New(swaggerCfg))

	// Health Check
	if h != nil && h.Health != nil {
		app.Get("/health", h.Health.Check)
		app.Get("/healthz", h.Health.Check)
	}
}

func registerAPIV1(app *fiber.App, h *Handlers) {
	v1 := app.Group("/api/v1", stub.HeaderMiddleware())
	rateLimiter := middleware.NewInMemoryRateLimiter(3, 10*time.Second)

	// Customer Routes
	if h.Customer != nil {
		v1.Get("/shop", h.Customer.GetShop)
		v1.Get("/auth/line/start", h.Customer.AuthStart)
		v1.Get("/auth/line/callback", h.Customer.AuthCallback)
		v1.Get("/availability", h.Customer.GetAvailability)
		v1.Post("/reservations", rateLimiter.Limit(), middleware.RequireCustomerAuth(), h.Customer.CreateReservation)
		v1.Get("/reservations", middleware.RequireCustomerAuth(), h.Customer.ListReservations)
		v1.Get("/reservations/:reservation_id", middleware.RequireCustomerAuth(), h.Customer.GetReservation)
		v1.Post("/reservations/:reservation_id/cancel", middleware.RequireCustomerAuth(), h.Customer.CancelReservation)
	}

	// Staff Routes
	if h.Staff != nil {
		v1.Get("/auth/staff/start", h.Staff.AuthStaffStart)
		v1.Get("/auth/staff/callback", h.Staff.AuthStaffCallback)
		v1.Delete("/staff/session", h.Staff.DeleteStaffSession)
		v1.Get("/staff/bookings", middleware.RequireStaffAuth(), h.Staff.GetBookings)
		v1.Get("/staff/bookings/:booking_id", middleware.RequireStaffAuth(), h.Staff.GetBookingDetail)
		v1.Post("/staff/bookings", middleware.RequireStaffAuth(), h.Staff.CreateBooking)
		v1.Post("/staff/bookings/:booking_id/check-in", middleware.RequireStaffAuth(), h.Staff.CheckIn)
		v1.Post("/staff/bookings/:booking_id/close", middleware.RequireStaffAuth(), h.Staff.CloseSession)
		v1.Post("/staff/bookings/:booking_id/cancel", middleware.RequireStaffAuth(), h.Staff.CancelBooking)
	}

	// Staff Admin Routes
	if h.Admin != nil {
		v1.Get("/staff/closures", middleware.RequireStaffAdminAuth(), h.Admin.ListClosures)
		v1.Post("/staff/closures", middleware.RequireStaffAdminAuth(), h.Admin.CreateClosure)
		v1.Delete("/staff/closures/:closure_id", middleware.RequireStaffAdminAuth(), h.Admin.DeleteClosure)
		v1.Get("/staff/people", middleware.RequireStaffAdminAuth(), h.Admin.ListPeople)
		v1.Post("/staff/people", middleware.RequireStaffAdminAuth(), h.Admin.CreatePerson)
		v1.Patch("/staff/people/:user_id", middleware.RequireStaffAdminAuth(), h.Admin.UpdatePerson)
	}
}

// methodNotAllowedOrNotFound inspects Fiber's registered routes dynamically (DRY: eliminates duplicated route slice)
func methodNotAllowedOrNotFound(app *fiber.App) fiber.Handler {
	return func(c *fiber.Ctx) error {
		reqPath := c.Path()
		reqMethod := c.Method()

		for _, r := range app.GetRoutes(true) {
			if r.Method == reqMethod {
				continue
			}
			if matchRoutePattern(r.Path, reqPath) {
				return httpresponse.SendError(c, fiber.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed for this route")
			}
		}

		return httpresponse.SendError(c, fiber.StatusNotFound, "NOT_FOUND", "The requested resource was not found")
	}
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

func resolveDocsDir() string {
	candidates := []string{"docs", "../docs", "../../docs"}
	for _, dir := range candidates {
		if _, err := os.Stat(dir); err == nil {
			return dir
		}
	}
	return "docs"
}
