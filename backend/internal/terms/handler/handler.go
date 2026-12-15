package handler

import (
	"net/http"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"somotracker/internal/platform/apperr"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/logger"
	"somotracker/internal/platform/rbac"
	"somotracker/internal/platform/validation"
	schoolsSvc "somotracker/internal/schools/service"
	termsSvc "somotracker/internal/terms/service"
)

// Handler is the HTTP handler for the academic terms domain.
type Handler struct {
	termsSvc   *termsSvc.Service
	schoolsSvc *schoolsSvc.Service
	cfg        *config.Config
	log        *logger.Logger
	validator  *validation.Validator
	rbacCfg    rbac.MiddlewareConfig
}

// New creates a terms handler.
func New(termsSvc *termsSvc.Service, schoolsSvc *schoolsSvc.Service, cfg *config.Config, log *logger.Logger, rbacCfg rbac.MiddlewareConfig) *Handler {
	return &Handler{
		termsSvc:   termsSvc,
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

	var input termsSvc.CreateAcademicTermInput
	if err := h.validator.BindAndValidate(c, &input); err != nil {
		return err
	}

	yearID, err := uuid.Parse(input.YearID)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid year_id")
	}

	term, err := h.termsSvc.CreateAcademicTerm(c.Context(), schoolID, yearID, input)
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

	terms, err := h.termsSvc.ListAcademicTerms(c.Context(), schoolID, yearID, page.Limit, page.Offset)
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

	var input termsSvc.UpdateAcademicTermInput
	if err := h.validator.BindAndValidate(c, &input); err != nil {
		return err
	}

	yearID, err := uuid.Parse(input.YearID)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid year_id")
	}

	if err := h.termsSvc.UpdateAcademicTerm(c.Context(), parsedTermID, schoolID, yearID, input); err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"ok": true})
}

// RegisterRoutes registers term routes under /api/v1.
func (h *Handler) RegisterRoutes(router fiber.Router) {
	router.Get("/terms", h.ListAcademicTerms)
	router.Post("/terms", rbac.RequireAdmin(h.rbacCfg), h.CreateAcademicTerm)
	router.Put("/terms/:termId", rbac.RequireAdmin(h.rbacCfg), h.UpdateAcademicTerm)
}
