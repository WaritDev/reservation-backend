package httpresponse

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
)

// ErrorDetail represents the error object payload
type ErrorDetail struct {
	Code       string `json:"code"`
	Message    string `json:"message"`
	RetryAfter *int   `json:"retry_after,omitempty"`
}

// ErrorResponse represents the top-level error envelope
type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

// StatusToErrorCode maps HTTP status codes to standardized error codes
func StatusToErrorCode(status int) string {
	switch status {
	case fiber.StatusBadRequest:
		return "BAD_REQUEST"
	case fiber.StatusUnauthorized:
		return "UNAUTHORIZED"
	case fiber.StatusForbidden:
		return "FORBIDDEN"
	case fiber.StatusNotFound:
		return "NOT_FOUND"
	case fiber.StatusMethodNotAllowed:
		return "METHOD_NOT_ALLOWED"
	case fiber.StatusConflict:
		return "CONFLICT"
	case fiber.StatusTooManyRequests:
		return "RATE_LIMITED"
	case fiber.StatusInternalServerError:
		return "INTERNAL_ERROR"
	default:
		return "ERROR"
	}
}

// DefaultMessage provides default descriptions for HTTP statuses
func DefaultMessage(status int) string {
	switch status {
	case fiber.StatusBadRequest:
		return "The request was invalid or malformed"
	case fiber.StatusUnauthorized:
		return "Authentication required"
	case fiber.StatusForbidden:
		return "Access denied to this resource"
	case fiber.StatusNotFound:
		return "The requested resource was not found"
	case fiber.StatusMethodNotAllowed:
		return "HTTP method not allowed for this route"
	case fiber.StatusConflict:
		return "This time slot is unavailable. Please select another time."
	case fiber.StatusTooManyRequests:
		return "Too many requests. Please try again later."
	case fiber.StatusInternalServerError:
		return "An unexpected internal server error occurred"
	default:
		return "An error occurred processing your request"
	}
}

// SendError writes a JSON error response matching the error envelope
func SendError(c *fiber.Ctx, status int, code, message string, retryAfter ...int) error {
	if code == "" {
		code = StatusToErrorCode(status)
	}
	if message == "" {
		message = DefaultMessage(status)
	}

	detail := ErrorDetail{
		Code:    code,
		Message: message,
	}

	if status == fiber.StatusTooManyRequests && len(retryAfter) > 0 {
		ra := retryAfter[0]
		detail.RetryAfter = &ra
		c.Set("Retry-After", strconv.Itoa(ra))
	}

	c.Set("Content-Type", "application/json; charset=utf-8")
	return c.Status(status).JSON(ErrorResponse{Error: detail})
}

// SendSuccess writes a JSON success response
func SendSuccess(c *fiber.Ctx, status int, data any) error {
	c.Set("Content-Type", "application/json; charset=utf-8")
	if data == nil {
		return c.SendStatus(status)
	}
	return c.Status(status).JSON(data)
}
