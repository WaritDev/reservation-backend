package middleware

import (
	"fmt"
	"sync"
	"time"

	"reservation-backend/internal/util/httpresponse"

	"github.com/gofiber/fiber/v2"
)

// InMemoryRateLimiter tracks in-process request counts per IP
type InMemoryRateLimiter struct {
	mu         sync.Mutex
	maxHits    int
	window     time.Duration
	retryAfter int
	hits       map[string][]time.Time
}

// NewInMemoryRateLimiter creates an in-process rate limiter
func NewInMemoryRateLimiter(maxHits int, window time.Duration) *InMemoryRateLimiter {
	if maxHits <= 0 {
		maxHits = 3
	}
	if window <= 0 {
		window = 10 * time.Second
	}
	return &InMemoryRateLimiter{
		maxHits:    maxHits,
		window:     window,
		retryAfter: int(window.Seconds()),
		hits:       make(map[string][]time.Time),
	}
}

// Limit returns a middleware that rate-limits unauthenticated calls
func (r *InMemoryRateLimiter) Limit() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Authenticated calls bypass rate limiting per requirement
		if c.Cookies(CustomerCookieName) != "" || c.Cookies(StaffCookieName) != "" {
			return c.Next()
		}

		ip := c.IP()
		now := time.Now()

		r.mu.Lock()
		defer r.mu.Unlock()

		// Prune timestamps older than window
		cutoff := now.Add(-r.window)
		var valid []time.Time
		for _, t := range r.hits[ip] {
			if t.After(cutoff) {
				valid = append(valid, t)
			}
		}

		if len(valid) >= r.maxHits {
			r.hits[ip] = valid
			c.Set("Retry-After", fmt.Sprintf("%d", r.retryAfter))
			return httpresponse.SendError(c, fiber.StatusTooManyRequests, "RATE_LIMITED", "Too many requests. Please try again later.", r.retryAfter)
		}

		valid = append(valid, now)
		r.hits[ip] = valid
		return c.Next()
	}
}
