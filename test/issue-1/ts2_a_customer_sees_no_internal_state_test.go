package issue_1_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TS-2 — a customer sees no internal state
// Given a signed-in customer with one upcoming booking, one finished and one cancelled
// When they call GET /reservations
// Then each booking's status is one of upcoming, finished or cancelled,
// and the response contains none of locked, confirmed, complete, no expiry and no rule id
func TestTS2_ACustomerSeesNoInternalState(t *testing.T) {
	app := createTestApp()

	req := newCustomerRequest("GET", "/api/v1/reservations", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)

	bodyStr := readResponseBody(t, resp)

	// FR-41: Customer responses must NEVER contain internal states or spec IDs
	assertNoForbiddenCustomerTerms(t, bodyStr)
	assert.False(t, strings.Contains(bodyStr, "locked"), "Response must not contain 'locked'")
	assert.False(t, strings.Contains(bodyStr, "confirmed"), "Response must not contain 'confirmed'")
	assert.False(t, strings.Contains(bodyStr, "complete"), "Response must not contain 'complete'")

	m := parseJSONMap(t, bodyStr)
	assertExactKeys(t, m, []string{"bookings"})

	bookingsRaw, ok := m["bookings"].([]interface{})
	require.True(t, ok)
	require.NotEmpty(t, bookingsRaw)

	statusFound := make(map[string]bool)
	expectedBookingKeys := []string{
		"id",
		"starts_at",
		"ends_at",
		"rate_satang",
		"total_satang",
		"status",
	}

	for _, b := range bookingsRaw {
		bMap, ok := b.(map[string]interface{})
		require.True(t, ok)

		// Contract shape
		assertExactKeys(t, bMap, expectedBookingKeys)

		status, ok := bMap["status"].(string)
		require.True(t, ok)
		statusFound[status] = true

		// Closed set of exactly 3 customer statuses
		assert.Contains(t, []string{"upcoming", "finished", "cancelled"}, status,
			"Status must be strictly one of upcoming, finished, cancelled: got %s", status)

		// RFC 3339 offsets
		assertTimestampHasOffset(t, bMap["starts_at"].(string))
		assertTimestampHasOffset(t, bMap["ends_at"].(string))

		// Amount in integer satang
		rateSatang := int(bMap["rate_satang"].(float64))
		totalSatang := int(bMap["total_satang"].(float64))
		st, _ := time.Parse(time.RFC3339, bMap["starts_at"].(string))
		et, _ := time.Parse(time.RFC3339, bMap["ends_at"].(string))
		hours := int(et.Sub(st).Hours())
		assert.Equal(t, rateSatang*hours, totalSatang, "total_satang must equal rate_satang * hours")
	}

	// Must cover all three customer statuses
	assert.True(t, statusFound["upcoming"], "Must contain at least one 'upcoming' booking")
	assert.True(t, statusFound["finished"], "Must contain at least one 'finished' booking")
	assert.True(t, statusFound["cancelled"], "Must contain at least one 'cancelled' booking")
}

// POST /reservations/:id/cancel returns status: "cancelled" and no other state fields
func TestCancelReservation_ReturnsCancelledStatusAndNoLeakedState(t *testing.T) {
	app := createTestApp()

	req := newCustomerRequest("POST", "/api/v1/reservations/res_pilot_01/cancel", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)

	bodyStr := readResponseBody(t, resp)
	assertNoForbiddenCustomerTerms(t, bodyStr)

	m := parseJSONMap(t, bodyStr)
	assertExactKeys(t, m, []string{
		"id",
		"starts_at",
		"ends_at",
		"rate_satang",
		"total_satang",
		"status",
	})

	assert.Equal(t, "res_pilot_01", m["id"])
	assert.Equal(t, "cancelled", m["status"])
}

// All 8 customer endpoints contain no internal state terms
func TestCustomerEndpoints_LeakNoInternalState(t *testing.T) {
	app := createTestApp()

	endpoints := []struct {
		name   string
		method string
		path   string
		auth   bool
		body   string
	}{
		{"Shop", "GET", "/api/v1/shop", false, ""},
		{"AuthLineStart", "GET", "/api/v1/auth/line/start", false, ""},
		{"AuthLineCallback", "GET", "/api/v1/auth/line/callback?code=mock", false, ""},
		{"Availability", "GET", "/api/v1/availability?date=2026-11-01", false, ""},
		{"CreateReservation", "POST", "/api/v1/reservations", true, `{"starts_at":"2026-11-01T18:00:00+07:00","ends_at":"2026-11-01T19:00:00+07:00","terms_agreed":true,"privacy_agreed":true}`},
		{"ListReservations", "GET", "/api/v1/reservations", true, ""},
		{"GetReservation", "GET", "/api/v1/reservations/res_pilot_01", true, ""},
		{"CancelReservation", "POST", "/api/v1/reservations/res_pilot_01/cancel", true, ""},
	}

	for _, ep := range endpoints {
		t.Run(ep.name, func(t *testing.T) {
			var req *http.Request
			if ep.auth {
				var bodyReader io.Reader
				if ep.body != "" {
					bodyReader = strings.NewReader(ep.body)
				}
				req = newCustomerRequest(ep.method, ep.path, bodyReader)
			} else {
				req = httptest.NewRequest(ep.method, ep.path, nil)
			}

			resp, err := app.Test(req, -1)
			require.NoError(t, err)

			bodyStr := readResponseBody(t, resp)
			assertNoForbiddenCustomerTerms(t, bodyStr)
		})
	}
}
