package issue_1_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"
	"time"

	"reservation-backend/internal/api/http/middleware"
	"reservation-backend/internal/config"
	"reservation-backend/internal/server"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// createTestApp initializes the application in Standalone Shelf Mode (no database configured)
func createTestApp() *fiber.App {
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
	return srv.App
}

// readResponseBody reads response body as string
func readResponseBody(t *testing.T, resp *http.Response) string {
	t.Helper()
	bodyBytes, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return string(bodyBytes)
}

// parseJSONMap parses response body as map[string]interface{}
func parseJSONMap(t *testing.T, bodyStr string) map[string]interface{} {
	t.Helper()
	var m map[string]interface{}
	err := json.Unmarshal([]byte(bodyStr), &m)
	require.NoError(t, err, "Response body must be valid JSON: %s", bodyStr)
	return m
}

// assertExactKeys verifies that actual map contains exactly the expected keys (no extra, no missing)
func assertExactKeys(t *testing.T, actual map[string]interface{}, expected []string) {
	t.Helper()
	actualKeys := make([]string, 0, len(actual))
	for k := range actual {
		actualKeys = append(actualKeys, k)
	}
	sort.Strings(actualKeys)
	sortedExpected := make([]string, len(expected))
	copy(sortedExpected, expected)
	sort.Strings(sortedExpected)

	assert.Equal(t, sortedExpected, actualKeys, "Keys must match Contract shape exactly: no extra fields and no missing fields")
}

// assertTimestampHasOffset verifies that timestamp is RFC 3339 and carries a timezone offset
func assertTimestampHasOffset(t *testing.T, tsStr string) {
	t.Helper()
	parsed, err := time.Parse(time.RFC3339, tsStr)
	require.NoError(t, err, "Must be valid RFC 3339 timestamp: %s", tsStr)
	assert.True(t, strings.Contains(tsStr, "+") || strings.Contains(tsStr, "-") || strings.HasSuffix(tsStr, "Z"),
		"Timestamp must explicitly carry an offset: %s", tsStr)
	_, offset := parsed.Zone()
	assert.Equal(t, 7*3600, offset, "Timezone offset must be Asia/Bangkok (+07:00): %s", tsStr)
}

// forbiddenCustomerTerms contains internal state and spec terms that must never appear in customer responses (FR-41)
var forbiddenCustomerTerms = []string{
	"locked",
	"confirmed",
	"complete",
	"expires_at",
	"state",
	"FR-",
	"R-0",
}

// assertNoForbiddenTerms checks that none of the forbidden terms appear in the text
func assertNoForbiddenCustomerTerms(t *testing.T, text string) {
	t.Helper()
	lowerText := strings.ToLower(text)
	for _, term := range forbiddenCustomerTerms {
		assert.False(t, strings.Contains(lowerText, strings.ToLower(term)),
			"Forbidden internal state/spec term %q found in customer response: %s", term, text)
	}
}

// newCustomerRequest creates an authenticated customer HTTP request
func newCustomerRequest(method, path string, body io.Reader) *http.Request {
	req := httptest.NewRequest(method, path, body)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.AddCookie(&http.Cookie{
		Name:  middleware.CustomerCookieName,
		Value: "cust_session_token_somchai",
	})
	return req
}

// newStaffRequest creates an authenticated staff HTTP request
func newStaffRequest(method, path string, body io.Reader) *http.Request {
	req := httptest.NewRequest(method, path, body)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.AddCookie(&http.Cookie{
		Name:  middleware.StaffCookieName,
		Value: "staff_token_somchai",
	})
	return req
}

// newStaffAdminRequest creates an authenticated staff_admin HTTP request
func newStaffAdminRequest(method, path string, body io.Reader) *http.Request {
	req := httptest.NewRequest(method, path, body)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.AddCookie(&http.Cookie{
		Name:  middleware.StaffCookieName,
		Value: "staff_admin_token_alice",
	})
	return req
}
