package handler

import (
	"net/http"

	"github.com/gofiber/fiber/v3"

	"somotracker/internal/platform/config"
	"somotracker/internal/platform/logger"
	"somotracker/internal/platform/validation"
	"somotracker/internal/systems/service"
)

// Handler is the HTTP handler for the education systems domain.
type Handler struct {
	svc       *service.Service
	cfg       *config.Config
	log       *logger.Logger
	validator *validation.Validator
}

// New creates a systems handler.
func New(svc *service.Service, cfg *config.Config, log *logger.Logger) *Handler {
	return &Handler{
		svc:       svc,
		cfg:       cfg,
		log:       log,
		validator: validation.New(),
	}
}

// ListEducationSystems returns all education systems with country info.
// @Summary      List education systems
// @Description  Get all education systems with country info
// @Tags         systems
// @Produce      json
// @Param        limit query int false "Page size"
// @Param        offset query int false "Page offset"
// @Success      200 {object} service.EducationSystemListResponse
// @Router       /api/v1/systems [get]
func (h *Handler) ListEducationSystems(c fiber.Ctx) error {
	page, err := h.validator.Pagination(c, h.cfg.DefaultPageSize, h.cfg.MaxPageSize)
	if err != nil {
		return err
	}

	resp, err := h.svc.ListEducationSystems(c.Context(), page.Limit, page.Offset)
	if err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(resp)
}

// GetEducationSystem returns a single education system with all its details.
// @Summary      Get education system
// @Description  Get a single education system with levels, bands, subjects, and terms
// @Tags         systems
// @Produce      json
// @Param        id path string true "Education system ID"
// @Success      200 {object} service.EducationSystemResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/systems/{id} [get]
func (h *Handler) GetEducationSystem(c fiber.Ctx) error {
	systemID, err := h.validator.UUIDParam(c, "id")
	if err != nil {
		return err
	}

	resp, err := h.svc.GetEducationSystem(c.Context(), systemID)
	if err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(resp)
}

// RegisterRoutes registers system routes under /api/v1.
func (h *Handler) RegisterRoutes(router fiber.Router) {
	router.Get("/systems", h.ListEducationSystems)
	router.Get("/systems/:id", h.GetEducationSystem)
}
