package issue_1_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"reservation-backend/internal/api/http/handler/customer"
	"reservation-backend/internal/api/http/middleware"
	"reservation-backend/internal/util/httpresponse"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TS-1 — the shelf answers
// Given the binary running with no database at all
// When a client calls each of the twenty-three routes in turn with a valid session
// Then every one returns 2xx (or 302/204), every response matches its Contract shape,
// every response carries X-Stub: true and a request id, and no route touches a database.
func TestTS1_TheShelfAnswers(t *testing.T) {
	app := createTestApp()

	type routeTest struct {
		name         string
		method       string
		path         string
		role         string // "public", "customer", "staff", "staff_admin"
		body         string
		expectedCode int
		expectedKeys []string
	}

	routes := []routeTest{
		// Customer Routes (8)
		{
			name:         "Customer_Shop",
			method:       "GET",
			path:         "/api/v1/shop",
			role:         "public",
			expectedCode: 200,
			expectedKeys: []string{"name", "logo_url", "locale", "deposit_required", "rate_satang"},
		},
		{
			name:         "Customer_AuthLineStart",
			method:       "GET",
			path:         "/api/v1/auth/line/start",
			role:         "public",
			expectedCode: 302,
		},
		{
			name:         "Customer_AuthLineCallback",
			method:       "GET",
			path:         "/api/v1/auth/line/callback?code=mock_code",
			role:         "public",
			expectedCode: 302,
		},
		{
			name:         "Customer_Availability",
			method:       "GET",
			path:         "/api/v1/availability?date=2026-11-01",
			role:         "public",
			expectedCode: 200,
			expectedKeys: []string{"operating_day", "hours"},
		},
		{
			name:         "Customer_CreateReservation",
			method:       "POST",
			path:         "/api/v1/reservations",
			role:         "customer",
			body:         `{"starts_at":"2026-11-01T18:00:00+07:00","ends_at":"2026-11-01T19:00:00+07:00","terms_agreed":true,"privacy_agreed":true}`,
			expectedCode: 200,
			expectedKeys: []string{"id", "starts_at", "ends_at", "rate_satang", "total_satang"},
		},
		{
			name:         "Customer_ListReservations",
			method:       "GET",
			path:         "/api/v1/reservations",
			role:         "customer",
			expectedCode: 200,
			expectedKeys: []string{"bookings"},
		},
		{
			name:         "Customer_GetReservation",
			method:       "GET",
			path:         "/api/v1/reservations/res_pilot_01",
			role:         "customer",
			expectedCode: 200,
			expectedKeys: []string{"id", "starts_at", "ends_at", "rate_satang", "total_satang", "status"},
		},
		{
			name:         "Customer_CancelReservation",
			method:       "POST",
			path:         "/api/v1/reservations/res_pilot_01/cancel",
			role:         "customer",
			expectedCode: 200,
			expectedKeys: []string{"id", "starts_at", "ends_at", "rate_satang", "total_satang", "status"},
		},

		// Staff Routes (9)
		{
			name:         "Staff_AuthStart",
			method:       "GET",
			path:         "/api/v1/auth/staff/start",
			role:         "public",
			expectedCode: 302,
		},
		{
			name:         "Staff_AuthCallback",
			method:       "GET",
			path:         "/api/v1/auth/staff/callback?code=mock_code",
			role:         "public",
			expectedCode: 302,
		},
		{
			name:         "Staff_DeleteSession",
			method:       "DELETE",
			path:         "/api/v1/staff/session",
			role:         "public",
			expectedCode: 204,
		},
		{
			name:         "Staff_GetBookings",
			method:       "GET",
			path:         "/api/v1/staff/bookings?date=2026-11-01",
			role:         "staff",
			expectedCode: 200,
			expectedKeys: []string{"operating_day", "bookings"},
		},
		{
			name:         "Staff_GetBookingDetail",
			method:       "GET",
			path:         "/api/v1/staff/bookings/res_staff_01",
			role:         "staff",
			expectedCode: 200,
			expectedKeys: []string{"id", "starts_at", "ends_at", "customer_name", "phone", "state", "checked_in_at", "checked_out_at", "cancelled_at", "cancel_reason", "messages"},
		},
		{
			name:         "Staff_CreateBooking",
			method:       "POST",
			path:         "/api/v1/staff/bookings",
			role:         "staff",
			body:         `{"customer_name":"สมชาย ใจดี","phone":"000-000-0000","starts_at":"2026-11-01T18:00:00+07:00","ends_at":"2026-11-01T19:00:00+07:00"}`,
			expectedCode: 200,
			expectedKeys: []string{"id", "starts_at", "ends_at", "customer_name", "phone", "state", "checked_in_at", "checked_out_at", "cancelled_at", "cancel_reason"},
		},
		{
			name:         "Staff_CheckIn",
			method:       "POST",
			path:         "/api/v1/staff/bookings/res_staff_01/check-in",
			role:         "staff",
			expectedCode: 200,
			expectedKeys: []string{"id", "starts_at", "ends_at", "customer_name", "phone", "state", "checked_in_at", "checked_out_at", "cancelled_at", "cancel_reason"},
		},
		{
			name:         "Staff_CloseSession",
			method:       "POST",
			path:         "/api/v1/staff/bookings/res_staff_01/close",
			role:         "staff",
			expectedCode: 200,
			expectedKeys: []string{"hours_used"},
		},
		{
			name:         "Staff_CancelBooking",
			method:       "POST",
			path:         "/api/v1/staff/bookings/res_staff_01/cancel",
			role:         "staff",
			body:         `{"reason":"Customer cancelled"}`,
			expectedCode: 200,
			expectedKeys: []string{"id", "starts_at", "ends_at", "customer_name", "phone", "state", "checked_in_at", "checked_out_at", "cancelled_at", "cancel_reason"},
		},

		// Staff-Admin Routes (6)
		{
			name:         "Admin_ListClosures",
			method:       "GET",
			path:         "/api/v1/staff/closures",
			role:         "staff_admin",
			expectedCode: 200,
			expectedKeys: []string{"closures"},
		},
		{
			name:         "Admin_CreateClosure",
			method:       "POST",
			path:         "/api/v1/staff/closures",
			role:         "staff_admin",
			body:         `{"during_from":"2026-11-06T13:00:00+07:00","during_to":"2026-11-06T15:00:00+07:00","reason":"Maintenance"}`,
			expectedCode: 200,
			expectedKeys: []string{"id", "during_from", "during_to", "reason", "created_at"},
		},
		{
			name:         "Admin_DeleteClosure",
			method:       "DELETE",
			path:         "/api/v1/staff/closures/cls_01",
			role:         "staff_admin",
			expectedCode: 204,
		},
		{
			name:         "Admin_ListPeople",
			method:       "GET",
			path:         "/api/v1/staff/people",
			role:         "staff_admin",
			expectedCode: 200,
			expectedKeys: []string{"people"},
		},
		{
			name:         "Admin_CreatePerson",
			method:       "POST",
			path:         "/api/v1/staff/people",
			role:         "staff_admin",
			body:         `{"email":"newbie@roleplay-ari.example.com","role":"staff"}`,
			expectedCode: 200,
			expectedKeys: []string{"id", "email", "role", "in_service"},
		},
		{
			name:         "Admin_UpdatePerson",
			method:       "PATCH",
			path:         "/api/v1/staff/people/usr_01",
			role:         "staff_admin",
			body:         `{"in_service":false}`,
			expectedCode: 200,
			expectedKeys: []string{"id", "email", "role", "in_service"},
		},
	}

	assert.Equal(t, 23, len(routes), "Must test exactly twenty-three Phase 1 Shelf routes")

	for _, rt := range routes {
		t.Run(rt.name, func(t *testing.T) {
			var bodyReader io.Reader
			if rt.body != "" {
				bodyReader = strings.NewReader(rt.body)
			}

			var req *http.Request
			switch rt.role {
			case "customer":
				req = newCustomerRequest(rt.method, rt.path, bodyReader)
			case "staff":
				req = newStaffRequest(rt.method, rt.path, bodyReader)
			case "staff_admin":
				req = newStaffAdminRequest(rt.method, rt.path, bodyReader)
			default:
				req = httptest.NewRequest(rt.method, rt.path, bodyReader)
				if bodyReader != nil {
					req.Header.Set("Content-Type", "application/json")
				}
			}

			resp, err := app.Test(req, -1)
			require.NoError(t, err)

			// 1. Status Code
			assert.Equal(t, rt.expectedCode, resp.StatusCode, "Expected HTTP %d for %s %s", rt.expectedCode, rt.method, rt.path)

			// 2. X-Stub: true Header Guard
			assert.Equal(t, "true", resp.Header.Get("X-Stub"), "Must carry X-Stub: true header")

			// 3. X-Request-Id Header
			reqID := resp.Header.Get(middleware.HeaderRequestID)
			assert.NotEmpty(t, reqID, "Must carry X-Request-Id header")

			// 4. Validate exact Contract keys if JSON payload expected
			if len(rt.expectedKeys) > 0 {
				bodyStr := readResponseBody(t, resp)
				m := parseJSONMap(t, bodyStr)
				assertExactKeys(t, m, rt.expectedKeys)
			}
		})
	}
}

// 404 Fallback: Unregistered path under /api/v1 returns JSON error envelope
func TestRouting_404FallbackReturnsEnvelope(t *testing.T) {
	app := createTestApp()

	req := httptest.NewRequest("GET", "/api/v1/nonexistent", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)

	assert.Equal(t, 404, resp.StatusCode)
	assert.True(t, strings.HasPrefix(resp.Header.Get("Content-Type"), "application/json"))

	var errEnv httpresponse.ErrorResponse
	body, _ := io.ReadAll(resp.Body)
	err = json.Unmarshal(body, &errEnv)
	require.NoError(t, err)
	assert.Equal(t, "NOT_FOUND", errEnv.Error.Code)
}

// 405 Method Not Allowed: POST to a route registered only for GET returns 405 with envelope
func TestRouting_MethodNotAllowedReturns405(t *testing.T) {
	app := createTestApp()

	req := httptest.NewRequest("POST", "/api/v1/shop", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)

	assert.Equal(t, 405, resp.StatusCode)
	var errEnv httpresponse.ErrorResponse
	body, _ := io.ReadAll(resp.Body)
	_ = json.Unmarshal(body, &errEnv)
	assert.Equal(t, "METHOD_NOT_ALLOWED", errEnv.Error.Code)
}

// Rejection of shop identifier in any path, query, or body
func TestRouting_RefusesShopIdentifier(t *testing.T) {
	app := createTestApp()

	// Query
	req1 := httptest.NewRequest("GET", "/api/v1/shop?shop_id=shop_123", nil)
	resp1, err := app.Test(req1, -1)
	require.NoError(t, err)
	assert.Equal(t, 400, resp1.StatusCode)

	// Body
	req2 := httptest.NewRequest("POST", "/api/v1/reservations", strings.NewReader(`{"shop_id":"shop_123"}`))
	req2.Header.Set("Content-Type", "application/json")
	resp2, err := app.Test(req2, -1)
	require.NoError(t, err)
	assert.Equal(t, 400, resp2.StatusCode)
}

// GET /availability returns only whole hours between opens_at and closes_at
func TestAvailability_WholeHoursBetweenOpensAndClosesAt(t *testing.T) {
	app := createTestApp()

	req := httptest.NewRequest("GET", "/api/v1/availability?date=2026-11-01", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)

	bodyStr := readResponseBody(t, resp)
	m := parseJSONMap(t, bodyStr)

	opDay := m["operating_day"].(map[string]interface{})
	opensAtStr := opDay["opens_at"].(string)
	closesAtStr := opDay["closes_at"].(string)

	assertTimestampHasOffset(t, opensAtStr)
	assertTimestampHasOffset(t, closesAtStr)

	hours := m["hours"].([]interface{})
	require.Equal(t, 6, len(hours))

	for i, h := range hours {
		hMap := h.(map[string]interface{})
		startsAt := hMap["starts_at"].(string)
		endsAt := hMap["ends_at"].(string)

		assertTimestampHasOffset(t, startsAt)
		assertTimestampHasOffset(t, endsAt)

		st, _ := time.Parse(time.RFC3339, startsAt)
		et, _ := time.Parse(time.RFC3339, endsAt)
		assert.Equal(t, time.Hour, et.Sub(st), "Each slot in hours must be exactly one whole hour")

		if i == 0 {
			assert.Equal(t, opensAtStr, startsAt, "First slot must start at opens_at")
		}
		if i == len(hours)-1 {
			assert.Equal(t, closesAtStr, endsAt, "Last slot must end at closes_at")
		}
	}
}

// Response conventions: encoder refuses float for monetary amounts
func TestResponseEncoder_RefusesFloatForAmounts(t *testing.T) {
	encoder := httpresponse.NewResponseEncoder()

	type validAmount struct {
		RateSatang int `json:"rate_satang"`
	}
	err := encoder.Validate(validAmount{RateSatang: 35000})
	assert.NoError(t, err, "Integer satang must be accepted")

	type floatAmount struct {
		RateSatang float64 `json:"rate_satang"`
	}
	errFloat := encoder.Validate(floatAmount{RateSatang: 350.50})
	assert.Error(t, errFloat, "Float value for amount must be rejected")
	assert.Contains(t, errFloat.Error(), "must be integer Satang")
}

// Fixtures are obviously invented and non-dialable
func TestFixtures_ObviouslyInvented(t *testing.T) {
	require.Len(t, customer.SeededCustomers, 2)
	assert.Equal(t, "สมชาย ใจดี", customer.SeededCustomers[0].Name)
	assert.Equal(t, "000-000-0000", customer.SeededCustomers[0].Phone)
	assert.Equal(t, "สมหญิง รักเรียน", customer.SeededCustomers[1].Name)
	assert.Equal(t, "000-000-0001", customer.SeededCustomers[1].Phone)

	for _, c := range customer.SeededCustomers {
		assert.True(t, strings.HasPrefix(c.Phone, "000-"), "Phone must be visibly non-dialable")
	}
}
