package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"reservation-backend/internal/config"
	"reservation-backend/internal/database"
	"reservation-backend/internal/database/migration"
	"reservation-backend/internal/handler"
	"reservation-backend/internal/repository"
	"reservation-backend/internal/usecase"

	"github.com/gofiber/fiber/v2"
)

func main() {
	startTime := time.Now()

	// 1. Load Configurations
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// 2. Initialize Database (GORM)
	db, err := database.NewDatabase(cfg)
	if err != nil {
		log.Fatalf("Database connection failed: %v", err)
	}

	// Run version-controlled migrations
	if cfg.Database.AutoMigrate {
		log.Println("[Migration] Checking and running pending database migrations...")
		if err := migration.Up(db); err != nil {
			log.Fatalf("Database migration failed: %v", err)
		}
	}


	// 3. Initialize Dependency Injection (Clean Architecture)
	healthRepo := repository.NewHealthRepository(db)
	healthUseCase := usecase.NewHealthUseCase(healthRepo, cfg, startTime)
	healthHandler := handler.NewHealthHandler(healthUseCase)

	// 4. Initialize Fiber App
	app := fiber.New(fiber.Config{
		AppName:      cfg.App.Name,
		ServerHeader: "Fiber",
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(fiber.Map{
				"success": false,
				"error":   err.Error(),
			})
		},
	})

	// 5. Setup Routes & Middlewares
	handler.SetupRoutes(&handler.RouterConfig{
		App:           app,
		Config:        cfg,
		HealthHandler: healthHandler,
	})

	// 6. Start Server with Graceful Shutdown
	addr := ":" + cfg.App.Port

	// Channel to listen for OS signals
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	go func() {
		log.Printf("🚀 %s started on port %s [%s environment]", cfg.App.Name, cfg.App.Port, cfg.App.Env)
		log.Printf("📍 Health check: http://localhost:%s/health", cfg.App.Port)
		if err := app.Listen(addr); err != nil {
			log.Printf("Server shut down: %v", err)
		}
	}()

	// Block until signal is received
	<-quit
	log.Println("Shutting down server gracefully...")

	shutdownTimeout := 5 * time.Second
	if err := app.ShutdownWithTimeout(shutdownTimeout); err != nil {
		log.Printf("Error during server shutdown: %v", err)
	}

	sqlDB, err := db.DB()
	if err == nil {
		_ = sqlDB.Close()
	}

	log.Println("Server gracefully stopped.")
}
