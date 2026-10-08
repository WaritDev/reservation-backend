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
// @Summary      Get Shop Information
// @Description  Returns shop details, turnaround buffer, and deposit rules
// @Tags         Customer
// @Produce      json
// @Success      200  {object}  ShopResponse
// @Router       /api/v1/shop [get]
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
// @Summary      Start LINE OAuth Login
// @Description  Returns 302 redirect to LINE login
// @Tags         Customer Auth
// @Success      302  {string}  string  "Redirect to LINE OAuth login"
// @Router       /api/v1/auth/line/start [get]
func (h *Handler) AuthStart(c *fiber.Ctx) error {
	return c.Redirect("http://127.0.0.1:8081/api/v1/auth/line/callback?code=mock_code", fiber.StatusFound)
}

// AuthCallback handles GET /api/v1/auth/{provider}/callback
// @Summary      Handle LINE OAuth Callback
// @Description  Sets customer session cookie and redirects to booking flow
// @Tags         Customer Auth
// @Param        code  query     string  false  "Authorization Code"
// @Success      302   {string}  string  "Redirect to booking flow"
// @Router       /api/v1/auth/line/callback [get]
func (h *Handler) AuthCallback(c *fiber.Ctx) error {
	middleware.SetSessionCookie(c, middleware.CustomerCookieName, "cust_session_token_somchai", 86400*7)
	return c.Redirect("/booking", fiber.StatusFound)
}

// GetAvailability handles GET /api/v1/availability?date=
// @Summary      Get Room Availability
// @Description  Returns hourly slot availability across room types for a specified date
// @Tags         Customer
// @Produce      json
// @Param        date  query     string  true  "Date in YYYY-MM-DD format"
// @Success      200   {object}  AvailabilityResponse
// @Failure      400   {object}  httpresponse.ErrorResponse
// @Router       /api/v1/availability [get]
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
// @Summary      Create Reservation
// @Description  Creates a new reservation for a room type slot
// @Tags         Customer
// @Accept       json
// @Produce      json
// @Param        request  body      CreateReservationRequest  false  "Reservation request parameters"
// @Success      200      {object}  CreateReservationResponse
// @Router       /api/v1/reservations [post]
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
// @Summary      List Customer Reservations
// @Description  Returns customer booking history
// @Tags         Customer
// @Produce      json
// @Success      200  {object}  ListReservationsResponse
// @Router       /api/v1/reservations [get]
func (h *Handler) ListReservations(c *fiber.Ctx) error {
	return httpresponse.SendSuccess(c, fiber.StatusOK, ListReservationsResponse{
		Bookings: GetSeededBookings(),
	})
}

// GetReservation handles GET /api/v1/reservations/{id}
// @Summary      Get Reservation Details
// @Description  Returns reservation details by ID
// @Tags         Customer
// @Produce      json
// @Param        reservation_id  path      string  true  "Reservation UUID"
// @Success      200             {object}  BookingResponse
// @Router       /api/v1/reservations/{reservation_id} [get]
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
// @Summary      Cancel Reservation
// @Description  Cancels an existing reservation
// @Tags         Customer
// @Produce      json
// @Param        reservation_id  path      string  true  "Reservation UUID"
// @Success      200             {object}  BookingResponse
// @Router       /api/v1/reservations/{reservation_id}/cancel [post]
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
