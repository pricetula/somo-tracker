// Package validation provides request validation middleware for the API.
//
// The middleware layer provides a safety net that validates request content
// type and body structure before they reach individual handlers. Handlers
// should still call h.validator.BindAndValidate for field-level validation
// (required fields, types, UUIDs, pagination, etc.).
package validation

import (
	"encoding/json"
	"strings"

	"github.com/gofiber/fiber/v3"

	"somotracker/internal/platform/apperr"
)

// unmarshalJSON validates that body is valid JSON without interpreting it.
func unmarshalJSON(body []byte, v any) error {
	return json.Unmarshal(body, v)
}

// MutatingMethods are HTTP methods that require a request body.
var MutatingMethods = map[string]bool{
	"POST":   true,
	"PUT":    true,
	"PATCH":  true,
	"DELETE": true,
}

// ContentTypeMiddleware validates that mutating requests use application/json
// content type and that the body is valid JSON when present. It is intended
// as a safety net mounted on route groups; individual handlers should still
// call BindAndValidate for field-level validation.
func ContentTypeMiddleware() fiber.Handler {
	return func(c fiber.Ctx) error {
		if !MutatingMethods[c.Method()] {
			return c.Next()
		}

		contentType := strings.ToLower(c.Get(fiber.HeaderContentType))
		if !strings.HasPrefix(contentType, fiber.MIMEApplicationJSON) {
			return apperr.New(apperr.INVALID_REQUEST, "request body must be application/json").WithErrors(map[string][]string{
				"body": {"must use the application/json content type"},
			})
		}

		// If there is a body, validate that it is valid JSON.
		if c.Request().Header.ContentLength() > 0 {
			body := c.Body()
			if len(body) == 0 {
				return apperr.New(apperr.INVALID_REQUEST, "empty request body").WithErrors(map[string][]string{
					"body": {"request body is required"},
				})
			}
			var js any
			if err := unmarshalJSON(body, &js); err != nil {
				return apperr.New(apperr.INVALID_REQUEST, "invalid JSON body").WithErrors(map[string][]string{
					"body": {"must be valid JSON"},
				})
			}
		}

		return c.Next()
	}
}
