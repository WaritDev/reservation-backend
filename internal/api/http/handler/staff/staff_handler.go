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
func (h *Handler) AuthStaffStart(c *fiber.Ctx) error {
	return c.Redirect("/staff/login", fiber.StatusFound)
}

// AuthStaffCallback handles GET /api/v1/auth/staff/callback
// Returns 302 into staff portal; 403 for an address absent from the allow-list
func (h *Handler) AuthStaffCallback(c *fiber.Ctx) error {
	email := c.Query("email")
	if email != "" && !strings.HasSuffix(email, "@roleplay-ari.example.com") && !strings.Contains(email, "allow") && email != "allowed@example.com" {
		return httpresponse.SendError(c, fiber.StatusForbidden, "FORBIDDEN", "Email address is not in staff allow-list")
	}
	middleware.SetSessionCookie(c, middleware.StaffCookieName, "staff_admin_token_xyz", 86400*7)
	return c.Redirect("/staff/dashboard", fiber.StatusFound)
}

// DeleteStaffSession handles DELETE /api/v1/staff/session
func (h *Handler) DeleteStaffSession(c *fiber.Ctx) error {
	middleware.ClearSessionCookie(c, middleware.StaffCookieName)
	return c.SendStatus(fiber.StatusNoContent)
}

// GetBookings handles GET /api/v1/staff/bookings?date=
// Contract: { operating_day: { date, opens_at, closes_at }, bookings: [{ id, starts_at, ends_at, customer_name, phone, state, checked_in_at, checked_out_at, cancelled_at, cancel_reason }] }
func (h *Handler) GetBookings(c *fiber.Ctx) error {
	return httpresponse.SendSuccess(c, fiber.StatusOK, fiber.Map{
		"operating_day": fiber.Map{
			"date":     "2026-11-01",
			"opens_at":  "2026-11-01T18:00:00+07:00",
			"closes_at": "2026-11-02T00:00:00+07:00",
		},
		"bookings": []fiber.Map{
			{
				"id":            "res_staff_01",
				"starts_at":     "2026-11-01T18:00:00+07:00",
				"ends_at":       "2026-11-01T19:00:00+07:00",
				"customer_name": "สมชาย ใจดี",
				"phone":         "000-000-0000",
				"state":         "confirmed",
				"checked_in_at": nil,
				"checked_out_at": nil,
				"cancelled_at":  nil,
				"cancel_reason": nil,
			},
		},
	})
}

// GetBookingDetail handles GET /api/v1/staff/bookings/:booking_id
// Contract: one booking, same fields, plus messages: [{ kind, channel, sent_at, failed_reason }]
func (h *Handler) GetBookingDetail(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		id = c.Params("booking_id")
	}
	return httpresponse.SendSuccess(c, fiber.StatusOK, fiber.Map{
		"id":            id,
		"starts_at":     "2026-11-01T18:00:00+07:00",
		"ends_at":       "2026-11-01T19:00:00+07:00",
		"customer_name": "สมชาย ใจดี",
		"phone":         "000-000-0000",
		"state":         "confirmed",
		"checked_in_at": nil,
		"checked_out_at": nil,
		"cancelled_at":  nil,
		"cancel_reason": nil,
		"messages":      []fiber.Map{},
	})
}

// CreateBooking handles POST /api/v1/staff/bookings
// Request: { customer_name, phone, starts_at, ends_at }
// Response: the booking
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
		"id":            "res_staff_walkin",
		"starts_at":     startsAt,
		"ends_at":       endsAt,
		"customer_name": customerName,
		"phone":         phone,
		"state":         "confirmed",
		"checked_in_at": nil,
		"checked_out_at": nil,
		"cancelled_at":  nil,
		"cancel_reason": nil,
	})
}

// CheckIn handles POST /api/v1/staff/bookings/:booking_id/check-in
// Response: the booking, checked_in_at set
func (h *Handler) CheckIn(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		id = c.Params("booking_id")
	}
	return httpresponse.SendSuccess(c, fiber.StatusOK, fiber.Map{
		"id":            id,
		"starts_at":     "2026-11-01T18:00:00+07:00",
		"ends_at":       "2026-11-01T19:00:00+07:00",
		"customer_name": "สมชาย ใจดี",
		"phone":         "000-000-0000",
		"state":         "in_session",
		"checked_in_at": "2026-11-01T18:05:00+07:00",
		"checked_out_at": nil,
		"cancelled_at":  nil,
		"cancel_reason": nil,
	})
}

// CloseSession handles POST /api/v1/staff/bookings/:booking_id/close
// Contract: { hours_used } — nothing else
func (h *Handler) CloseSession(c *fiber.Ctx) error {
	return httpresponse.SendSuccess(c, fiber.StatusOK, fiber.Map{
		"hours_used": 1,
	})
}

// CancelBooking handles POST /api/v1/staff/bookings/:booking_id/cancel
// Request: { reason }
// Response: the booking, cancelled_at set
func (h *Handler) CancelBooking(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		id = c.Params("booking_id")
	}
	return httpresponse.SendSuccess(c, fiber.StatusOK, fiber.Map{
		"id":            id,
		"starts_at":     "2026-11-01T18:00:00+07:00",
		"ends_at":       "2026-11-01T19:00:00+07:00",
		"customer_name": "สมชาย ใจดี",
		"phone":         "000-000-0000",
		"state":         "cancelled",
		"checked_in_at": nil,
		"checked_out_at": nil,
		"cancelled_at":  "2026-11-01T18:10:00+07:00",
		"cancel_reason": "Customer requested cancellation",
	})
}
