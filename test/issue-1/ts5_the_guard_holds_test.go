package issue_1_test

import (
	"strings"
	"testing"

	"reservation-backend/internal/stub"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TS-5 — the guard holds
// Given the stub registry with all twenty-three entries
// When a release build is attempted
// Then the build fails and the message lists the twenty-three routes still stubbed
func TestTS5_TheGuardHolds(t *testing.T) {
	// 1. Registry contains all 23 entries
	assert.Equal(t, 23, stub.Count(), "Stub registry must contain exactly 23 Phase 1 routes")

	// 2. ValidateReleaseBuild must fail while registry is non-empty
	err := stub.ValidateReleaseBuild()
	require.Error(t, err, "Release build validation must fail when stub registry is non-empty")

	errMsg := err.Error()
	assert.Contains(t, errMsg, "RELEASE GUARD FAILURE")
	assert.Contains(t, errMsg, "23 stubs remaining")

	// 3. The error message must name the routes still stubbed
	assert.Contains(t, errMsg, "/api/v1/shop")
	assert.Contains(t, errMsg, "/api/v1/availability")
	assert.Contains(t, errMsg, "/api/v1/reservations")
	assert.Contains(t, errMsg, "/api/v1/staff/bookings")
	assert.Contains(t, errMsg, "/api/v1/staff/closures")
	assert.Contains(t, errMsg, "/api/v1/staff/people")

	// 4. Verify that each route entry in registry has complete metadata
	for _, entry := range stub.Registry {
		assert.NotEmpty(t, entry.Method, "Stub entry method must not be empty")
		assert.NotEmpty(t, entry.Path, "Stub entry path must not be empty")
		assert.NotEmpty(t, entry.Role, "Stub entry role must not be empty")
		assert.NotEmpty(t, entry.Description, "Stub entry description must not be empty")
		assert.True(t, strings.HasPrefix(entry.Path, "/api/v1"), "Path must begin with /api/v1: %s", entry.Path)
	}
}
