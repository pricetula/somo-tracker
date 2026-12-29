package handler

import (
	"database/sql"
	"net/http"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"somotracker/internal/platform/apperr"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/logger"
	"somotracker/internal/platform/rbac"
	"somotracker/internal/platform/validation"
	schoolsSvc "somotracker/internal/schools/service"
	"somotracker/internal/terms/service"
)

// Handler is the HTTP handler for the academic terms domain.
type Handler struct {
	service   *service.Service
	schoolsSvc *schoolsSvc.Service
	cfg        *config.Config
	log        *logger.Logger
	validator  *validation.Validator
	rbacCfg    rbac.MiddlewareConfig
}

// New creates a terms handler.
func New(service *service.Service, schoolsSvc *schoolsSvc.Service, cfg *config.Config, log *logger.Logger, rbacCfg rbac.MiddlewareConfig) *Handler {
	return &Handler{
		service:   service,
		schoolsSvc: schoolsSvc,
		cfg:        cfg,
		log:        log,
		validator:  validation.New(),
		rbacCfg:    rbacCfg,
	}
}

// getActiveSchoolID returns the active school ID from the session context.
// Returns an error if no active school is set.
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

// getUserID returns the user ID from the session context.
func getUserID(c fiber.Ctx) (uuid.UUID, error) {
	userIDValue := c.Locals("userID")
	if userIDValue == nil {
		return uuid.Nil, apperr.New(apperr.UNAUTHENTICATED, "user not authenticated")
	}
	userIDString, ok := userIDValue.(string)
	if !ok {
		return uuid.Nil, apperr.New(apperr.INVALID_REQUEST, "invalid user ID")
	}
	userID, err := uuid.Parse(userIDString)
	if err != nil {
		return uuid.Nil, apperr.New(apperr.INVALID_REQUEST, "invalid user ID")
	}
	return userID, nil
}

// requireSchoolAccess verifies the authenticated user has an active membership
// on the active school. Used for BFLA protection on mutation endpoints.
func requireSchoolAccess(c fiber.Ctx, schoolsSvc *schoolsSvc.Service) error {
	userID, err := getUserID(c)
	if err != nil {
		return err
	}
	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}
	return schoolsSvc.CheckSchoolAccess(c.Context(), userID, schoolID)
}

// CreateAcademicTerm creates a new academic term for a school.
// @Summary      Create academic term
// @Description  Create a new academic term for a school
// @Tags         terms
// @Accept       json
// @Produce      json
// @Param        request body object true "Academic term request"
// @Success      201 {object} object
// @Failure      400 {object} apperr.ErrorResponse
// @Router       /api/v1/terms [post]
func (h *Handler) CreateAcademicTerm(c fiber.Ctx) error {
	if err := requireSchoolAccess(c, h.schoolsSvc); err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	var input service.CreateAcademicTermInput
	if err := h.validator.BindAndValidate(c, &input); err != nil {
		return err
	}

	yearID, err := uuid.Parse(input.YearID)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid year_id")
	}

	term, err := h.service.CreateAcademicTerm(c.Context(), schoolID, yearID, input)
	if err != nil {
		return err
	}
	return c.Status(http.StatusCreated).JSON(term)
}

// ListAcademicTerms returns all academic terms for a school and year.
// @Summary      List academic terms
// @Description  Get all academic terms for a school and year
// @Tags         terms
// @Produce      json
// @Param        yearId query string true "Academic Year ID"
// @Param        limit query int false "Page size"
// @Param        offset query int false "Page offset"
// @Success      200 {object} []object
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/terms [get]
func (h *Handler) ListAcademicTerms(c fiber.Ctx) error {
	page, err := h.validator.Pagination(c, h.cfg.DefaultPageSize, h.cfg.MaxPageSize)
	if err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	yearIDStr := c.Query("yearId")
	if yearIDStr == "" {
		return apperr.New(apperr.INVALID_REQUEST, "yearId is required")
	}

	yearID, err := uuid.Parse(yearIDStr)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid yearId")
	}

	terms, err := h.service.ListAcademicTerms(c.Context(), schoolID, yearID, page.Limit, page.Offset)
	if err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(terms)
}

// UpdateAcademicTerm updates an academic term.
// @Summary      Update academic term
// @Description  Update an academic term for a school
// @Tags         terms
// @Accept       json
// @Produce      json
// @Param        termId path string true "Term ID"
// @Param        request body object true "Academic term update request"
// @Success      200 {object} map[string]interface{}
// @Failure      400 {object} apperr.ErrorResponse
// @Router       /api/v1/terms/{termId} [put]
func (h *Handler) UpdateAcademicTerm(c fiber.Ctx) error {
	if err := requireSchoolAccess(c, h.schoolsSvc); err != nil {
		return err
	}

	parsedTermID, err := h.validator.UUIDParam(c, "termId")
	if err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	var input service.UpdateAcademicTermInput
	if err := h.validator.BindAndValidate(c, &input); err != nil {
		return err
	}

	yearID, err := uuid.Parse(input.YearID)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid year_id")
	}

	if err := h.service.UpdateAcademicTerm(c.Context(), parsedTermID, schoolID, yearID, input); err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"ok": true})
}

// GetActiveAcademicTerm returns the active academic term for a school and year.
// @Summary      Get active academic term
// @Description  Get the currently active academic term for the school
// @Tags         terms
// @Produce      json
// @Success      200 {object} object
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/terms/current [get]
func (h *Handler) GetActiveAcademicTerm(c fiber.Ctx) error {
	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	yearIDStr := c.Query("yearId")
	if yearIDStr == "" {
		return apperr.New(apperr.INVALID_REQUEST, "yearId is required")
	}
	yearID, err := uuid.Parse(yearIDStr)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid yearId")
	}

	term, err := h.service.GetActiveAcademicTerm(c.Context(), schoolID, yearID)
	if err != nil {
		return err
	}

	return c.Status(http.StatusOK).JSON(term)
}

// GetAcademicTerm returns an academic term by ID.
// @Summary      Get academic term by ID
// @Description  Get a single academic term by ID
// @Tags         terms
// @Produce      json
// @Param        termId path string true "Academic Term ID"
// @Success      200 {object} object
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/terms/{termId} [get]
func (h *Handler) GetAcademicTerm(c fiber.Ctx) error {
	parsedTermID, err := h.validator.UUIDParam(c, "termId")
	if err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	term, err := h.service.GetAcademicTermByID(c.Context(), parsedTermID, schoolID)
	if err != nil {
		if err == sql.ErrNoRows {
			return apperr.New(apperr.NOT_FOUND, "academic term not found")
		}
		return err
	}

	return c.Status(http.StatusOK).JSON(term)
}

// LockAcademicTerm locks an academic term.
// @Summary      Lock academic term
// @Description  Lock an academic term making it read-only
// @Tags         terms
// @Produce      json
// @Param        termId path string true "Academic Term ID"
// @Success      200 {object} map[string]interface{}
// @Failure      404 {object} apperr.ErrorResponse
// @Failure      412 {object} apperr.ErrorResponse
// @Router       /api/v1/terms/{termId}/lock [patch]
func (h *Handler) LockAcademicTerm(c fiber.Ctx) error {
	if err := requireSchoolAccess(c, h.schoolsSvc); err != nil {
		return err
	}

	parsedTermID, err := h.validator.UUIDParam(c, "termId")
	if err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	if err := h.service.LockAcademicTerm(c.Context(), parsedTermID, schoolID); err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"ok": true})
}

// UnlockAcademicTerm unlocks an academic term.
// @Summary      Unlock academic term
// @Description  Unlock an academic term to allow modifications
// @Tags         terms
// @Produce      json
// @Param        termId path string true "Academic Term ID"
// @Success      200 {object} map[string]interface{}
// @Failure      404 {object} apperr.ErrorResponse
// @Failure      412 {object} apperr.ErrorResponse
// @Router       /api/v1/terms/{termId}/unlock [patch]
func (h *Handler) UnlockAcademicTerm(c fiber.Ctx) error {
	if err := requireSchoolAccess(c, h.schoolsSvc); err != nil {
		return err
	}

	parsedTermID, err := h.validator.UUIDParam(c, "termId")
	if err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	if err := h.service.UnlockAcademicTerm(c.Context(), parsedTermID, schoolID); err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"ok": true})
}

// RegisterRoutes registers term routes under /api/v1.
func (h *Handler) RegisterRoutes(router fiber.Router) {
	router.Get("/", h.ListAcademicTerms)
	router.Get("/current", rbac.RequireGuardian(h.rbacCfg), h.GetActiveAcademicTerm)
	router.Get("/:termId", rbac.RequireGuardian(h.rbacCfg), h.GetAcademicTerm)
	router.Post("/", rbac.RequireAdmin(h.rbacCfg), h.CreateAcademicTerm)
	router.Put("/:termId", rbac.RequireAdmin(h.rbacCfg), h.UpdateAcademicTerm)
	router.Patch("/:termId/lock", rbac.RequireAdmin(h.rbacCfg), h.LockAcademicTerm)
	router.Patch("/:termId/unlock", rbac.RequireAdmin(h.rbacCfg), h.UnlockAcademicTerm)
}
