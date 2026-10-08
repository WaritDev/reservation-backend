package server

import (
	"reservation-backend/internal/util/httpresponse"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

// ConfigureServerMiddleware sets up global Fiber middlewares
func ConfigureServerMiddleware(app *fiber.App) {
	app.Use(cors.New(cors.Config{
		AllowOriginsFunc: func(origin string) bool {
			return true
		},
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization, X-Request-Id",
		AllowMethods:     "GET, POST, PUT, PATCH, DELETE, OPTIONS",
		AllowCredentials: true,
	}))

	app.Use(recover.New(recover.Config{
		EnableStackTrace: false,
		StackTraceHandler: func(c *fiber.Ctx, e any) {
			_ = httpresponse.SendError(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", "Internal Server Error")
		},
	}))
}
