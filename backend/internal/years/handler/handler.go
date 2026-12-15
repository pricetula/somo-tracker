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
	yearsSvc "somotracker/internal/years/service"
)

// Handler is the HTTP handler for the academic years domain.
type Handler struct {
	yearsSvc   *yearsSvc.Service
	schoolsSvc *schoolsSvc.Service
	cfg        *config.Config
	log        *logger.Logger
	validator  *validation.Validator
	rbacCfg    rbac.MiddlewareConfig
}

// New creates a years handler.
func New(yearsSvc *yearsSvc.Service, schoolsSvc *schoolsSvc.Service, cfg *config.Config, log *logger.Logger, rbacCfg rbac.MiddlewareConfig) *Handler {
	return &Handler{
		yearsSvc:   yearsSvc,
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

// ListAcademicYears returns all academic years for a school.
// @Summary      List academic years
// @Description  Get all academic years for a school
// @Tags         academic-years
// @Produce      json
// @Param        limit query int false "Page size"
// @Param        offset query int false "Page offset"
// @Success      200 {object} []object
// @Failure      400 {object} apperr.ErrorResponse
// @Router       /api/v1/academic-years [get]
func (h *Handler) ListAcademicYears(c fiber.Ctx) error {
	page, err := h.validator.Pagination(c, h.cfg.DefaultPageSize, h.cfg.MaxPageSize)
	if err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	years, err := h.yearsSvc.ListAcademicYears(c.Context(), schoolID, page.Limit, page.Offset)
	if err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(years)
}

// CreateAcademicYear creates a new academic year for a school.
// @Summary      Create academic year
// @Description  Create a new academic year for a school
// @Tags         academic-years
// @Accept       json
// @Produce      json
// @Param        request body object true "Academic year request"
// @Success      201 {object} object
// @Failure      400 {object} apperr.ErrorResponse
// @Router       /api/v1/academic-years [post]
func (h *Handler) CreateAcademicYear(c fiber.Ctx) error {
	if err := requireSchoolAccess(c, h.schoolsSvc); err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	var input yearsSvc.AcademicYearInput
	if err := h.validator.BindAndValidate(c, &input); err != nil {
		return err
	}

	year, err := h.yearsSvc.CreateAcademicYear(c.Context(), schoolID, input)
	if err != nil {
		return err
	}
	return c.Status(http.StatusCreated).JSON(year)
}

// UpdateAcademicYear updates an academic year.
// @Summary      Update academic year
// @Description  Update an academic year for a school
// @Tags         academic-years
// @Accept       json
// @Produce      json
// @Param        yearId path string true "Academic Year ID"
// @Param        request body object true "Academic year update request"
// @Success      200 {object} map[string]interface{}
// @Failure      400 {object} apperr.ErrorResponse
// @Router       /api/v1/academic-years/{yearId} [put]
func (h *Handler) UpdateAcademicYear(c fiber.Ctx) error {
	if err := requireSchoolAccess(c, h.schoolsSvc); err != nil {
		return err
	}

	parsedYearID, err := h.validator.UUIDParam(c, "yearId")
	if err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	var input yearsSvc.AcademicYearInput
	if err := h.validator.BindAndValidate(c, &input); err != nil {
		return err
	}

	if err := h.yearsSvc.UpdateAcademicYear(c.Context(), parsedYearID, schoolID, input); err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"ok": true})
}

// RegisterRoutes registers academic year routes under /api/v1.
func (h *Handler) RegisterRoutes(router fiber.Router) {
	router.Get("/academic-years", h.ListAcademicYears)
	router.Post("/academic-years", rbac.RequireAdmin(h.rbacCfg), h.CreateAcademicYear)
	router.Put("/academic-years/:yearId", rbac.RequireAdmin(h.rbacCfg), h.UpdateAcademicYear)
}
