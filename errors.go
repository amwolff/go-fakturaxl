package fakturaxl

import (
	"errors"
	"fmt"
)

// API response codes as defined by Faktura XL.
// Different operations have different success codes.
const (
	// Success codes for different operations.
	ResponseCodeDocumentCreated = 1  // Document successfully created
	ResponseCodeDocumentRead    = 5  // Document successfully read
	ResponseCodeDocumentDeleted = 20 // Document successfully deleted
	ResponseCodeDocumentSaved   = 33 // Document successfully saved
	ResponseCodeEmailSent       = 23 // Document sent via email
	ResponseCodeTagsAdded       = 61 // Tags successfully added
	ResponseCodeTagsDeleted     = 62 // Tags successfully deleted
	ResponseCodeKSeFSent        = 49 // Document sent to KSeF

	// Error codes.
	ResponseCodeInvalidRequest = 2
	ResponseCodeInvalidToken   = 3
	ResponseCodeNotFound       = 4
	// Note: Code 5 is used as success code for document read (ResponseCodeDocumentRead)
	ResponseCodeLimitExceeded    = 6
	ResponseCodeDuplicateNumber  = 7
	ResponseCodeBuyerNameEmpty   = 9
	ResponseCodeInvalidNIP       = 10
	ResponseCodeInvalidCountry   = 11
	ResponseCodeProductNameEmpty = 12
	ResponseCodeInvalidDate      = 13
	ResponseCodeInvalidStatus    = 14
	ResponseCodeInvalidCurrency  = 15
	ResponseCodeInvalidLanguage  = 17
	ResponseCodeInvalidPayment   = 18
	ResponseCodeLimitReached     = 19
	ResponseCodePeriodClosed     = 21
	ResponseCodeNoEmail          = 22
	ResponseCodeDateRangeExceeds = 28
	ResponseCodeFirstNameEmpty   = 38
	ResponseCodeLastNameEmpty    = 39
	ResponseCodeKSeFError        = 50
	ResponseCodeAPIBlocked       = 70
)

// successCodes contains all codes that indicate successful operations.
var successCodes = map[int]bool{
	0:                           true, // Success for some operations (e.g., PDF)
	ResponseCodeDocumentCreated: true,
	ResponseCodeDocumentRead:    true,
	ResponseCodeDocumentDeleted: true,
	ResponseCodeDocumentSaved:   true,
	ResponseCodeEmailSent:       true,
	34:                          true, // No changes made (not an error)
	ResponseCodeTagsAdded:       true,
	ResponseCodeTagsDeleted:     true,
	ResponseCodeKSeFSent:        true,
}

// APIError represents an error returned by the Faktura XL API.
type APIError struct {
	Code    int
	Message string
}

// Error implements the error interface.
func (e *APIError) Error() string {
	return fmt.Sprintf("fakturaxl: API error %d: %s", e.Code, e.Message)
}

// Common API errors.
var (
	ErrInvalidToken  = &APIError{Code: ResponseCodeInvalidToken, Message: "invalid API token"}
	ErrNotFound      = &APIError{Code: ResponseCodeNotFound, Message: "document not found"}
	ErrLimitExceeded = &APIError{Code: ResponseCodeLimitExceeded, Message: "rate limit exceeded"}
	ErrAPIBlocked    = &APIError{Code: ResponseCodeAPIBlocked, Message: "API key blocked"}
)

// NewAPIError creates a new APIError from a response code and message.
func NewAPIError(code int, message string) *APIError {
	return &APIError{Code: code, Message: message}
}

// errorFromCode returns nil for success codes or creates an error for failure codes.
func errorFromCode(code int, message string) error {
	if successCodes[code] {
		return nil
	}

	switch code {
	case ResponseCodeInvalidToken:
		if message != "" {
			return &APIError{Code: code, Message: message}
		}
		return ErrInvalidToken
	case ResponseCodeNotFound:
		if message != "" {
			return &APIError{Code: code, Message: message}
		}
		return ErrNotFound
	case ResponseCodeLimitExceeded:
		if message != "" {
			return &APIError{Code: code, Message: message}
		}
		return ErrLimitExceeded
	case ResponseCodeAPIBlocked:
		if message != "" {
			return &APIError{Code: code, Message: message}
		}
		return ErrAPIBlocked
	default:
		return NewAPIError(code, message)
	}
}

// IsAPIError checks if an error is an APIError and returns it.
func IsAPIError(err error) (*APIError, bool) {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr, true
	}
	return nil, false
}

// IsNotFound checks if an error is a "not found" error.
func IsNotFound(err error) bool {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr.Code == ResponseCodeNotFound
	}
	return false
}

// IsInvalidToken checks if an error is an "invalid token" error.
func IsInvalidToken(err error) bool {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr.Code == ResponseCodeInvalidToken
	}
	return false
}

// IsRateLimited checks if an error is a "rate limit exceeded" error.
func IsRateLimited(err error) bool {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr.Code == ResponseCodeLimitExceeded
	}
	return false
}

// IsPackageLimitReached checks if an error is a "package limit reached" error.
// This occurs when the account's subscription plan limit has been exceeded.
func IsPackageLimitReached(err error) bool {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr.Code == ResponseCodeLimitReached
	}
	return false
}
