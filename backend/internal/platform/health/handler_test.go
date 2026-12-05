package health

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"somotracker/internal/platform/config"
	"somotracker/internal/platform/httpserver"
	"somotracker/internal/platform/logger"
)

// stubPinger reports a fixed ping outcome.
type stubPinger struct {
	err error
}

func (s stubPinger) Ping(context.Context) error {
	return s.err
}

// newTestApp builds a Fiber app with the health routes mounted.
//
// It uses the shared HTTP server so the central error handler applies and the
// canonical error envelope is produced exactly as it is in production.
func newTestApp(db, redis Pinger) *fiber.App {
	app := httpserver.New(&config.Config{CORSOrigins: "*"}, logger.Default()).App()
	New(db, redis).RegisterRoutes(app)
	return app
}

// get performs a GET request against the app and returns the response.
func get(t *testing.T, app *fiber.App, path string) *http.Response {
	t.Helper()

	resp, err := app.Test(httptest.NewRequest(fiber.MethodGet, path, nil))
	require.NoError(t, err)
	return resp
}

// TestLivez_ReturnsCanonicalEnvelope verifies the liveness probe returns the
// canonical success envelope and does not touch dependencies.
func TestLivez_ReturnsCanonicalEnvelope(t *testing.T) {
	// Dependencies that always fail: liveness must not depend on them.
	app := newTestApp(stubPinger{err: errors.New("db down")}, stubPinger{err: errors.New("redis down")})

	resp := get(t, app, "/livez")
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var body map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	assert.Equal(t, "ok", body["code"])
	assert.Equal(t, "live", body["message"])
	assert.Contains(t, body, "errors")
}

// TestHealthz_ReturnsCanonicalEnvelope verifies the health check returns the
// canonical success envelope.
func TestHealthz_ReturnsCanonicalEnvelope(t *testing.T) {
	app := newTestApp(stubPinger{}, stubPinger{})

	resp := get(t, app, "/healthz")
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var body map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	assert.Equal(t, "ok", body["code"])
	assert.Equal(t, "healthy", body["message"])
	assert.Contains(t, body, "errors")
}

// TestReadyz_DependenciesHealthy verifies the readiness probe succeeds when
// both dependencies are reachable.
func TestReadyz_DependenciesHealthy(t *testing.T) {
	app := newTestApp(stubPinger{}, stubPinger{})

	resp := get(t, app, "/readyz")
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var body map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	assert.Equal(t, "ok", body["code"])
	assert.Equal(t, "ready", body["message"])
}

// TestReadyz_DatabaseUnavailable verifies the readiness probe fails with the
// canonical error envelope when the database is unreachable.
func TestReadyz_DatabaseUnavailable(t *testing.T) {
	app := newTestApp(stubPinger{err: errors.New("db down")}, stubPinger{})

	resp := get(t, app, "/readyz")
	require.Equal(t, http.StatusServiceUnavailable, resp.StatusCode)

	var body map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	assert.Equal(t, "service_unavailable", body["code"])
	assert.Equal(t, "database not ready", body["message"])
	assert.Contains(t, body, "errors")
}

// TestReadyz_RedisUnavailable verifies the readiness probe fails with the
// canonical error envelope when Redis is unreachable.
func TestReadyz_RedisUnavailable(t *testing.T) {
	app := newTestApp(stubPinger{}, stubPinger{err: errors.New("redis down")})

	resp := get(t, app, "/readyz")
	require.Equal(t, http.StatusServiceUnavailable, resp.StatusCode)

	var body map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	assert.Equal(t, "service_unavailable", body["code"])
	assert.Equal(t, "redis not ready", body["message"])
	assert.Contains(t, body, "errors")
}

// TestMetrics_ReturnsPrometheusText verifies the metrics endpoint serves the
// Prometheus text exposition format.
func TestMetrics_ReturnsPrometheusText(t *testing.T) {
	app := newTestApp(stubPinger{}, stubPinger{})

	resp := get(t, app, "/metrics")
	require.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Header.Get("Content-Type"), "text/plain")
}
