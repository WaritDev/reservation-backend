package server

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"reservation-backend/internal/api/http/route"
	"reservation-backend/internal/display"
	"reservation-backend/internal/util/httpresponse"

	"github.com/gofiber/fiber/v2"
)

// Server wraps the Fiber application instance and server lifecycle
type Server struct {
	App  *fiber.App
	Deps *Dependencies
}

// NewServer initializes a configured Fiber server instance
func NewServer(deps *Dependencies) *Server {
	app := fiber.New(fiber.Config{
		AppName:               deps.Config.App.Name,
		ServerHeader:          "Reservation-Engine",
		DisableStartupMessage: true, // Silence redundant Fiber banner
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return httpresponse.SendError(c, code, "", err.Error())
		},
	})

	// Server middlewares
	ConfigureServerMiddleware(app)

	// Mount all routes
	route.SetupRoutes(app, deps.Handlers)

	return &Server{
		App:  app,
		Deps: deps,
	}
}

// Start runs the HTTP server and blocks until an interrupt signal is received
func (s *Server) Start() error {
	cfg := s.Deps.Config

	// Display banner
	display.PrintBanner(s.App, cfg, s.Deps.DB)

	addr := ":" + cfg.App.Port

	// Channel for OS signals
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM, syscall.SIGINT)

	// Run Fiber server in a separate goroutine
	serverErr := make(chan error, 1)
	go func() {
		if err := s.App.Listen(addr); err != nil {
			serverErr <- err
		}
	}()

	select {
	case err := <-serverErr:
		return fmt.Errorf("server error: %w", err)
	case sig := <-quit:
		log.Printf("\n[Shutdown] Received signal: %s. Initiating graceful shutdown...", sig)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := s.App.ShutdownWithContext(ctx); err != nil {
			log.Printf("[Shutdown] Server forced to shutdown: %v", err)
			return err
		}

		if s.Deps.DB != nil {
			log.Println("[Database] Closing connection pool...")
			_ = s.Deps.DB.Close()
		}

		log.Println("[Shutdown] Server gracefully stopped.")
		return nil
	}
}
