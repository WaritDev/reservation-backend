package handler

import (
	"net/http"

	"reservation-backend/internal/config"
	"reservation-backend/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

type RouterConfig struct {
	App           *fiber.App
	Config        *config.Config
	HealthHandler *HealthHandler
}

// SetupRoutes registers all application middlewares and routes
func SetupRoutes(r *RouterConfig) {
	// Global Middlewares
	r.App.Use(recover.New())
	r.App.Use(logger.New(logger.Config{
		Format:     "[${time}] ${status} - ${latency} ${method} ${path}\n",
		TimeFormat: "2006-01-02 15:04:05",
	}))
	r.App.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,PUT,DELETE,PATCH,OPTIONS",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
	}))

	// Root Route
	r.App.Get("/", func(c *fiber.Ctx) error {
		return response.Success(c, http.StatusOK, "Welcome to "+r.Config.App.Name+" API", fiber.Map{
			"version": r.Config.App.Version,
			"docs":    "/health or /api/v1/health",
		})
	})

	// Direct Health Check Route
	r.App.Get("/health", r.HealthHandler.Check)

	// API v1 Route Group
	v1 := r.App.Group("/api/v1")
	v1.Get("/health", r.HealthHandler.Check)

	// 404 Not Found Handler
	r.App.Use(func(c *fiber.Ctx) error {
		return response.Error(c, http.StatusNotFound, "Resource not found", fiber.Map{
			"path":   c.Path(),
			"method": c.Method(),
		})
	})
}
