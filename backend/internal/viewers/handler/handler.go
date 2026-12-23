package handler

import (
	"net/http"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"somotracker/internal/auth/store"
	"somotracker/internal/platform/apperr"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/logger"
	"somotracker/internal/platform/rbac"
	"somotracker/internal/platform/validation"
	"somotracker/internal/viewers/service"
)

// Handler is the HTTP handler for the viewers domain.
type Handler struct {
	svc       *service.Service
	authStore store.StoreInterface
	cfg       *config.Config
	log       *logger.Logger
	validator *validation.Validator
	rbacCfg   rbac.MiddlewareConfig
}

// New creates a viewers handler.
func New(svc *service.Service, authStore store.StoreInterface, cfg *config.Config, log *logger.Logger, rbacCfg rbac.MiddlewareConfig) *Handler {
	return &Handler{
		svc:       svc,
		authStore: authStore,
		cfg:       cfg,
		log:       log,
		validator: validation.New(),
		rbacCfg:   rbacCfg,
	}
}

// getActiveSchoolID returns the active school ID from the session context.
func getActiveSchoolID(c fiber.Ctx) (uuid.UUID, error) {
	schoolIDValue := c.Locals("activeSchoolID")
	if schoolIDValue == nil {
		return uuid.Nil, apperr.New(apperr.INVALID_REQUEST, "no active school in session")
	}
	schoolIDString, ok := schoolIDValue.(string)
	if !ok {
		return uuid.Nil, apperr.New(apperr.INVALID_REQUEST, "invalid active school ID")
	}
	schoolID, err := uuid.Parse(schoolIDString)
	if err != nil {
		return uuid.Nil, apperr.New(apperr.INVALID_REQUEST, "invalid active school ID")
	}
	return schoolID, nil
}

// ListViewers returns all viewers for the current user's active school.
// @Summary      List viewers
// @Description  Get a paginated list of viewers for the active school
// @Tags         viewers
// @Produce      json
// @Param        limit  query int false "Page size (default 20, max 100)"
// @Param        offset query int false "Page offset"
// @Success      200 {object} service.ViewerListResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Router       /api/v1/viewers [get]
func (h *Handler) ListViewers(c fiber.Ctx) error {
	page, err := h.validator.Pagination(c, h.cfg.DefaultPageSize, h.cfg.MaxPageSize)
	if err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	resp, err := h.svc.ListViewers(c.Context(), schoolID, page.Limit, page.Offset)
	if err != nil {
		return err
	}

	return c.Status(http.StatusOK).JSON(resp)
}

// GetViewer returns a viewer by ID.
// @Summary      Get viewer by ID
// @Description  Get a single viewer by ID within the active school
// @Tags         viewers
// @Produce      json
// @Param        id path string true "Viewer ID"
// @Success      200 {object} service.ViewerResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/viewers/{id} [get]
func (h *Handler) GetViewer(c fiber.Ctx) error {
	viewerID, err := h.validator.UUIDParam(c, "id")
	if err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	resp, err := h.svc.GetViewer(c.Context(), viewerID, schoolID)
	if err != nil {
		return err
	}

	return c.Status(http.StatusOK).JSON(resp)
}

// RegisterRoutes registers viewer routes under /api/v1/viewers.
func (h *Handler) RegisterRoutes(viewers fiber.Router) {
	// Content-Type validation applies to all viewer routes.
	viewers.Use(validation.ContentTypeMiddleware())

	// List viewers: requires viewer role or higher.
	viewers.Get("/", rbac.RequireViewer(h.rbacCfg), h.ListViewers)

	// Get viewer by ID: requires viewer role or higher.
	viewers.Get("/:id", rbac.RequireViewer(h.rbacCfg), h.GetViewer)
}
