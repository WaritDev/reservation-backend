package test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"reservation-backend/internal/config"
	"reservation-backend/internal/server"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSwaggerUI_Endpoints(t *testing.T) {
	cfg := &config.Config{
		App: config.AppConfig{
			Name:    "test-reservation",
			Port:    "8081",
			Env:     "test",
			Version: "1.0.0",
		},
		Database: config.DatabaseConfig{
			Host: "invalid-host-to-simulate-no-db",
			Port: "5432",
		},
	}
	deps := server.BuildDependencies(cfg, time.Now())
	srv := server.NewServer(deps)
	app := srv.App

	// 1. /swagger redirects to /swagger/index.html
	reqRedirect := httptest.NewRequest(http.MethodGet, "/swagger", nil)
	respRedirect, err := app.Test(reqRedirect, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusMovedPermanently, respRedirect.StatusCode)
	assert.Equal(t, "/swagger/index.html", respRedirect.Header.Get("Location"))

	// 2. /swagger/index.html serves Swagger UI
	reqUI := httptest.NewRequest(http.MethodGet, "/swagger/index.html", nil)
	respUI, err := app.Test(reqUI, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, respUI.StatusCode)
	assert.True(t, strings.Contains(respUI.Header.Get("Content-Type"), "text/html"))

	// 3. /docs/swagger.json and /docs/swagger.yaml are accessible
	reqJSON := httptest.NewRequest(http.MethodGet, "/docs/swagger.json", nil)
	respJSON, err := app.Test(reqJSON, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, respJSON.StatusCode)

	reqYAML := httptest.NewRequest(http.MethodGet, "/docs/swagger.yaml", nil)
	respYAML, err := app.Test(reqYAML, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, respYAML.StatusCode)
}
