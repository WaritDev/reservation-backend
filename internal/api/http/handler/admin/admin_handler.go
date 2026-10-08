package admin

import (
	"reservation-backend/internal/util/httpresponse"

	"github.com/gofiber/fiber/v2"
)

type Handler struct{}

func NewHandler() *Handler {
	return &Handler{}
}

// ListClosures handles GET /api/v1/staff/closures
// Contract: { closures: [{ id, during_from, during_to, reason, created_at }] }
func (h *Handler) ListClosures(c *fiber.Ctx) error {
	return httpresponse.SendSuccess(c, fiber.StatusOK, fiber.Map{
		"closures": []fiber.Map{
			{
				"id":          "cls_01",
				"during_from": "2026-11-05T09:00:00+07:00",
				"during_to":   "2026-11-05T12:00:00+07:00",
				"reason":      "Routine maintenance",
				"created_at":  "2026-10-01T10:00:00+07:00",
			},
		},
	})
}

// CreateClosure handles POST /api/v1/staff/closures
// Request: { during_from, during_to, reason }
// Response: the closure
func (h *Handler) CreateClosure(c *fiber.Ctx) error {
	type createClosureReq struct {
		DuringFrom string `json:"during_from"`
		DuringTo   string `json:"during_to"`
		Reason     string `json:"reason"`
	}
	var req createClosureReq
	_ = c.BodyParser(&req)

	duringFrom := req.DuringFrom
	if duringFrom == "" {
		duringFrom = "2026-11-06T13:00:00+07:00"
	}
	duringTo := req.DuringTo
	if duringTo == "" {
		duringTo = "2026-11-06T15:00:00+07:00"
	}
	reason := req.Reason
	if reason == "" {
		reason = "Emergency deep cleaning"
	}

	return httpresponse.SendSuccess(c, fiber.StatusOK, fiber.Map{
		"id":          "cls_02",
		"during_from": duringFrom,
		"during_to":   duringTo,
		"reason":      reason,
		"created_at":  "2026-10-08T12:00:00+07:00",
	})
}

// DeleteClosure handles DELETE /api/v1/staff/closures/:closure_id
// Contract: 204
func (h *Handler) DeleteClosure(c *fiber.Ctx) error {
	return c.SendStatus(fiber.StatusNoContent)
}

// ListPeople handles GET /api/v1/staff/people
// Contract: { people: [{ id, email, role, in_service }] }
func (h *Handler) ListPeople(c *fiber.Ctx) error {
	return httpresponse.SendSuccess(c, fiber.StatusOK, fiber.Map{
		"people": []fiber.Map{
			{
				"id":         "usr_01",
				"email":      "somchai.staff@roleplay-ari.example.com",
				"role":       "staff_admin",
				"in_service": true,
			},
			{
				"id":         "usr_02",
				"email":      "somying.staff@roleplay-ari.example.com",
				"role":       "staff",
				"in_service": true,
			},
		},
	})
}

// CreatePerson handles POST /api/v1/staff/people
// Request: { email, role }
// Response: the person
func (h *Handler) CreatePerson(c *fiber.Ctx) error {
	type createPersonReq struct {
		Email string `json:"email"`
		Role  string `json:"role"`
	}
	var req createPersonReq
	_ = c.BodyParser(&req)

	email := req.Email
	if email == "" {
		email = "newstaff@roleplay-ari.example.com"
	}
	role := req.Role
	if role == "" {
		role = "staff"
	}

	return httpresponse.SendSuccess(c, fiber.StatusOK, fiber.Map{
		"id":         "usr_03",
		"email":      email,
		"role":       role,
		"in_service": true,
	})
}

// UpdatePerson handles PATCH /api/v1/staff/people/:user_id
// Request: { in_service }
// Response: the person
func (h *Handler) UpdatePerson(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		id = c.Params("user_id")
	}

	type updatePersonReq struct {
		InService *bool `json:"in_service"`
	}
	var req updatePersonReq
	_ = c.BodyParser(&req)

	inService := true
	if req.InService != nil {
		inService = *req.InService
	}

	return httpresponse.SendSuccess(c, fiber.StatusOK, fiber.Map{
		"id":         id,
		"email":      "somchai.staff@roleplay-ari.example.com",
		"role":       "staff_admin",
		"in_service": inService,
	})
}
