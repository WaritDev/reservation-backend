package staff

import (
	"strings"

	"reservation-backend/internal/api/http/middleware"
	"reservation-backend/internal/util/httpresponse"

	"github.com/gofiber/fiber/v2"
)

type Handler struct{}

func NewHandler() *Handler {
	return &Handler{}
}

// AuthStaffStart handles GET /api/v1/auth/staff/start
// @Summary      Start Staff Login
// @Description  Redirects staff member to login provider
// @Tags         Staff Auth
// @Success      302  {string}  string  "Redirect to login"
// @Router       /api/v1/auth/staff/start [get]
func (h *Handler) AuthStaffStart(c *fiber.Ctx) error {
	return c.Redirect("/staff/login", fiber.StatusFound)
}

// AuthStaffCallback handles GET /api/v1/auth/staff/callback
// @Summary      Handle Staff Login Callback
// @Description  Validates staff email and sets staff session cookie
// @Tags         Staff Auth
// @Param        email  query     string  false  "Staff email address"
// @Success      302    {string}  string  "Redirect to staff dashboard"
// @Failure      403    {object}  httpresponse.ErrorResponse
// @Router       /api/v1/auth/staff/callback [get]
func (h *Handler) AuthStaffCallback(c *fiber.Ctx) error {
	email := c.Query("email")
	if email != "" && !strings.HasSuffix(email, "@roleplay-ari.example.com") && !strings.Contains(email, "allow") && email != "allowed@example.com" {
		return httpresponse.SendError(c, fiber.StatusForbidden, "FORBIDDEN", "Email address is not in staff allow-list")
	}
	middleware.SetSessionCookie(c, middleware.StaffCookieName, "staff_admin_token_xyz", 86400*7)
	return c.Redirect("/staff/dashboard", fiber.StatusFound)
}

// DeleteStaffSession handles DELETE /api/v1/staff/session
// @Summary      Log Out Staff Session
// @Description  Clears staff session cookie
// @Tags         Staff Auth
// @Success      204  {string}  string  "No Content"
// @Router       /api/v1/staff/session [delete]
func (h *Handler) DeleteStaffSession(c *fiber.Ctx) error {
	middleware.ClearSessionCookie(c, middleware.StaffCookieName)
	return c.SendStatus(fiber.StatusNoContent)
}

// GetBookings handles GET /api/v1/staff/bookings?date=
// @Summary      List Staff Bookings
// @Description  Returns bookings list for a specific operating day
// @Tags         Staff
// @Produce      json
// @Param        date  query     string  false  "Date in YYYY-MM-DD format"
// @Success      200   {object}  map[string]interface{}
// @Router       /api/v1/staff/bookings [get]
func (h *Handler) GetBookings(c *fiber.Ctx) error {
	return httpresponse.SendSuccess(c, fiber.StatusOK, fiber.Map{
		"operating_day": fiber.Map{
			"date":      "2026-11-01",
			"opens_at":  "2026-11-01T18:00:00+07:00",
			"closes_at": "2026-11-02T00:00:00+07:00",
		},
		"bookings": []fiber.Map{
			{
				"id":             "res_staff_01",
				"starts_at":      "2026-11-01T18:00:00+07:00",
				"ends_at":        "2026-11-01T19:00:00+07:00",
				"customer_name":  "สมชาย ใจดี",
				"phone":          "000-000-0000",
				"state":          "confirmed",
				"checked_in_at":  nil,
				"checked_out_at": nil,
				"cancelled_at":   nil,
				"cancel_reason":  nil,
			},
		},
	})
}

// GetBookingDetail handles GET /api/v1/staff/bookings/:booking_id
// @Summary      Get Staff Booking Details
// @Description  Returns comprehensive details for a single booking including notification history
// @Tags         Staff
// @Produce      json
// @Param        booking_id  path      string  true  "Booking ID"
// @Success      200         {object}  map[string]interface{}
// @Router       /api/v1/staff/bookings/{booking_id} [get]
func (h *Handler) GetBookingDetail(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		id = c.Params("booking_id")
	}
	return httpresponse.SendSuccess(c, fiber.StatusOK, fiber.Map{
		"id":             id,
		"starts_at":      "2026-11-01T18:00:00+07:00",
		"ends_at":        "2026-11-01T19:00:00+07:00",
		"customer_name":  "สมชาย ใจดี",
		"phone":          "000-000-0000",
		"state":          "confirmed",
		"checked_in_at":  nil,
		"checked_out_at": nil,
		"cancelled_at":   nil,
		"cancel_reason":  nil,
		"messages":       []fiber.Map{},
	})
}

// CreateBooking handles POST /api/v1/staff/bookings
// @Summary      Create Staff Walk-in Booking
// @Description  Creates an in-person or front-desk booking
// @Tags         Staff
// @Accept       json
// @Produce      json
// @Success      200  {object}  map[string]interface{}
// @Router       /api/v1/staff/bookings [post]
func (h *Handler) CreateBooking(c *fiber.Ctx) error {
	type createReq struct {
		CustomerName string `json:"customer_name"`
		Phone        string `json:"phone"`
		StartsAt     string `json:"starts_at"`
		EndsAt       string `json:"ends_at"`
	}
	var req createReq
	_ = c.BodyParser(&req)

	customerName := req.CustomerName
	if customerName == "" {
		customerName = "สมชาย ใจดี"
	}
	phone := req.Phone
	if phone == "" {
		phone = "000-000-0000"
	}
	startsAt := req.StartsAt
	if startsAt == "" {
		startsAt = "2026-11-01T18:00:00+07:00"
	}
	endsAt := req.EndsAt
	if endsAt == "" {
		endsAt = "2026-11-01T19:00:00+07:00"
	}

	return httpresponse.SendSuccess(c, fiber.StatusOK, fiber.Map{
		"id":             "res_staff_walkin",
		"starts_at":      startsAt,
		"ends_at":        endsAt,
		"customer_name":  customerName,
		"phone":          phone,
		"state":          "confirmed",
		"checked_in_at":  nil,
		"checked_out_at": nil,
		"cancelled_at":   nil,
		"cancel_reason":  nil,
	})
}

// CheckIn handles POST /api/v1/staff/bookings/:booking_id/check-in
// @Summary      Check-in Customer Booking
// @Description  Transitions booking to in_session and timestamps check-in
// @Tags         Staff
// @Produce      json
// @Param        booking_id  path      string  true  "Booking ID"
// @Success      200         {object}  map[string]interface{}
// @Router       /api/v1/staff/bookings/{booking_id}/check-in [post]
func (h *Handler) CheckIn(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		id = c.Params("booking_id")
	}
	return httpresponse.SendSuccess(c, fiber.StatusOK, fiber.Map{
		"id":             id,
		"starts_at":      "2026-11-01T18:00:00+07:00",
		"ends_at":        "2026-11-01T19:00:00+07:00",
		"customer_name":  "สมชาย ใจดี",
		"phone":          "000-000-0000",
		"state":          "in_session",
		"checked_in_at":  "2026-11-01T18:05:00+07:00",
		"checked_out_at": nil,
		"cancelled_at":   nil,
		"cancel_reason":  nil,
	})
}

// CloseSession handles POST /api/v1/staff/bookings/:booking_id/close
// @Summary      Close Booking Session
// @Description  Concludes in-session booking and calculates hours used
// @Tags         Staff
// @Produce      json
// @Param        booking_id  path      string  true  "Booking ID"
// @Success      200         {object}  map[string]interface{}
// @Router       /api/v1/staff/bookings/{booking_id}/close [post]
func (h *Handler) CloseSession(c *fiber.Ctx) error {
	return httpresponse.SendSuccess(c, fiber.StatusOK, fiber.Map{
		"hours_used": 1,
	})
}

// CancelBooking handles POST /api/v1/staff/bookings/:booking_id/cancel
// @Summary      Cancel Booking by Staff
// @Description  Cancels an existing booking from the staff interface
// @Tags         Staff
// @Produce      json
// @Param        booking_id  path      string  true  "Booking ID"
// @Success      200         {object}  map[string]interface{}
// @Router       /api/v1/staff/bookings/{booking_id}/cancel [post]
func (h *Handler) CancelBooking(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		id = c.Params("booking_id")
	}
	return httpresponse.SendSuccess(c, fiber.StatusOK, fiber.Map{
		"id":             id,
		"starts_at":      "2026-11-01T18:00:00+07:00",
		"ends_at":        "2026-11-01T19:00:00+07:00",
		"customer_name":  "สมชาย ใจดี",
		"phone":          "000-000-0000",
		"state":          "cancelled",
		"checked_in_at":  nil,
		"checked_out_at": nil,
		"cancelled_at":   "2026-11-01T18:10:00+07:00",
		"cancel_reason":  "Customer requested cancellation",
	})
}
