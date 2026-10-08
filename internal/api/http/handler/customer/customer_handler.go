package customer

import (
	"time"

	"reservation-backend/internal/api/http/middleware"
	"reservation-backend/internal/util/httpresponse"

	"github.com/gofiber/fiber/v2"
)

type Handler struct{}

func NewHandler() *Handler {
	return &Handler{}
}

// GetShop handles GET /api/v1/shop
// Contract: { name, logo_url, locale, deposit_required, rate_satang }
func (h *Handler) GetShop(c *fiber.Ctx) error {
	return httpresponse.SendSuccess(c, fiber.StatusOK, ShopResponse{
		Name:            ShopName,
		LogoURL:         ShopLogoURL,
		Locale:          ShopLocale,
		DepositRequired: DepositRequired,
		RateSatang:      RateSatang,
	})
}

// AuthStart handles GET /api/v1/auth/{provider}/start
// Returns 302 redirect to provider without making outbound requests
func (h *Handler) AuthStart(c *fiber.Ctx) error {
	return c.Redirect("http://127.0.0.1:8081/api/v1/auth/line/callback?code=mock_code", fiber.StatusFound)
}

// AuthCallback handles GET /api/v1/auth/{provider}/callback
// Sets customer session cookie and redirects into booking flow
func (h *Handler) AuthCallback(c *fiber.Ctx) error {
	middleware.SetSessionCookie(c, middleware.CustomerCookieName, "cust_session_token_somchai", 86400*7)
	return c.Redirect("/booking", fiber.StatusFound)
}

// GetAvailability handles GET /api/v1/availability?date=
// Contract: { operating_day: { date, opens_at, closes_at }, hours: [{ starts_at, ends_at }] }
func (h *Handler) GetAvailability(c *fiber.Ctx) error {
	dateStr := c.Query("date")
	if dateStr == "" {
		return httpresponse.SendError(c, fiber.StatusBadRequest, "BAD_REQUEST", "date parameter is required")
	}

	opDay, hours, err := ComputeOperatingDay(dateStr)
	if err != nil {
		return httpresponse.SendError(c, fiber.StatusBadRequest, "BAD_REQUEST", "invalid date format, expected YYYY-MM-DD")
	}

	return httpresponse.SendSuccess(c, fiber.StatusOK, AvailabilityResponse{
		OperatingDay: opDay,
		Hours:        hours,
	})
}

// CreateReservation handles POST /api/v1/reservations
// Request: { starts_at, ends_at, terms_agreed, privacy_agreed }
// Response: { id, starts_at, ends_at, rate_satang, total_satang }
// Note: Stub does not judge bounds - returns 200 even for ranges outside operating day
func (h *Handler) CreateReservation(c *fiber.Ctx) error {
	var req CreateReservationRequest
	_ = c.BodyParser(&req)

	startsAt := req.StartsAt
	if startsAt == "" {
		startsAt = "2026-11-01T18:00:00+07:00"
	}
	endsAt := req.EndsAt
	if endsAt == "" {
		endsAt = "2026-11-01T19:00:00+07:00"
	}

	bkkLocation, err := time.LoadLocation("Asia/Bangkok")
	if err != nil {
		bkkLocation = time.FixedZone("Asia/Bangkok", 7*3600)
	}

	// Calculate whole hours between starts_at and ends_at
	hours := 1
	if st, err := time.Parse(time.RFC3339, startsAt); err == nil {
		if et, err := time.Parse(time.RFC3339, endsAt); err == nil {
			diff := int(et.Sub(st).Hours())
			if diff > 0 {
				hours = diff
			}
			startsAt = st.In(bkkLocation).Format(time.RFC3339)
			endsAt = et.In(bkkLocation).Format(time.RFC3339)
		}
	}

	totalSatang := RateSatang * hours

	return httpresponse.SendSuccess(c, fiber.StatusOK, CreateReservationResponse{
		ID:          "res_pilot_new",
		StartsAt:    startsAt,
		EndsAt:      endsAt,
		RateSatang:  RateSatang,
		TotalSatang: totalSatang,
	})
}

// ListReservations handles GET /api/v1/reservations
// Contract: { bookings: [{ id, starts_at, ends_at, rate_satang, total_satang, status }] }
// Must return at least one booking at each of: upcoming, finished, cancelled
func (h *Handler) ListReservations(c *fiber.Ctx) error {
	return httpresponse.SendSuccess(c, fiber.StatusOK, ListReservationsResponse{
		Bookings: GetSeededBookings(),
	})
}

// GetReservation handles GET /api/v1/reservations/{id}
// Contract: { id, starts_at, ends_at, rate_satang, total_satang, status }
func (h *Handler) GetReservation(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		id = c.Params("reservation_id")
	}

	// Match in seeded bookings if available
	for _, b := range GetSeededBookings() {
		if b.ID == id {
			return httpresponse.SendSuccess(c, fiber.StatusOK, b)
		}
	}

	// Default fixture fallback matching requested ID
	return httpresponse.SendSuccess(c, fiber.StatusOK, BookingResponse{
		ID:          id,
		StartsAt:    "2026-11-01T18:00:00+07:00",
		EndsAt:      "2026-11-01T19:00:00+07:00",
		RateSatang:  RateSatang,
		TotalSatang: RateSatang * 1,
		Status:      "upcoming",
	})
}

// CancelReservation handles POST /api/v1/reservations/{id}/cancel
// Contract: { id, starts_at, ends_at, rate_satang, total_satang, status: "cancelled" }
func (h *Handler) CancelReservation(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		id = c.Params("reservation_id")
	}

	startsAt := "2026-11-01T18:00:00+07:00"
	endsAt := "2026-11-01T19:00:00+07:00"
	rateSatang := RateSatang
	totalSatang := RateSatang * 1

	for _, b := range GetSeededBookings() {
		if b.ID == id {
			startsAt = b.StartsAt
			endsAt = b.EndsAt
			rateSatang = b.RateSatang
			totalSatang = b.TotalSatang
			break
		}
	}

	// Return fixture with status cancelled
	return httpresponse.SendSuccess(c, fiber.StatusOK, BookingResponse{
		ID:          id,
		StartsAt:    startsAt,
		EndsAt:      endsAt,
		RateSatang:  rateSatang,
		TotalSatang: totalSatang,
		Status:      "cancelled",
	})
}
