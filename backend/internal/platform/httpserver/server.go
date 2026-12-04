package httpserver

import (
	"context"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/recover"

	"somotracker/internal/platform/apperr"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/metrics"
)

// Server wraps a Fiber app.
type Server struct {
	app *fiber.App
	cfg *config.Config
}

// New creates a Fiber server with default middleware.
// Uses the validated config for CORS origins instead of reading env directly.
func New(cfg *config.Config) *Server {
	app := fiber.New(fiber.Config{
		BodyLimit:    cfg.BodyLimitMB * 1024 * 1024,
		ReadTimeout:  time.Duration(cfg.ReadTimeoutSeconds) * time.Second,
		WriteTimeout: time.Duration(cfg.WriteTimeoutSeconds) * time.Second,
		IdleTimeout:  time.Duration(cfg.IdleTimeoutSeconds) * time.Second,
		ErrorHandler: func(c fiber.Ctx, err error) error {
			code := http.StatusInternalServerError
			appCode := apperr.INTERNAL_ERROR
			message := "internal error"
			fieldErrors := map[string][]string(nil)

			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
				message = e.Message
				if e.Code == http.StatusRequestEntityTooLarge {
					appCode = apperr.INVALID_REQUEST
					message = "request body exceeds the configured limit"
					fieldErrors = map[string][]string{
						"body": {"must not exceed the configured size limit"},
					}
				}
			} else if appErr, ok := err.(*apperr.Error); ok {
				switch appErr.Code {
				case apperr.INVALID_REQUEST, apperr.INVALID_EMAIL:
					code = http.StatusBadRequest
				case apperr.RATE_LIMITED:
					code = http.StatusTooManyRequests
				case apperr.UNAUTHENTICATED:
					code = http.StatusUnauthorized
				case apperr.FORBIDDEN:
					code = http.StatusForbidden
				case apperr.NOT_FOUND:
					code = http.StatusNotFound
				case apperr.CONFLICT:
					code = http.StatusConflict
				case apperr.VALIDATION_FAILED:
					code = http.StatusUnprocessableEntity
				case apperr.INVALID_TOKEN:
					code = http.StatusUnauthorized
				case apperr.BAD_GATEWAY:
					code = http.StatusBadGateway
				default:
					code = http.StatusInternalServerError
				}
				appCode = appErr.Code
				message = appErr.Message
				fieldErrors = appErr.Errors
			}

			requestID := ""
			if rid := c.Locals("requestID"); rid != nil {
				if s, ok := rid.(string); ok {
					requestID = s
				}
			}

			response := fiber.Map{
				"code":    appCode,
				"message": message,
			}
			if requestID != "" {
				response["request_id"] = requestID
			}
			if len(fieldErrors) > 0 {
				response["errors"] = fieldErrors
			}

			statusStr := strconv.Itoa(code)
			metrics.RecordHTTPError(c.Method(), c.Path(), statusStr, string(appCode))
			metrics.RecordHTTPRequest(c.Method(), c.Path(), statusStr, string(appCode))

			slog.Error("request failed", "err", err, "path", c.Path(), "status", code, "request_id", requestID)

			return c.Status(code).JSON(response)
		},
	})

	app.Use(recover.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins:     ParseOrigins(cfg.CORSOrigins),
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "Cookie"},
		AllowCredentials: cfg.CORSOrigins != "" && cfg.CORSOrigins != "*",
	}))

	return &Server{app: app, cfg: cfg}
}

// App returns the underlying Fiber app.
func (s *Server) App() *fiber.App {
	return s.app
}

// Start begins listening on the given port.
func (s *Server) Start(ctx context.Context, port string) error {
	return s.app.Listen(":" + port)
}

// Shutdown gracefully stops the server.
func (s *Server) Shutdown(ctx context.Context) error {
	return s.app.Shutdown()
}

// RequireAuth is a placeholder for authentication middleware.
func RequireAuth() fiber.Handler {
	return func(c fiber.Ctx) error {
		return c.Next()
	}
}

// TenantMiddleware is a placeholder for tenant/school context middleware.
func TenantMiddleware() fiber.Handler {
	return func(c fiber.Ctx) error {
		return c.Next()
	}
}

// CSRFMiddleware is a placeholder for CSRF protection.
func CSRFMiddleware() fiber.Handler {
	return func(c fiber.Ctx) error {
		return c.Next()
	}
}

// Public marks a route as public (no auth required).
func Public() fiber.Handler {
	return func(c fiber.Ctx) error {
		return c.Next()
	}
}

// Helper to build CORS origins from comma-separated string.
func ParseOrigins(origins string) []string {
	if origins == "" {
		return []string{"*"}
	}
	parts := strings.Split(origins, ",")
	for i, o := range parts {
		parts[i] = strings.TrimSpace(o)
	}
	return parts
}

// DefaultTimeout for HTTP operations.
const DefaultTimeout = 10 * time.Second
