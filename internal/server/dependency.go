package server

import (
	"database/sql"
	"log"
	"time"

	"reservation-backend/internal/api/http/handler/admin"
	"reservation-backend/internal/api/http/handler/customer"
	"reservation-backend/internal/api/http/handler/healthcheck"
	"reservation-backend/internal/api/http/handler/staff"
	"reservation-backend/internal/api/http/route"
	"reservation-backend/internal/config"
	"reservation-backend/internal/domain/repository"
	infraDB "reservation-backend/internal/infra/db"
	healthRepo "reservation-backend/internal/infra/db/repository/healthcheck"
	resRepo "reservation-backend/internal/infra/db/repository/reservation"
	healthUC "reservation-backend/internal/usecase/healthcheck"
)

// Dependencies holds initialized app dependencies
type Dependencies struct {
	Config          *config.Config
	DB              *sql.DB
	ReservationRepo repository.ReservationRepository
	Handlers        *route.Handlers
}

// BuildDependencies creates and wires all application dependencies
func BuildDependencies(cfg *config.Config, startTime time.Time) *Dependencies {
	// 1. Initialize PostgreSQL Connection (graceful offline fallback)
	db, err := infraDB.NewConnection(cfg)
	if err != nil {
		log.Printf("Notice: Database offline (%v). Running in standalone Phase 1 shelf mode.", err)
		db = nil
	}

	// 2. Repositories
	hRepo := healthRepo.NewHealthRepository(db)
	resRepository := resRepo.NewReservationRepository(db)

	// 3. Use Cases
	hUseCase := healthUC.New(hRepo, cfg, startTime)

	// 4. Handlers
	handlers := &route.Handlers{
		Config:   cfg,
		Health:   healthcheck.NewHandler(hUseCase),
		Customer: customer.NewHandler(),
		Staff:    staff.NewHandler(),
		Admin:    admin.NewHandler(),
	}

	return &Dependencies{
		Config:          cfg,
		DB:              db,
		ReservationRepo: resRepository,
		Handlers:        handlers,
	}
}
