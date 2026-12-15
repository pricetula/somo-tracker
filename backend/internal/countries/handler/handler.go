package handler

import (
	"net/http"

	"github.com/gofiber/fiber/v3"

	"somotracker/internal/countries/service"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/logger"
	"somotracker/internal/platform/validation"
)

// Handler is the HTTP handler for the countries domain.
type Handler struct {
	svc       *service.Service
	cfg       *config.Config
	log       *logger.Logger
	validator *validation.Validator
}

// New creates a countries handler.
func New(svc *service.Service, cfg *config.Config, log *logger.Logger) *Handler {
	return &Handler{
		svc:       svc,
		cfg:       cfg,
		log:       log,
		validator: validation.New(),
	}
}

// ListCountries returns all countries ordered by name.
// @Summary      List countries
// @Description  Get all countries ordered by name
// @Tags         countries
// @Produce      json
// @Param        limit query int false "Page size"
// @Param        offset query int false "Page offset"
// @Success      200 {object} service.CountryListResponse
// @Router       /api/v1/countries [get]
func (h *Handler) ListCountries(c fiber.Ctx) error {
	page, err := h.validator.Pagination(c, h.cfg.DefaultPageSize, h.cfg.MaxPageSize)
	if err != nil {
		return err
	}

	resp, err := h.svc.ListCountries(c.Context(), page.Limit, page.Offset)
	if err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(resp)
}

// RegisterRoutes registers country routes under /api/v1.
func (h *Handler) RegisterRoutes(router fiber.Router) {
	router.Get("/countries", h.ListCountries)
}
