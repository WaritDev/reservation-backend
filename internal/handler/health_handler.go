package handler

import (
	"net/http"

	"reservation-backend/internal/domain"
	"reservation-backend/pkg/response"

	"github.com/gofiber/fiber/v2"
)

type HealthHandler struct {
	healthUseCase domain.HealthUseCase
}

// NewHealthHandler creates a new instance of HealthHandler
func NewHealthHandler(u domain.HealthUseCase) *HealthHandler {
	return &HealthHandler{healthUseCase: u}
}

// Check handles GET /health requests
func (h *HealthHandler) Check(c *fiber.Ctx) error {
	ctx := c.UserContext()
	health, err := h.healthUseCase.Check(ctx)
	if err != nil {
		return response.Error(c, http.StatusInternalServerError, "Failed to check system health", err.Error())
	}

	statusCode := http.StatusOK
	if health.Status == "degraded" {
		statusCode = http.StatusServiceUnavailable
	}

	return response.Success(c, statusCode, "System health status retrieved successfully", health)
}
