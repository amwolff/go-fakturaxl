package fakturaxl_test

import (
	"testing"

	"github.com/zeebo/assert"

	"github.com/amwolff/go-fakturaxl"
)

func TestAPIErrorString(t *testing.T) {
	err := fakturaxl.NewAPIError(4, "document not found")
	assert.Equal(t, "fakturaxl: API error 4: document not found", err.Error())
}

func TestIsAPIError(t *testing.T) {
	err := fakturaxl.NewAPIError(4, "not found")

	apiErr, ok := fakturaxl.IsAPIError(err)
	assert.True(t, ok)
	assert.Equal(t, 4, apiErr.Code)
}

func TestIsNotFound(t *testing.T) {
	assert.True(t, fakturaxl.IsNotFound(fakturaxl.ErrNotFound))
	assert.False(t, fakturaxl.IsNotFound(fakturaxl.ErrInvalidToken))
}

func TestIsInvalidToken(t *testing.T) {
	assert.True(t, fakturaxl.IsInvalidToken(fakturaxl.ErrInvalidToken))
	assert.False(t, fakturaxl.IsInvalidToken(fakturaxl.ErrNotFound))
}

func TestIsRateLimited(t *testing.T) {
	assert.True(t, fakturaxl.IsRateLimited(fakturaxl.ErrLimitExceeded))
	assert.False(t, fakturaxl.IsRateLimited(fakturaxl.ErrNotFound))
}

func TestIsPackageLimitReached(t *testing.T) {
	limitErr := fakturaxl.NewAPIError(fakturaxl.ResponseCodeLimitReached, "package limit reached")
	assert.True(t, fakturaxl.IsPackageLimitReached(limitErr))
	assert.False(t, fakturaxl.IsPackageLimitReached(fakturaxl.ErrNotFound))
}

func TestPredefinedErrors(t *testing.T) {
	tests := []struct {
		err  *fakturaxl.APIError
		code int
	}{
		{fakturaxl.ErrInvalidToken, fakturaxl.ResponseCodeInvalidToken},
		{fakturaxl.ErrNotFound, fakturaxl.ResponseCodeNotFound},
		{fakturaxl.ErrLimitExceeded, fakturaxl.ResponseCodeLimitExceeded},
		{fakturaxl.ErrAPIBlocked, fakturaxl.ResponseCodeAPIBlocked},
	}

	for _, tt := range tests {
		assert.Equal(t, tt.code, tt.err.Code)
	}
}
