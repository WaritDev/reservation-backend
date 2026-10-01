package handler_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"reservation-backend/internal/config"
	"reservation-backend/internal/domain"
	"reservation-backend/internal/handler"
	"reservation-backend/internal/usecase"
	"reservation-backend/pkg/response"

	"github.com/gofiber/fiber/v2"
)

// MockHealthRepository mocks domain.HealthRepository
type mockHealthRepository struct {
	pingErr error
}

func (m *mockHealthRepository) Ping(ctx context.Context) error {
	return m.pingErr
}

func TestHealthHandler_Check(t *testing.T) {
	cfg := &config.Config{
		App: config.AppConfig{
			Name:    "reservation-backend",
			Port:    "3000",
			Env:     "test",
			Version: "1.0.0",
		},
		Database: config.DatabaseConfig{
			Driver: "sqlite",
		},
	}

	t.Run("returns 200 and healthy status when DB ping succeeds", func(t *testing.T) {
		mockRepo := &mockHealthRepository{pingErr: nil}
		uc := usecase.NewHealthUseCase(mockRepo, cfg, time.Now())
		h := handler.NewHealthHandler(uc)

		app := fiber.New()
		app.Get("/health", h.Check)

		req := httptest.NewRequest(http.MethodGet, "/health", nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("unexpected error making test request: %v", err)
		}

		if resp.StatusCode != http.StatusOK {
			t.Errorf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
		}

		var body response.StandardResponse
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
			t.Fatalf("failed to decode response: %v", err)
		}

		if !body.Success {
			t.Errorf("expected success to be true, got false")
		}
	})

	t.Run("returns 503 and degraded status when DB ping fails", func(t *testing.T) {
		mockRepo := &mockHealthRepository{pingErr: errors.New("db down")}
		uc := usecase.NewHealthUseCase(mockRepo, cfg, time.Now())
		h := handler.NewHealthHandler(uc)

		app := fiber.New()
		app.Get("/health", h.Check)

		req := httptest.NewRequest(http.MethodGet, "/health", nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("unexpected error making test request: %v", err)
		}

		if resp.StatusCode != http.StatusServiceUnavailable {
			t.Errorf("expected status %d, got %d", http.StatusServiceUnavailable, resp.StatusCode)
		}

		var body response.StandardResponse
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
			t.Fatalf("failed to decode response: %v", err)
		}

		dataBytes, _ := json.Marshal(body.Data)
		var health domain.HealthStatus
		_ = json.Unmarshal(dataBytes, &health)

		if health.Status != "degraded" {
			t.Errorf("expected status to be 'degraded', got '%s'", health.Status)
		}
		if health.Database.Status != domain.StatusDown {
			t.Errorf("expected database status to be 'DOWN', got '%s'", health.Database.Status)
		}
	})
}

