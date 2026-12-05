// Package health provides the internal liveness, readiness, and metrics
// endpoints. These endpoints are part of the internal API inventory even
// though they are not public frontend endpoints.
package health

import (
	"context"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/common/expfmt"

	"somotracker/internal/platform/apperr"
)

// readinessTimeout bounds the dependency checks performed by the readiness probe.
const readinessTimeout = 2 * time.Second

// Pinger reports whether a dependency is reachable.
type Pinger interface {
	Ping(ctx context.Context) error
}

// HealthResponse is the canonical response body of the health endpoints.
type HealthResponse struct {
	Code    string              `json:"code" example:"ok"`
	Message string              `json:"message" example:"healthy"`
	Errors  map[string][]string `json:"errors"`
}

// Handler serves the internal health and metrics endpoints.
type Handler struct {
	db    Pinger
	redis Pinger
}

// New creates a health handler bound to the dependencies it probes.
func New(db, redis Pinger) *Handler {
	return &Handler{db: db, redis: redis}
}

// RegisterRoutes mounts the internal health and metrics endpoints.
//
// These live outside the versioned API group because they are operational
// endpoints rather than part of the public API surface.
func (h *Handler) RegisterRoutes(router fiber.Router) {
	router.Get("/livez", h.Livez)
	router.Get("/healthz", h.Healthz)
	router.Get("/readyz", h.Readyz)
	router.Get("/metrics", h.Metrics)
}

// Livez reports process liveness.
//
// @Summary      Liveness probe
// @Description  Reports that the process is running. Performs no dependency checks.
// @Tags         health
// @Produce      json
// @Success      200 {object} HealthResponse
// @Router       /livez [get]
func (h *Handler) Livez(c fiber.Ctx) error {
	return c.Status(http.StatusOK).JSON(HealthResponse{
		Code:    "ok",
		Message: "live",
		Errors:  map[string][]string{},
	})
}

// Healthz reports that the process is serving requests.
//
// @Summary      Health check
// @Description  Reports that the process is healthy. Performs no dependency checks.
// @Tags         health
// @Produce      json
// @Success      200 {object} HealthResponse
// @Router       /healthz [get]
func (h *Handler) Healthz(c fiber.Ctx) error {
	return c.Status(http.StatusOK).JSON(HealthResponse{
		Code:    "ok",
		Message: "healthy",
		Errors:  map[string][]string{},
	})
}

// Readyz reports dependency readiness.
//
// @Summary      Readiness probe
// @Description  Reports whether the database and Redis dependencies are reachable.
// @Tags         health
// @Produce      json
// @Success      200 {object} HealthResponse
// @Failure      503 {object} apperr.ErrorResponse
// @Router       /readyz [get]
func (h *Handler) Readyz(c fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.Context(), readinessTimeout)
	defer cancel()

	if err := h.db.Ping(ctx); err != nil {
		return apperr.New(apperr.SERVICE_UNAVAILABLE, "database not ready")
	}
	if err := h.redis.Ping(ctx); err != nil {
		return apperr.New(apperr.SERVICE_UNAVAILABLE, "redis not ready")
	}

	return c.Status(http.StatusOK).JSON(HealthResponse{
		Code:    "ok",
		Message: "ready",
		Errors:  map[string][]string{},
	})
}

// Metrics exposes Prometheus metrics for the API process.
//
// @Summary      Prometheus metrics
// @Description  Exposes Prometheus metrics for the API process in text format.
// @Tags         health
// @Produce      plain
// @Success      200 {string} string
// @Router       /metrics [get]
func (h *Handler) Metrics(c fiber.Ctx) error {
	c.Set(fiber.HeaderContentType, "text/plain; version=0.0.4; charset=utf-8")

	metricFamilies, err := prometheus.DefaultGatherer.Gather()
	if err != nil {
		return apperr.Wrap(apperr.INTERNAL_ERROR, "failed to gather metrics", err)
	}
	for _, mf := range metricFamilies {
		if _, err := expfmt.MetricFamilyToText(c.Response().BodyWriter(), mf); err != nil {
			return apperr.Wrap(apperr.INTERNAL_ERROR, "failed to write metrics", err)
		}
	}
	return nil
}
