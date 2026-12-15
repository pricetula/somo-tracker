package versioning

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDeprecationMiddleware_ActiveVersion(t *testing.T) {
	r := NewRegistry()
	r.Register("v1", StatusActive, nil, nil)

	m := NewDeprecationMiddleware(r)
	app := fiber.New()
	app.Use(m.Handler())
	app.Get("/api/v1/test", func(c fiber.Ctx) error {
		return c.SendString("ok")
	})

	resp, err := app.Test(httptest.NewRequest(fiber.MethodGet, "/api/v1/test", nil))
	require.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
	assert.Equal(t, "", resp.Header.Get(DeprecationHeader))
	assert.Equal(t, "", resp.Header.Get(SunsetHeader))
}

func TestDeprecationMiddleware_DeprecatedVersion(t *testing.T) {
	r := NewRegistry()
	sunset := time.Now().Add(180 * 24 * time.Hour)
	r.Register("v1", StatusDeprecated, nil, &sunset)

	m := NewDeprecationMiddleware(r)
	app := fiber.New()
	app.Use(m.Handler())
	app.Get("/api/v1/test", func(c fiber.Ctx) error {
		return c.SendString("ok")
	})

	resp, err := app.Test(httptest.NewRequest(fiber.MethodGet, "/api/v1/test", nil))
	require.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
	assert.Equal(t, "true", resp.Header.Get(DeprecationHeader))
	assert.Equal(t, sunset.Format(time.RFC1123), resp.Header.Get(SunsetHeader))
}

func TestDeprecationMiddleware_UnknownVersion(t *testing.T) {
	r := NewRegistry()
	r.Register("v1", StatusActive, nil, nil)

	m := NewDeprecationMiddleware(r)
	app := fiber.New()
	app.Use(m.Handler())
	app.Get("/api/v99/test", func(c fiber.Ctx) error {
		return c.SendString("ok")
	})

	resp, err := app.Test(httptest.NewRequest(fiber.MethodGet, "/api/v99/test", nil))
	require.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
	assert.Equal(t, "", resp.Header.Get(DeprecationHeader))
	assert.Equal(t, "", resp.Header.Get(SunsetHeader))
}

func TestDeprecationMiddleware_NonAPIPath(t *testing.T) {
	r := NewRegistry()
	r.Register("v1", StatusDeprecated, nil, nil)

	m := NewDeprecationMiddleware(r)
	app := fiber.New()
	app.Use(m.Handler())
	app.Get("/healthz", func(c fiber.Ctx) error {
		return c.SendString("ok")
	})

	resp, err := app.Test(httptest.NewRequest(fiber.MethodGet, "/healthz", nil))
	require.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
	assert.Equal(t, "", resp.Header.Get(DeprecationHeader))
	assert.Equal(t, "", resp.Header.Get(SunsetHeader))
}
