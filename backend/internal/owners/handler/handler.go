package handler

import (
	"encoding/base64"
	"net/http"
	"strings"
	"time"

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
// @Param        offset query int false "Page offset (used when no cursor)"
// @Param        search query string false "Search by name or email"
// @Param        sort query string false "Sort column (created_at)"
// @Param        order query string false "Sort direction (asc, desc)"
// @Param        status query string false "Filter by status (repeat for multiple, e.g. ?status=active&status=inactive)"
// @Param        cursor query string false "Cursor for keyset pagination (from next_cursor in previous response)"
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

	search := c.Query("search")

	sortBy := c.Query("sort")
	sortOrder := c.Query("order")
	validSort := map[string]bool{"created_at": true}
	if !validSort[sortBy] {
		sortBy = "created_at"
		sortOrder = "desc"
	}
	if sortOrder != "asc" && sortOrder != "desc" {
		sortOrder = "desc"
	}

	// Status filter: repeated query params, e.g. ?status=active&status=inactive.
	statuses := make([]string, 0)
	for key, value := range c.RequestCtx().QueryArgs().All() {
		if string(key) == "status" {
			statuses = append(statuses, string(value))
		}
	}
	statusParam := ""
	if len(statuses) > 0 {
		filtered := make([]string, 0, len(statuses))
		for _, s := range statuses {
			if s != "" {
				filtered = append(filtered, s)
			}
		}
		if len(filtered) > 0 {
			statusParam = strings.Join(filtered, ",")
		}
	}

	var cursorCreatedAt time.Time
	var cursorID uuid.UUID
	if cursorStr := c.Query("cursor"); cursorStr != "" {
		var err error
		cursorCreatedAt, cursorID, err = decodeCursor(cursorStr)
		if err != nil {
			return apperr.New(apperr.INVALID_REQUEST, "invalid cursor")
		}
	}

	resp, err := h.svc.ListOwners(c.Context(), schoolID, page.Limit, page.Offset, search, sortBy, sortOrder, statusParam, cursorCreatedAt, cursorID)
	if err != nil {
		return err
	}

	return c.Status(http.StatusOK).JSON(resp)
}

// decodeCursor decodes a base64-encoded cursor string into created_at and id.
// Format: base64("created_at_rfc3339|id").
func decodeCursor(cursor string) (time.Time, uuid.UUID, error) {
	raw, err := base64.StdEncoding.DecodeString(cursor)
	if err != nil {
		return time.Time{}, uuid.Nil, err
	}
	parts := strings.SplitN(string(raw), "|", 2)
	if len(parts) != 2 {
		return time.Time{}, uuid.Nil, apperr.New(apperr.INVALID_REQUEST, "invalid cursor format")
	}
	createdAt, err := time.Parse(time.RFC3339Nano, parts[0])
	if err != nil {
		return time.Time{}, uuid.Nil, err
	}
	id, err := uuid.Parse(parts[1])
	if err != nil {
		return time.Time{}, uuid.Nil, err
	}
	return createdAt, id, nil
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
