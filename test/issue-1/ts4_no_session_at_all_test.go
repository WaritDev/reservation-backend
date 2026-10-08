package issue_1_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"reservation-backend/internal/api/http/middleware"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TS-4 — no session at all
// Given a client with no cookie
// When it calls POST /reservations with a well-formed body
// Then the response is 401 with the envelope and nothing is created
func TestTS4_NoSessionAtAll(t *testing.T) {
	app := createTestApp()

	// 1. Unauthenticated POST /api/v1/reservations -> 401 Unauthorized
	payload := `{"starts_at":"2026-11-01T18:00:00+07:00","ends_at":"2026-11-01T19:00:00+07:00","terms_agreed":true,"privacy_agreed":true}`
	req := httptest.NewRequest("POST", "/api/v1/reservations", strings.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	require.NoError(t, err)

	assert.Equal(t, 401, resp.StatusCode, "Expected 401 Unauthorized for request with no session cookie")

	bodyStr := readResponseBody(t, resp)
	errMap := parseJSONMap(t, bodyStr)
	assertExactKeys(t, errMap, []string{"error"})

	errDetail, ok := errMap["error"].(map[string]interface{})
	require.True(t, ok)
	assert.Equal(t, "UNAUTHORIZED", errDetail["code"])
	assert.NotEmpty(t, errDetail["message"])

	// 2. Unauthenticated Staff route -> 401 Unauthorized
	reqStaff := httptest.NewRequest("GET", "/api/v1/staff/bookings", nil)
	respStaff, err := app.Test(reqStaff, -1)
	require.NoError(t, err)
	assert.Equal(t, 401, respStaff.StatusCode)

	// 3. DELETE /staff/session clears session cookie and returns 204
	reqLogout := httptest.NewRequest("DELETE", "/api/v1/staff/session", nil)
	reqLogout.AddCookie(&http.Cookie{
		Name:  middleware.StaffCookieName,
		Value: "mock_session_to_clear",
	})
	respLogout, err := app.Test(reqLogout, -1)
	require.NoError(t, err)
	assert.Equal(t, 204, respLogout.StatusCode)

	setCookie := respLogout.Header.Get("Set-Cookie")
	assert.NotEmpty(t, setCookie)
	assert.Contains(t, setCookie, middleware.StaffCookieName)
	assert.Contains(t, setCookie, "staff_session=")
}

// Rate Limiting: Burst of requests to POST /reservations from one source is rate limited with 429
func TestRateLimiter_BurstReturns429WithRetryAfter(t *testing.T) {
	app := createTestApp()

	limit := 3
	var lastRespStatusCode int
	var retryAfterHeader string

	for i := 0; i < limit+2; i++ {
		req := httptest.NewRequest("POST", "/api/v1/reservations", strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		// Same remote IP address simulates single source
		req.RemoteAddr = "192.0.2.1:12345"

		resp, err := app.Test(req, -1)
		require.NoError(t, err)
		lastRespStatusCode = resp.StatusCode
		retryAfterHeader = resp.Header.Get("Retry-After")
	}

	assert.Equal(t, 429, lastRespStatusCode, "Burst of requests from one source must trigger 429 Too Many Requests")
	assert.NotEmpty(t, retryAfterHeader, "429 response must provide Retry-After header")
}
