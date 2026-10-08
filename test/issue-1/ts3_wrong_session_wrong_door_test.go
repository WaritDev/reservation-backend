package issue_1_test

import (
	"net/http/httptest"
	"strings"
	"testing"

	"reservation-backend/internal/api/http/middleware"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TS-3 — wrong session, wrong door
// Given a signed-in customer
// When they call GET /staff/bookings?date= with their customer session
// Then the response is 403 with the envelope, the body names no table and no field, and the response carries the request id
func TestTS3_WrongSessionWrongDoor(t *testing.T) {
	app := createTestApp()

	// 1. Customer session calling Staff route
	req := newCustomerRequest("GET", "/api/v1/staff/bookings?date=2026-11-01", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)

	assert.Equal(t, 403, resp.StatusCode, "Customer calling staff route must return 403 Forbidden")
	assert.NotEmpty(t, resp.Header.Get(middleware.HeaderRequestID), "Must carry X-Request-Id header")

	bodyStr := readResponseBody(t, resp)
	errMap := parseJSONMap(t, bodyStr)
	assertExactKeys(t, errMap, []string{"error"})

	errDetail, ok := errMap["error"].(map[string]interface{})
	require.True(t, ok)
	assert.Equal(t, "FORBIDDEN", errDetail["code"])
	assert.NotEmpty(t, errDetail["message"])

	// Must name no table, no field, and no internal database detail
	lowerBody := strings.ToLower(bodyStr)
	assert.False(t, strings.Contains(lowerBody, "table"), "Body must not name any table")
	assert.False(t, strings.Contains(lowerBody, "column"), "Body must not name any column")
	assert.False(t, strings.Contains(lowerBody, "select"), "Body must not contain SQL fragments")
	assert.False(t, strings.Contains(lowerBody, "shop_id"), "Body must not name shop_id")

	// 2. Staff session calling Customer route
	staffReq := newStaffRequest("GET", "/api/v1/reservations", nil)
	staffResp, err := app.Test(staffReq, -1)
	require.NoError(t, err)

	assert.Equal(t, 403, staffResp.StatusCode, "Staff session calling customer route must return 403, not 401")
	staffBodyStr := readResponseBody(t, staffResp)
	staffErrMap := parseJSONMap(t, staffBodyStr)
	assertExactKeys(t, staffErrMap, []string{"error"})

	staffErrDetail := staffErrMap["error"].(map[string]interface{})
	assert.Equal(t, "FORBIDDEN", staffErrDetail["code"])

	// 3. Customer session calling Staff-Admin route
	adminReq := newCustomerRequest("GET", "/api/v1/staff/closures", nil)
	adminResp, err := app.Test(adminReq, -1)
	require.NoError(t, err)

	assert.Equal(t, 403, adminResp.StatusCode, "Customer calling staff-admin route must return 403 Forbidden")

	// 4. GET /auth/staff/callback for a Google address absent from allow-list returns 403
	unallowedReq := httptest.NewRequest("GET", "/api/v1/auth/staff/callback?email=unauthorized@gmail.com", nil)
	unallowedResp, err := app.Test(unallowedReq, -1)
	require.NoError(t, err)
	assert.Equal(t, 403, unallowedResp.StatusCode)
	unallowedBodyStr := readResponseBody(t, unallowedResp)
	unallowedErrMap := parseJSONMap(t, unallowedBodyStr)
	assertExactKeys(t, unallowedErrMap, []string{"error"})
}
