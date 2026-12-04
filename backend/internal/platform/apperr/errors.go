package apperr

import (
	"errors"
	"fmt"
)

// Code is a stable error code returned to clients.
type Code string

const (
	INVALID_REQUEST     Code = "invalid_request"
	INVALID_EMAIL       Code = "invalid_email"
	INVALID_TOKEN       Code = "invalid_token"
	INTERNAL_ERROR      Code = "internal_error"
	BAD_GATEWAY         Code = "bad_gateway"
	RATE_LIMITED        Code = "rate_limited"
	CHALLENGE_REQUIRED  Code = "challenge_required"
	UNAUTHENTICATED     Code = "unauthenticated"
	FORBIDDEN           Code = "forbidden"
	NOT_FOUND           Code = "not_found"
	CONFLICT            Code = "conflict"
	VALIDATION_FAILED   Code = "validation_failed"
	SERVICE_UNAVAILABLE Code = "service_unavailable"
)

// ErrorResponse is the canonical error envelope returned by every non-2xx
// response. It is the documented OpenAPI shape of an error.
//
// @Summary Canonical error response
type ErrorResponse struct {
	// Code is a stable, lowercase snake_case error code.
	Code string `json:"code" example:"invalid_request"`
	// Message is a human-readable, client-safe failure description.
	Message string `json:"message" example:"human-readable failure description"`
	// Errors maps a field name to one or more field-level messages.
	Errors map[string][]string `json:"errors"`
	// RequestID is an optional correlation identifier.
	RequestID string `json:"request_id,omitempty"`
	// Details carries optional endpoint-specific structured data.
	Details any `json:"details,omitempty"`
}

// Error is a typed application error with a stable code.
type Error struct {
	Code    Code
	Message string
	Err     error // wrapped cause
	// Errors carries field-level validation errors (field -> messages).
	Errors map[string][]string
	// Details carries endpoint-specific structured data, such as a proof-of-work challenge.
	Details any
}

// WithErrors attaches field-level validation errors to the error.
func (e *Error) WithErrors(errors map[string][]string) *Error {
	e.Errors = errors
	return e
}

// WithDetails attaches endpoint-specific structured data to the error.
func (e *Error) WithDetails(details any) *Error {
	e.Details = details
	return e
}

func (e *Error) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s (%v)", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *Error) Unwrap() error { return e.Err }

// New creates a new application error.
func New(code Code, message string) *Error {
	return &Error{Code: code, Message: message}
}

// Wrap wraps an existing error with a code and message.
func Wrap(code Code, message string, err error) *Error {
	return &Error{Code: code, Message: message, Err: err}
}

// IsCode checks if an error is an *Error with the given code.
func IsCode(err error, code Code) bool {
	var appErr *Error
	if err == nil {
		return false
	}
	if errors.As(err, &appErr) {
		return appErr.Code == code
	}
	return false
}
