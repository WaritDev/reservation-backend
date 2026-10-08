package errs

import "errors"

var (
	ErrNotFound            = errors.New("not found")
	ErrSlotUnavailable     = errors.New("this time slot is unavailable. Please select another time")
	ErrUnauthorized        = errors.New("unauthorized")
	ErrForbidden           = errors.New("forbidden")
	ErrInvalidInput        = errors.New("invalid input")
	ErrShopIDNotAllowed    = errors.New("shop identifier is not permitted in request")
	ErrRateLimitExceeded   = errors.New("rate limit exceeded")
	ErrDatabaseUnavailable = errors.New("database is currently offline or unreachable")
)
