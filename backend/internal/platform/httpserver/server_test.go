package httpserver

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"somotracker/internal/platform/config"
	"somotracker/internal/platform/logger"
)

func TestNew_ConfiguresResourceLimits(t *testing.T) {
	cfg := &config.Config{
		CORSOrigins:         "*",
		BodyLimitMB:         2,
		ReadTimeoutSeconds:  11,
		WriteTimeoutSeconds: 12,
		IdleTimeoutSeconds:  13,
	}

	app := New(cfg, logger.Default()).App()
	appConfig := app.Config()

	assert.Equal(t, 2*1024*1024, appConfig.BodyLimit)
	assert.Equal(t, 11*time.Second, appConfig.ReadTimeout)
	assert.Equal(t, 12*time.Second, appConfig.WriteTimeout)
	assert.Equal(t, 13*time.Second, appConfig.IdleTimeout)
}

func TestNew_RejectsOversizedBody(t *testing.T) {
	cfg := &config.Config{
		CORSOrigins:         "*",
		BodyLimitMB:         1,
		ReadTimeoutSeconds:  30,
		WriteTimeoutSeconds: 30,
		IdleTimeoutSeconds:  60,
	}

	app := New(cfg, logger.Default()).App()
	app.Post("/", func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusNoContent)
	})

	req := httptest.NewRequest(fiber.MethodPost, "/", strings.NewReader(strings.Repeat("x", (1024*1024)+1)))
	req.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	resp, err := app.Test(req)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "body size exceeds the given limit")
	assert.Nil(t, resp)
}

func TestNew_BodyLimitErrorUsesCanonicalEnvelope(t *testing.T) {
	cfg := &config.Config{
		CORSOrigins:         "*",
		BodyLimitMB:         1,
		ReadTimeoutSeconds:  30,
		WriteTimeoutSeconds: 30,
		IdleTimeoutSeconds:  60,
	}

	app := New(cfg, logger.Default()).App()
	app.Get("/", func(c fiber.Ctx) error {
		return fiber.ErrRequestEntityTooLarge
	})

	resp, err := app.Test(httptest.NewRequest(fiber.MethodGet, "/", nil))
	require.NoError(t, err)
	require.Equal(t, http.StatusRequestEntityTooLarge, resp.StatusCode)

	var body map[string]interface{}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	assert.Equal(t, "invalid_request", body["code"])
	assert.Contains(t, body, "errors")
}
