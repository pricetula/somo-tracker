package validation

import (
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"somotracker/internal/platform/apperr"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/httpserver"
	"somotracker/internal/platform/logger"
)

func TestValidator_ValidateStruct_ReturnsFieldErrors(t *testing.T) {
	type request struct {
		Email  string `validate:"required,email"`
		Code   string `validate:"required,len=6,numeric"`
		Action string `validate:"required,oneof=otp_request onboard"`
	}

	err := New().ValidateStruct(&request{
		Email:  "not-an-email",
		Code:   "12",
		Action: "delete_account",
	})
	require.Error(t, err)

	var appErr *apperr.Error
	require.True(t, errors.As(err, &appErr))
	assert.Equal(t, apperr.INVALID_REQUEST, appErr.Code)
	assert.Contains(t, appErr.Errors, "email")
	assert.Contains(t, appErr.Errors, "code")
	assert.Contains(t, appErr.Errors, "action")
}

func TestValidator_ValidateStruct_ValidatesNestedStruct(t *testing.T) {
	type solution struct {
		ChallengeID string `validate:"required,uuid"`
	}
	type request struct {
		Solution *solution `validate:"omitempty"`
	}

	err := New().ValidateStruct(&request{Solution: &solution{}})
	require.Error(t, err)

	var appErr *apperr.Error
	require.True(t, errors.As(err, &appErr))
	assert.Contains(t, appErr.Errors, "solution.challenge_id")
}

func TestValidator_BindAndValidate_RejectsMalformedBody(t *testing.T) {
	app := httpserver.New(&config.Config{CORSOrigins: "*"}, logger.Default()).App()
	validator := New()

	app.Post("/", func(c fiber.Ctx) error {
		var body struct {
			Name string `validate:"required"`
		}
		if err := validator.BindAndValidate(c, &body); err != nil {
			return err
		}
		return c.SendStatus(fiber.StatusOK)
	})

	req := httptest.NewRequest(fiber.MethodPost, "/", strings.NewReader(`{"name":`))
	req.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusBadRequest, resp.StatusCode)
}

func TestValidator_BindAndValidate_RejectsNonJSONContentType(t *testing.T) {
	app := httpserver.New(&config.Config{CORSOrigins: "*"}, logger.Default()).App()
	validator := New()

	app.Post("/", func(c fiber.Ctx) error {
		var body struct {
			Name string `validate:"required"`
		}
		if err := validator.BindAndValidate(c, &body); err != nil {
			return err
		}
		return c.SendStatus(fiber.StatusOK)
	})

	req := httptest.NewRequest(fiber.MethodPost, "/", strings.NewReader(`{"name":"x"}`))
	req.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationForm)
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusBadRequest, resp.StatusCode)
}

func TestValidator_BindAndValidateList_EnforcesItemCaps(t *testing.T) {
	app := httpserver.New(&config.Config{CORSOrigins: "*"}, logger.Default()).App()
	validator := New()

	app.Post("/", func(c fiber.Ctx) error {
		var items []struct {
			Grade string `validate:"required,max=64"`
		}
		if err := validator.BindAndValidateList(c, &items, 1, 2); err != nil {
			return err
		}
		return c.SendStatus(fiber.StatusOK)
	})

	post := func(body string) int {
		req := httptest.NewRequest(fiber.MethodPost, "/", strings.NewReader(body))
		req.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
		resp, err := app.Test(req)
		require.NoError(t, err)
		return resp.StatusCode
	}

	assert.Equal(t, fiber.StatusBadRequest, post(`[]`), "empty batches are rejected")
	assert.Equal(t, fiber.StatusBadRequest, post(`[{"grade":"A"},{"grade":"B"},{"grade":"C"}]`), "oversized batches are rejected")
	assert.Equal(t, fiber.StatusBadRequest, post(`[{"grade":""}]`), "invalid items are rejected")
	assert.Equal(t, fiber.StatusOK, post(`[{"grade":"A"}]`))
}

func TestValidator_ValidateStruct_NumberTag(t *testing.T) {
	type band struct {
		MinScore string `validate:"required,number"`
	}

	err := New().ValidateStruct(&band{MinScore: "not-a-number"})
	require.Error(t, err)

	var appErr *apperr.Error
	require.True(t, errors.As(err, &appErr))
	assert.Contains(t, appErr.Errors, "min_score")
	assert.Contains(t, appErr.Errors["min_score"][0], "number")
}

func TestValidator_Pagination(t *testing.T) {
	app := httpserver.New(&config.Config{CORSOrigins: "*"}, logger.Default()).App()
	validator := New()

	app.Get("/", func(c fiber.Ctx) error {
		page, err := validator.Pagination(c, 20, 100)
		if err != nil {
			return err
		}
		return c.JSON(page)
	})

	t.Run("defaults", func(t *testing.T) {
		resp, err := app.Test(httptest.NewRequest(fiber.MethodGet, "/", nil))
		require.NoError(t, err)
		assert.Equal(t, fiber.StatusOK, resp.StatusCode)
	})

	t.Run("explicit values", func(t *testing.T) {
		resp, err := app.Test(httptest.NewRequest(fiber.MethodGet, "/?limit=50&offset=25", nil))
		require.NoError(t, err)
		assert.Equal(t, fiber.StatusOK, resp.StatusCode)
	})

	for _, query := range []string{"limit=0", "limit=101", "limit=abc", "offset=-1", "offset=abc"} {
		t.Run("rejects "+query, func(t *testing.T) {
			resp, err := app.Test(httptest.NewRequest(fiber.MethodGet, "/?"+query, nil))
			require.NoError(t, err)
			assert.Equal(t, fiber.StatusBadRequest, resp.StatusCode)
		})
	}
}

func TestValidator_UUIDParam(t *testing.T) {
	app := httpserver.New(&config.Config{CORSOrigins: "*"}, logger.Default()).App()
	validator := New()

	app.Get("/:id", func(c fiber.Ctx) error {
		parsed, err := validator.UUIDParam(c, "id")
		if err != nil {
			return err
		}
		return c.SendString(parsed.String())
	})

	validID := uuid.New()
	resp, err := app.Test(httptest.NewRequest(fiber.MethodGet, "/"+validID.String(), nil))
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)

	resp, err = app.Test(httptest.NewRequest(fiber.MethodGet, "/not-a-uuid", nil))
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusBadRequest, resp.StatusCode)
}

func TestValidator_DateRange(t *testing.T) {
	start := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, time.December, 31, 0, 0, 0, 0, time.UTC)

	require.NoError(t, DateRange(start, end))
	err := DateRange(end, start)
	require.Error(t, err)

	var appErr *apperr.Error
	require.True(t, errors.As(err, &appErr))
	assert.Contains(t, appErr.Errors, "end_date")
}
