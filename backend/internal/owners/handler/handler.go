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
	"somotracker/internal/owners/service"
)

// Handler is the HTTP handler for the owners domain.
type Handler struct {
	svc       *service.Service
	authStore store.StoreInterface
	cfg       *config.Config
	log       *logger.Logger
	validator *validation.Validator
	rbacCfg   rbac.MiddlewareConfig
}

// New creates an owners handler.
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

// ListOwners returns all owners for the current user's active school.
// @Summary      List owners
// @Description  Get a paginated list of owners for the active school
// @Tags         owners
// @Produce      json
// @Param        limit  query int false "Page size (default 20, max 100)"
// @Param        offset query int false "Page offset"
// @Success      200 {object} service.OwnerListResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Router       /api/v1/owners [get]
func (h *Handler) ListOwners(c fiber.Ctx) error {
	page, err := h.validator.Pagination(c, h.cfg.DefaultPageSize, h.cfg.MaxPageSize)
	if err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	resp, err := h.svc.ListOwners(c.Context(), schoolID, page.Limit, page.Offset)
	if err != nil {
		return err
	}

	return c.Status(http.StatusOK).JSON(resp)
}

// GetOwner returns an owner by ID.
// @Summary      Get owner by ID
// @Description  Get a single owner by ID within the active school
// @Tags         owners
// @Produce      json
// @Param        id path string true "Owner ID"
// @Success      200 {object} service.OwnerResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/owners/{id} [get]
func (h *Handler) GetOwner(c fiber.Ctx) error {
	ownerID, err := h.validator.UUIDParam(c, "id")
	if err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	resp, err := h.svc.GetOwner(c.Context(), ownerID, schoolID)
	if err != nil {
		return err
	}

	return c.Status(http.StatusOK).JSON(resp)
}

// RegisterRoutes registers owner routes under /api/v1/owners.
func (h *Handler) RegisterRoutes(owners fiber.Router) {
	// Content-Type validation applies to all owner routes.
	owners.Use(validation.ContentTypeMiddleware())

	// List owners: requires guardian role or higher.
	owners.Get("/", rbac.RequireGuardian(h.rbacCfg), h.ListOwners)

	// Get owner by ID: requires guardian role or higher.
	owners.Get("/:id", rbac.RequireGuardian(h.rbacCfg), h.GetOwner)
}
