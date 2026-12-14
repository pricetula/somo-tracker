// Package versioning provides API versioning support for the Somotracker
// backend, following ADR-0024.
//
// DeprecationMiddleware adds Deprecation and Sunset HTTP response headers
// for deprecated API versions, as specified in ADR-0024 section 4.
package versioning

import (
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
)

// DeprecationMiddleware adds Deprecation and Sunset headers to responses
// from deprecated API versions.
type DeprecationMiddleware struct {
	registry *Registry
}

// NewDeprecationMiddleware creates middleware that adds deprecation headers
// to responses from deprecated API versions.
func NewDeprecationMiddleware(registry *Registry) *DeprecationMiddleware {
	return &DeprecationMiddleware{registry: registry}
}

// Handler returns a Fiber handler that extracts the API version from the
// request path and adds Deprecation/Sunset headers if the version is
// deprecated.
func (m *DeprecationMiddleware) Handler() fiber.Handler {
	return func(c fiber.Ctx) error {
		version := extractVersion(c.Path())
		if version == "" {
			return c.Next()
		}

		info, ok := m.registry.Get(version)
		if !ok || info.Status != StatusDeprecated {
			return c.Next()
		}

		// Add Deprecation header (RFC 8594).
		c.Set(DeprecationHeader, "true")

		// Add Sunset header with RFC 1123 date if a sunset date is set.
		if info.SunsetAt != nil {
			c.Set(SunsetHeader, info.SunsetAt.Format(time.RFC1123))
		}

		return c.Next()
	}
}

// extractVersion extracts the API version from a URL path.
// "/api/v1/auth/otp/request" -> "v1"
func extractVersion(path string) string {
	parts := strings.Split(path, "/")
	for i, part := range parts {
		if part == "api" && i+1 < len(parts) {
			return parts[i+1]
		}
	}
	return ""
}
