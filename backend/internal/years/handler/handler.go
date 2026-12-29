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
	"somotracker/internal/years/service"
)

// Handler is the HTTP handler for the academic years domain.
type Handler struct {
	service   *service.Service
	schoolsSvc *schoolsSvc.Service
	cfg        *config.Config
	log        *logger.Logger
	validator  *validation.Validator
	rbacCfg    rbac.MiddlewareConfig
}

// New creates a years handler.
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

	years, err := h.service.ListAcademicYears(c.Context(), schoolID, page.Limit, page.Offset)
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

	var input service.AcademicYearInput
	if err := h.validator.BindAndValidate(c, &input); err != nil {
		return err
	}

	year, err := h.service.CreateAcademicYear(c.Context(), schoolID, input)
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

	var input service.AcademicYearInput
	if err := h.validator.BindAndValidate(c, &input); err != nil {
		return err
	}

	if err := h.service.UpdateAcademicYear(c.Context(), parsedYearID, schoolID, input); err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"ok": true})
}

// GetActiveAcademicYear returns the single active academic year for a school.
// @Summary      Get active academic year
// @Description  Get the currently active academic year for the school
// @Tags         academic-years
// @Produce      json
// @Success      200 {object} object
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/academic-years/active [get]
func (h *Handler) GetActiveAcademicYear(c fiber.Ctx) error {
	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	year, err := h.service.GetActiveAcademicYear(c.Context(), schoolID)
	if err != nil {
		return err
	}

	return c.Status(http.StatusOK).JSON(year)
}

// GetAcademicYear returns an academic year by ID.
// @Summary      Get academic year by ID
// @Description  Get a single academic year by ID
// @Tags         academic-years
// @Produce      json
// @Param        yearId path string true "Academic Year ID"
// @Success      200 {object} object
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/academic-years/{yearId} [get]
func (h *Handler) GetAcademicYear(c fiber.Ctx) error {
	parsedYearID, err := h.validator.UUIDParam(c, "yearId")
	if err != nil {
		return err
	}

	year, err := h.service.GetAcademicYearByID(c.Context(), parsedYearID)
	if err != nil {
		if err == sql.ErrNoRows {
			return apperr.New(apperr.NOT_FOUND, "academic year not found")
		}
		return err
	}

	return c.Status(http.StatusOK).JSON(&service.AcademicYearResponse{
		ID:        year.ID.String(),
		SchoolID:  year.SchoolID.String(),
		YearLabel: year.YearLabel,
		StartDate: year.StartDate.Format("2006-01-02"),
		EndDate:   year.EndDate.Format("2006-01-02"),
		IsActive:  year.IsActive,
		IsLocked:  year.IsLocked,
		CreatedAt: year.CreatedAt,
		UpdatedAt: year.UpdatedAt,
	})
}

// LockAcademicYear locks an academic year.
// @Summary      Lock academic year
// @Description  Lock an academic year making it read-only
// @Tags         academic-years
// @Produce      json
// @Param        yearId path string true "Academic Year ID"
// @Success      200 {object} map[string]interface{}
// @Failure      404 {object} apperr.ErrorResponse
// @Failure      412 {object} apperr.ErrorResponse
// @Router       /api/v1/academic-years/{yearId}/lock [patch]
func (h *Handler) LockAcademicYear(c fiber.Ctx) error {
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

	if err := h.service.LockAcademicYear(c.Context(), parsedYearID, schoolID); err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"ok": true})
}

// UnlockAcademicYear unlocks an academic year.
// @Summary      Unlock academic year
// @Description  Unlock an academic year to allow modifications
// @Tags         academic-years
// @Produce      json
// @Param        yearId path string true "Academic Year ID"
// @Success      200 {object} map[string]interface{}
// @Failure      404 {object} apperr.ErrorResponse
// @Failure      412 {object} apperr.ErrorResponse
// @Router       /api/v1/academic-years/{yearId}/unlock [patch]
func (h *Handler) UnlockAcademicYear(c fiber.Ctx) error {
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

	if err := h.service.UnlockAcademicYear(c.Context(), parsedYearID, schoolID); err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"ok": true})
}

// RegisterRoutes registers academic year routes under /api/v1.
func (h *Handler) RegisterRoutes(router fiber.Router) {
	router.Get("/", h.ListAcademicYears)
	router.Get("/active", rbac.RequireGuardian(h.rbacCfg), h.GetActiveAcademicYear)
	router.Get("/:yearId", rbac.RequireGuardian(h.rbacCfg), h.GetAcademicYear)
	router.Post("/", rbac.RequireAdmin(h.rbacCfg), h.CreateAcademicYear)
	router.Put("/:yearId", rbac.RequireAdmin(h.rbacCfg), h.UpdateAcademicYear)
	router.Patch("/:yearId/lock", rbac.RequireAdmin(h.rbacCfg), h.LockAcademicYear)
	router.Patch("/:yearId/unlock", rbac.RequireAdmin(h.rbacCfg), h.UnlockAcademicYear)
}
