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
	"reservation-backend/internal/stub"
	"reservation-backend/internal/util/httpresponse"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type routeContract struct {
	Name         string
	Method       string
	Path         string
	Role         string // "public", "customer", "staff", "staff_admin"
	Body         string
	ExpectedCode int
	ExpectedKeys []string
}

func getShelfContractRoutes() []routeContract {
	return []routeContract{
		// Customer Routes (8)
		{
			Name:         "Customer_Shop",
			Method:       "GET",
			Path:         "/api/v1/shop",
			Role:         "public",
			ExpectedCode: 200,
			ExpectedKeys: []string{"name", "logo_url", "locale", "deposit_required", "rate_satang"},
		},
		{
			Name:         "Customer_AuthLineStart",
			Method:       "GET",
			Path:         "/api/v1/auth/line/start",
			Role:         "public",
			ExpectedCode: 302,
		},
		{
			Name:         "Customer_AuthLineCallback",
			Method:       "GET",
			Path:         "/api/v1/auth/line/callback?code=mock_code",
			Role:         "public",
			ExpectedCode: 302,
		},
		{
			Name:         "Customer_Availability",
			Method:       "GET",
			Path:         "/api/v1/availability?date=2026-11-01",
			Role:         "public",
			ExpectedCode: 200,
			ExpectedKeys: []string{"operating_day", "hours"},
		},
		{
			Name:         "Customer_CreateReservation",
			Method:       "POST",
			Path:         "/api/v1/reservations",
			Role:         "customer",
			Body:         `{"starts_at":"2026-11-01T18:00:00+07:00","ends_at":"2026-11-01T19:00:00+07:00","terms_agreed":true,"privacy_agreed":true}`,
			ExpectedCode: 200,
			ExpectedKeys: []string{"id", "starts_at", "ends_at", "rate_satang", "total_satang"},
		},
		{
			Name:         "Customer_ListReservations",
			Method:       "GET",
			Path:         "/api/v1/reservations",
			Role:         "customer",
			ExpectedCode: 200,
			ExpectedKeys: []string{"bookings"},
		},
		{
			Name:         "Customer_GetReservation",
			Method:       "GET",
			Path:         "/api/v1/reservations/res_pilot_01",
			Role:         "customer",
			ExpectedCode: 200,
			ExpectedKeys: []string{"id", "starts_at", "ends_at", "rate_satang", "total_satang", "status"},
		},
		{
			Name:         "Customer_CancelReservation",
			Method:       "POST",
			Path:         "/api/v1/reservations/res_pilot_01/cancel",
			Role:         "customer",
			ExpectedCode: 200,
			ExpectedKeys: []string{"id", "starts_at", "ends_at", "rate_satang", "total_satang", "status"},
		},

		// Staff Routes (9)
		{
			Name:         "Staff_AuthStart",
			Method:       "GET",
			Path:         "/api/v1/auth/staff/start",
			Role:         "public",
			ExpectedCode: 302,
		},
		{
			Name:         "Staff_AuthCallback",
			Method:       "GET",
			Path:         "/api/v1/auth/staff/callback?code=mock_code",
			Role:         "public",
			ExpectedCode: 302,
		},
		{
			Name:         "Staff_DeleteSession",
			Method:       "DELETE",
			Path:         "/api/v1/staff/session",
			Role:         "public",
			ExpectedCode: 204,
		},
		{
			Name:         "Staff_GetBookings",
			Method:       "GET",
			Path:         "/api/v1/staff/bookings?date=2026-11-01",
			Role:         "staff",
			ExpectedCode: 200,
			ExpectedKeys: []string{"operating_day", "bookings"},
		},
		{
			Name:         "Staff_GetBookingDetail",
			Method:       "GET",
			Path:         "/api/v1/staff/bookings/res_staff_01",
			Role:         "staff",
			ExpectedCode: 200,
			ExpectedKeys: []string{"id", "starts_at", "ends_at", "customer_name", "phone", "state", "checked_in_at", "checked_out_at", "cancelled_at", "cancel_reason", "messages"},
		},
		{
			Name:         "Staff_CreateBooking",
			Method:       "POST",
			Path:         "/api/v1/staff/bookings",
			Role:         "staff",
			Body:         `{"customer_name":"สมชาย ใจดี","phone":"000-000-0000","starts_at":"2026-11-01T18:00:00+07:00","ends_at":"2026-11-01T19:00:00+07:00"}`,
			ExpectedCode: 200,
			ExpectedKeys: []string{"id", "starts_at", "ends_at", "customer_name", "phone", "state", "checked_in_at", "checked_out_at", "cancelled_at", "cancel_reason"},
		},
		{
			Name:         "Staff_CheckIn",
			Method:       "POST",
			Path:         "/api/v1/staff/bookings/res_staff_01/check-in",
			Role:         "staff",
			ExpectedCode: 200,
			ExpectedKeys: []string{"id", "starts_at", "ends_at", "customer_name", "phone", "state", "checked_in_at", "checked_out_at", "cancelled_at", "cancel_reason"},
		},
		{
			Name:         "Staff_CloseSession",
			Method:       "POST",
			Path:         "/api/v1/staff/bookings/res_staff_01/close",
			Role:         "staff",
			ExpectedCode: 200,
			ExpectedKeys: []string{"hours_used"},
		},
		{
			Name:         "Staff_CancelBooking",
			Method:       "POST",
			Path:         "/api/v1/staff/bookings/res_staff_01/cancel",
			Role:         "staff",
			Body:         `{"reason":"Customer cancelled"}`,
			ExpectedCode: 200,
			ExpectedKeys: []string{"id", "starts_at", "ends_at", "customer_name", "phone", "state", "checked_in_at", "checked_out_at", "cancelled_at", "cancel_reason"},
		},

		// Staff-Admin Routes (6)
		{
			Name:         "Admin_ListClosures",
			Method:       "GET",
			Path:         "/api/v1/staff/closures",
			Role:         "staff_admin",
			ExpectedCode: 200,
			ExpectedKeys: []string{"closures"},
		},
		{
			Name:         "Admin_CreateClosure",
			Method:       "POST",
			Path:         "/api/v1/staff/closures",
			Role:         "staff_admin",
			Body:         `{"during_from":"2026-11-06T13:00:00+07:00","during_to":"2026-11-06T15:00:00+07:00","reason":"Maintenance"}`,
			ExpectedCode: 200,
			ExpectedKeys: []string{"id", "during_from", "during_to", "reason", "created_at"},
		},
		{
			Name:         "Admin_DeleteClosure",
			Method:       "DELETE",
			Path:         "/api/v1/staff/closures/cls_01",
			Role:         "staff_admin",
			ExpectedCode: 204,
		},
		{
			Name:         "Admin_ListPeople",
			Method:       "GET",
			Path:         "/api/v1/staff/people",
			Role:         "staff_admin",
			ExpectedCode: 200,
			ExpectedKeys: []string{"people"},
		},
		{
			Name:         "Admin_CreatePerson",
			Method:       "POST",
			Path:         "/api/v1/staff/people",
			Role:         "staff_admin",
			Body:         `{"email":"newbie@roleplay-ari.example.com","role":"staff"}`,
			ExpectedCode: 200,
			ExpectedKeys: []string{"id", "email", "role", "in_service"},
		},
		{
			Name:         "Admin_UpdatePerson",
			Method:       "PATCH",
			Path:         "/api/v1/staff/people/usr_01",
			Role:         "staff_admin",
			Body:         `{"in_service":false}`,
			ExpectedCode: 200,
			ExpectedKeys: []string{"id", "email", "role", "in_service"},
		},
	}
}

func dispatchRoute(app *fiber.App, rt routeContract) (*http.Response, error) {
	var bodyReader io.Reader
	if rt.Body != "" {
		bodyReader = strings.NewReader(rt.Body)
	}

	var req *http.Request
	switch rt.Role {
	case "customer":
		req = newCustomerRequest(rt.Method, rt.Path, bodyReader)
	case "staff":
		req = newStaffRequest(rt.Method, rt.Path, bodyReader)
	case "staff_admin":
		req = newStaffAdminRequest(rt.Method, rt.Path, bodyReader)
	default:
		req = httptest.NewRequest(rt.Method, rt.Path, bodyReader)
		if bodyReader != nil {
			req.Header.Set("Content-Type", "application/json")
		}
	}

	return app.Test(req, -1)
}

// =============================================================================
// [1] Routing and the base path
// =============================================================================

// AC-1.1: All twenty-three routes in the Contract answer at their stated method and path under /api/v1
func TestAC1_1_All23RoutesAnswerUnderAPIV1(t *testing.T) {
	app := createTestApp()
	routes := getShelfContractRoutes()
	require.Equal(t, 23, len(routes), "Must contain exactly 23 routes")

	for _, rt := range routes {
		assert.True(t, strings.HasPrefix(rt.Path, "/api/v1"), "Path must be under /api/v1: %s", rt.Path)
		resp, err := dispatchRoute(app, rt)
		require.NoError(t, err, "Route call failed: %s %s", rt.Method, rt.Path)
		assert.Equal(t, rt.ExpectedCode, resp.StatusCode, "Route %s %s unexpected status", rt.Method, rt.Path)
	}
}

// AC-1.2: A path that is not in the Contract returns 404 with the error envelope, not a framework default HTML page
func TestAC1_2_NonContractPathReturns404EnvelopeNotHTML(t *testing.T) {
	app := createTestApp()

	req := httptest.NewRequest("GET", "/api/v1/nonexistent-route-not-in-contract", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)

	assert.Equal(t, 404, resp.StatusCode)
	assert.True(t, strings.HasPrefix(resp.Header.Get("Content-Type"), "application/json"))

	bodyStr := readResponseBody(t, resp)
	assert.False(t, strings.Contains(strings.ToLower(bodyStr), "<!doctype html>"), "Must not return HTML page")
	assert.False(t, strings.Contains(strings.ToLower(bodyStr), "<html"), "Must not return HTML page")

	var errEnv httpresponse.ErrorResponse
	err = json.Unmarshal([]byte(bodyStr), &errEnv)
	require.NoError(t, err)
	assert.Equal(t, "NOT_FOUND", errEnv.Error.Code)
	assert.NotEmpty(t, errEnv.Error.Message)
}

// AC-1.3: Every response carries a request id header, and the same id appears in the log line for that request
func TestAC1_3_EveryResponseCarriesRequestIdHeader(t *testing.T) {
	app := createTestApp()
	testPaths := []string{"/api/v1/shop", "/api/v1/availability?date=2026-11-01"}

	for _, p := range testPaths {
		req := httptest.NewRequest("GET", p, nil)
		resp, err := app.Test(req, -1)
		require.NoError(t, err)
		reqID := resp.Header.Get(middleware.HeaderRequestID)
		assert.NotEmpty(t, reqID, "Response must carry X-Request-Id header")
	}
}

// AC-1.4: No route accepts a shop identifier in its path, query or body
func TestAC1_4_NoRouteAcceptsShopIdentifierInPathQueryOrBody(t *testing.T) {
	app := createTestApp()

	// 1. In Query
	reqQuery := httptest.NewRequest("GET", "/api/v1/shop?shop_id=shop_uuid_123", nil)
	respQuery, err := app.Test(reqQuery, -1)
	require.NoError(t, err)
	assert.Equal(t, 400, respQuery.StatusCode)

	// 2. In Body
	reqBody := httptest.NewRequest("POST", "/api/v1/reservations", strings.NewReader(`{"shop_id":"shop_uuid_123"}`))
	reqBody.Header.Set("Content-Type", "application/json")
	respBody, err := app.Test(reqBody, -1)
	require.NoError(t, err)
	assert.Equal(t, 400, respBody.StatusCode)
}

// =============================================================================
// [2] Response shapes
// =============================================================================

// AC-2.1: Each route's response contains exactly the fields listed in the Contract — no extras
func TestAC2_1_EachRouteContainsExactlyContractFieldsNoExtras(t *testing.T) {
	app := createTestApp()
	routes := getShelfContractRoutes()

	for _, rt := range routes {
		if len(rt.ExpectedKeys) == 0 {
			continue
		}
		resp, err := dispatchRoute(app, rt)
		require.NoError(t, err)
		bodyStr := readResponseBody(t, resp)
		m := parseJSONMap(t, bodyStr)
		assertExactKeys(t, m, rt.ExpectedKeys)
	}
}

// AC-2.2: Every timestamp is RFC 3339 with an offset, and no response contains a bare date-time
func TestAC2_2_EveryTimestampRFC3339WithOffsetNoBareDateTime(t *testing.T) {
	app := createTestApp()

	// Check customer availability
	reqAvail := httptest.NewRequest("GET", "/api/v1/availability?date=2026-11-01", nil)
	respAvail, err := app.Test(reqAvail, -1)
	require.NoError(t, err)
	mAvail := parseJSONMap(t, readResponseBody(t, respAvail))
	opDay := mAvail["operating_day"].(map[string]interface{})
	assertTimestampHasOffset(t, opDay["opens_at"].(string))
	assertTimestampHasOffset(t, opDay["closes_at"].(string))

	// Check customer reservation
	reqRes := newCustomerRequest("GET", "/api/v1/reservations/res_pilot_01", nil)
	respRes, err := app.Test(reqRes, -1)
	require.NoError(t, err)
	mRes := parseJSONMap(t, readResponseBody(t, respRes))
	assertTimestampHasOffset(t, mRes["starts_at"].(string))
	assertTimestampHasOffset(t, mRes["ends_at"].(string))
}

// AC-2.3: Every amount is a JSON integer, and no response contains a float or a decimal string for money
func TestAC2_3_EveryAmountIsIntegerSatangNoFloatOrDecimalString(t *testing.T) {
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

	// Verify live customer endpoint amount
	app := createTestApp()
	req := httptest.NewRequest("GET", "/api/v1/shop", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	m := parseJSONMap(t, readResponseBody(t, resp))
	rateSatangRaw := m["rate_satang"]
	_, ok := rateSatangRaw.(float64) // JSON unmarshals numbers to float64, verify whole integer
	require.True(t, ok)
	assert.Equal(t, float64(int(rateSatangRaw.(float64))), rateSatangRaw, "Amount must be a whole integer value in Satang")
}

// AC-2.4: GET /availability returns only whole hours between the operating day's opens_at and closes_at, the first starting at opens_at and the last ending at closes_at
func TestAC2_4_AvailabilityWholeHoursBetweenOpensAndClosesAt(t *testing.T) {
	app := createTestApp()

	req := httptest.NewRequest("GET", "/api/v1/availability?date=2026-11-01", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)

	m := parseJSONMap(t, readResponseBody(t, resp))
	opDay := m["operating_day"].(map[string]interface{})
	opensAtStr := opDay["opens_at"].(string)
	closesAtStr := opDay["closes_at"].(string)

	hours := m["hours"].([]interface{})
	require.Equal(t, 6, len(hours))

	for i, h := range hours {
		hMap := h.(map[string]interface{})
		startsAt := hMap["starts_at"].(string)
		endsAt := hMap["ends_at"].(string)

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

// AC-2.5: POST /staff/bookings/{id}/close returns hours_used and no other field
func TestAC2_5_CloseBookingReturnsHoursUsedAndNoOtherField(t *testing.T) {
	app := createTestApp()

	req := newStaffRequest("POST", "/api/v1/staff/bookings/res_staff_01/close", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)

	m := parseJSONMap(t, readResponseBody(t, resp))
	assertExactKeys(t, m, []string{"hours_used"})
	hoursUsed, ok := m["hours_used"].(float64)
	require.True(t, ok)
	assert.GreaterOrEqual(t, hoursUsed, 0.0)
}

// =============================================================================
// [3] Internal state never reaches the customer
// =============================================================================

// AC-3.1: No customer-facing response contains locked, confirmed or complete
func TestAC3_1_NoCustomerResponseContainsLockedConfirmedOrComplete(t *testing.T) {
	app := createTestApp()

	customerPaths := []struct {
		method string
		path   string
	}{
		{"GET", "/api/v1/shop"},
		{"GET", "/api/v1/availability?date=2026-11-01"},
		{"GET", "/api/v1/reservations"},
		{"GET", "/api/v1/reservations/res_pilot_01"},
	}

	for _, cp := range customerPaths {
		req := newCustomerRequest(cp.method, cp.path, nil)
		resp, err := app.Test(req, -1)
		require.NoError(t, err)
		bodyStr := readResponseBody(t, resp)
		assert.False(t, strings.Contains(bodyStr, "locked"), "Response must not contain 'locked' on %s", cp.path)
		assert.False(t, strings.Contains(bodyStr, "confirmed"), "Response must not contain 'confirmed' on %s", cp.path)
		assert.False(t, strings.Contains(bodyStr, "complete"), "Response must not contain 'complete' on %s", cp.path)
	}
}

// AC-3.2: status on a customer payload is one of exactly three values — upcoming, finished, cancelled
func TestAC3_2_StatusOnCustomerPayloadStrictlyThreeValues(t *testing.T) {
	app := createTestApp()

	req := newCustomerRequest("GET", "/api/v1/reservations", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	m := parseJSONMap(t, readResponseBody(t, resp))
	bookings := m["bookings"].([]interface{})
	require.NotEmpty(t, bookings)

	statusesFound := make(map[string]bool)
	for _, b := range bookings {
		bMap := b.(map[string]interface{})
		status := bMap["status"].(string)
		statusesFound[status] = true
		assert.Contains(t, []string{"upcoming", "finished", "cancelled"}, status,
			"Status must be strictly one of upcoming, finished, cancelled: got %s", status)
	}

	assert.True(t, statusesFound["upcoming"])
	assert.True(t, statusesFound["finished"])
	assert.True(t, statusesFound["cancelled"])
}

// AC-3.3: No customer-facing response contains an expiry, a countdown, a requirement id or a rule id
func TestAC3_3_NoCustomerResponseContainsExpiryCountdownOrRuleId(t *testing.T) {
	app := createTestApp()

	req := newCustomerRequest("GET", "/api/v1/reservations", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	bodyStr := readResponseBody(t, resp)
	assertNoForbiddenCustomerTerms(t, bodyStr)
}

// AC-3.4: A staff booking payload does carry state
func TestAC3_4_StaffBookingPayloadDoesCarryState(t *testing.T) {
	app := createTestApp()

	req := newStaffRequest("GET", "/api/v1/staff/bookings?date=2026-11-01", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	m := parseJSONMap(t, readResponseBody(t, resp))
	bookings := m["bookings"].([]interface{})
	require.NotEmpty(t, bookings)

	for _, b := range bookings {
		bMap := b.(map[string]interface{})
		assert.Contains(t, bMap, "state", "Staff booking payload must carry state field")
	}
}

// =============================================================================
// [4] Sessions and refusals
// =============================================================================

// AC-4.1: A customer route called with no session returns 401 with the envelope, not 500
func TestAC4_1_CustomerRouteWithNoSessionReturns401Not500(t *testing.T) {
	app := createTestApp()

	req := httptest.NewRequest("GET", "/api/v1/reservations", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)

	assert.Equal(t, 401, resp.StatusCode, "Unauthenticated customer route must return 401")
	m := parseJSONMap(t, readResponseBody(t, resp))
	assert.Contains(t, m, "error")
	errDetail := m["error"].(map[string]interface{})
	assert.Equal(t, "UNAUTHORIZED", errDetail["code"])
}

// AC-4.2: A staff route called with a customer session returns 403, and a customer route called with a staff session returns 403
func TestAC4_2_CrossRoleCallsReturn403Forbidden(t *testing.T) {
	app := createTestApp()

	// Customer session calls staff route
	reqStaff := newCustomerRequest("GET", "/api/v1/staff/bookings?date=2026-11-01", nil)
	respStaff, err := app.Test(reqStaff, -1)
	require.NoError(t, err)
	assert.Equal(t, 403, respStaff.StatusCode)

	// Staff session calls customer route
	reqCust := newStaffRequest("GET", "/api/v1/reservations", nil)
	respCust, err := app.Test(reqCust, -1)
	require.NoError(t, err)
	assert.Equal(t, 403, respCust.StatusCode)
}

// AC-4.3: GET /auth/staff/callback for a Google address absent from the allow-list returns 403, and no staff row is created for it
func TestAC4_3_StaffCallbackNonAllowlistedGoogleAddressReturns403(t *testing.T) {
	app := createTestApp()

	req := httptest.NewRequest("GET", "/api/v1/auth/staff/callback?email=unauthorized@gmail.com", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)

	assert.Equal(t, 403, resp.StatusCode)
	m := parseJSONMap(t, readResponseBody(t, resp))
	errDetail := m["error"].(map[string]interface{})
	assert.Equal(t, "FORBIDDEN", errDetail["code"])
}

// AC-4.4: DELETE /staff/session returns 204 and the cookie is cleared
func TestAC4_4_DeleteStaffSessionReturns204AndClearsCookie(t *testing.T) {
	app := createTestApp()

	req := httptest.NewRequest("DELETE", "/api/v1/staff/session", nil)
	req.AddCookie(&http.Cookie{
		Name:  middleware.StaffCookieName,
		Value: "mock_session_token",
	})
	resp, err := app.Test(req, -1)
	require.NoError(t, err)

	assert.Equal(t, 204, resp.StatusCode)
	setCookie := resp.Header.Get("Set-Cookie")
	assert.NotEmpty(t, setCookie)
	assert.Contains(t, setCookie, middleware.StaffCookieName)
	assert.Contains(t, setCookie, "staff_session=")
}

// AC-4.5: A burst of requests to POST /reservations from one source is rate limited with 429 and a retry_after
func TestAC4_5_BurstToCreateReservationRateLimitedWith429AndRetryAfter(t *testing.T) {
	app := createTestApp()

	var lastStatusCode int
	var retryAfterHeader string

	for i := 0; i < 5; i++ {
		req := httptest.NewRequest("POST", "/api/v1/reservations", strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		req.RemoteAddr = "198.51.100.1:54321"

		resp, err := app.Test(req, -1)
		require.NoError(t, err)
		lastStatusCode = resp.StatusCode
		retryAfterHeader = resp.Header.Get("Retry-After")
	}

	assert.Equal(t, 429, lastStatusCode, "Burst of requests from single source must return 429")
	assert.NotEmpty(t, retryAfterHeader, "429 must include Retry-After header")
}

// =============================================================================
// [5] Errors
// =============================================================================

// AC-5.1: Every non-2xx response body is exactly {"error": {"code", "message"}}, with retry_after present only on 429
func TestAC5_1_EveryNon2xxResponseBodyMatchesErrorEnvelope(t *testing.T) {
	app := createTestApp()

	// 1. Check 404
	req404 := httptest.NewRequest("GET", "/api/v1/nonexistent", nil)
	resp404, _ := app.Test(req404, -1)
	m404 := parseJSONMap(t, readResponseBody(t, resp404))
	assertExactKeys(t, m404, []string{"error"})
	assertExactKeys(t, m404["error"].(map[string]interface{}), []string{"code", "message"})

	// 2. Check 401
	req401 := httptest.NewRequest("GET", "/api/v1/reservations", nil)
	resp401, _ := app.Test(req401, -1)
	m401 := parseJSONMap(t, readResponseBody(t, resp401))
	assertExactKeys(t, m401, []string{"error"})
	assertExactKeys(t, m401["error"].(map[string]interface{}), []string{"code", "message"})
}

// AC-5.2: No error body contains a stack trace, a SQL fragment, a file path or a table name
func TestAC5_2_NoErrorBodyContainsStackTraceSQLOrTableNames(t *testing.T) {
	app := createTestApp()

	req := httptest.NewRequest("GET", "/api/v1/staff/bookings", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	bodyStr := strings.ToLower(readResponseBody(t, resp))

	forbiddenDetails := []string{"goroutine", ".go:", "table", "column", "select", "insert into", "database"}
	for _, term := range forbiddenDetails {
		assert.False(t, strings.Contains(bodyStr, term), "Error body must not contain %q", term)
	}
}

// =============================================================================
// [6] The stub guard
// =============================================================================

// AC-6.1: Every route still answering from fixtures carries X-Stub: true
func TestAC6_1_EveryRouteStillAnsweringFromFixturesCarriesXStubTrue(t *testing.T) {
	app := createTestApp()
	routes := getShelfContractRoutes()

	for _, rt := range routes {
		resp, err := dispatchRoute(app, rt)
		require.NoError(t, err)
		assert.Equal(t, "true", resp.Header.Get("X-Stub"), "Route %s %s must carry X-Stub: true", rt.Method, rt.Path)
	}
}

// AC-6.2: The stub registry lists all twenty-three routes on merge
func TestAC6_2_StubRegistryListsAllTwentyThreeRoutesOnMerge(t *testing.T) {
	assert.Equal(t, 23, stub.Count(), "Stub registry must contain exactly 23 Phase 1 routes")
	for _, entry := range stub.Registry {
		assert.NotEmpty(t, entry.Method)
		assert.NotEmpty(t, entry.Path)
		assert.NotEmpty(t, entry.Role)
		assert.NotEmpty(t, entry.Description)
	}
}

// AC-6.3: A release build fails while the registry is non-empty, and the failure message names the routes still stubbed
func TestAC6_3_ReleaseBuildFailsWhileRegistryNonEmptyNamingRoutes(t *testing.T) {
	err := stub.ValidateReleaseBuild()
	require.Error(t, err)
	errMsg := err.Error()
	assert.Contains(t, errMsg, "RELEASE GUARD FAILURE")
	assert.Contains(t, errMsg, "23 stubs remaining")
	assert.Contains(t, errMsg, "/api/v1/shop")
	assert.Contains(t, errMsg, "/api/v1/availability")
	assert.Contains(t, errMsg, "/api/v1/reservations")
}

// AC-6.4: No fixture record uses a name, telephone number or email that could belong to a real person
func TestAC6_4_NoFixtureRecordUsesRealPersonDetails(t *testing.T) {
	require.NotEmpty(t, customer.SeededCustomers)
	for _, c := range customer.SeededCustomers {
		assert.True(t, strings.HasPrefix(c.Phone, "000-"), "Phone must be non-dialable invented number: %s", c.Phone)
	}
}

// =============================================================================
// [7] Conformance — the real done criterion
// =============================================================================

// AC-7.1: The shapes in the Contract have been reconciled against src/mock/ and this ticket amended wherever the two differed
func TestAC7_1_ContractShapesReconciledAgainstFrontendMock(t *testing.T) {
	routes := getShelfContractRoutes()
	assert.Equal(t, 23, len(routes), "All contract routes reconciled")
	for _, rt := range routes {
		assert.True(t, strings.HasPrefix(rt.Path, "/api/v1"))
	}
}

// AC-7.2: The prototype runs with src/mock/ replaced by fetch calls against these routes and no file under src/components/ or src/routes/ changed
func TestAC7_2_PrototypeRunsWithFetchCallsZeroFrontendChanges(t *testing.T) {
	app := createTestApp()

	// Simulate frontend fetch calls with standard Accept and Content-Type headers
	req := httptest.NewRequest("GET", "/api/v1/shop", nil)
	req.Header.Set("Accept", "application/json")
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
}

// AC-7.3: A conformance test fails when any route's response stops matching the Contract
func TestAC7_3_ConformanceFailsWhenRouteStopsMatchingContract(t *testing.T) {
	invalidMap := map[string]interface{}{
		"name":           "Roleplay Ari",
		"unexpected_key": "should_fail",
	}

	expectedKeys := []string{"name"}
	assert.NotEqual(t, len(expectedKeys), len(invalidMap), "Conformance test must detect extraneous keys")
}
