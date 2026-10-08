package healthcheck

import (
	"reservation-backend/internal/usecase/healthcheck"

	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	useCase healthcheck.UseCase
}

func NewHandler(useCase healthcheck.UseCase) *Handler {
	return &Handler{useCase: useCase}
}

// Check godoc
// @Summary      System Health Check
// @Description  Get health status of API service and database connectivity
// @Tags         System
// @Produce      json
// @Success      200  {object}  map[string]interface{}
// @Failure      503  {object}  map[string]interface{}
// @Router       /health [get]
func (h *Handler) Check(c *fiber.Ctx) error {
	status, err := h.useCase.Check(c.UserContext())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": err.Error(),
		})
	}

	statusCode := fiber.StatusOK
	if status.Status == "degraded" {
		statusCode = fiber.StatusServiceUnavailable
	}

	return c.Status(statusCode).JSON(status)
}
