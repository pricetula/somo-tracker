package handler

import (
	"database/sql"
	"errors"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"somotracker/internal/education/service"
	"somotracker/internal/platform/apperr"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/logger"
	"somotracker/internal/platform/rbac"
	"somotracker/internal/platform/validation"
)

// Handler is the HTTP handler for the education domain.
type Handler struct {
	svc       *service.Service
	cfg       *config.Config
	log       *logger.Logger
	validator *validation.Validator
	rbacCfg   rbac.MiddlewareConfig
}

// New creates an education handler.
func New(svc *service.Service, cfg *config.Config, log *logger.Logger, rbacCfg rbac.MiddlewareConfig) *Handler {
	return &Handler{
		svc:       svc,
		cfg:       cfg,
		log:       log,
		validator: validation.New(),
		rbacCfg:   rbacCfg,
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
func requireSchoolAccess(c fiber.Ctx, svc *service.Service) error {
	userID, err := getUserID(c)
	if err != nil {
		return err
	}
	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}
	return svc.CheckSchoolAccess(c.Context(), userID, schoolID)
}

// @Summary      List countries
// @Description  Get all countries ordered by name
// @Tags         education
// @Produce      json
// @Param        limit query int false "Page size"
// @Param        offset query int false "Page offset"
// @Success      200 {object} service.CountryListResponse
// @Router       /api/v1/education/countries [get]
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

// @Summary      List education systems
// @Description  Get all education systems with country info
// @Tags         education
// @Produce      json
// @Param        limit query int false "Page size"
// @Param        offset query int false "Page offset"
// @Success      200 {object} service.EducationSystemListResponse
// @Router       /api/v1/education/systems [get]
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

// @Summary      Get education system
// @Description  Get a single education system with levels, bands, subjects, and terms
// @Tags         education
// @Produce      json
// @Param        id path string true "Education system ID"
// @Success      200 {object} service.EducationSystemResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/education/systems/{id} [get]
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

// @Summary      List schools
// @Description  Get all schools for the current user
// @Tags         schools
// @Produce      json
// @Param        limit query int false "Page size"
// @Param        offset query int false "Page offset"
// @Success      200 {object} service.SchoolListResponse
// @Router       /api/v1/education/schools [get]
func (h *Handler) ListSchools(c fiber.Ctx) error {
	page, err := h.validator.Pagination(c, h.cfg.DefaultPageSize, h.cfg.MaxPageSize)
	if err != nil {
		return err
	}
	userID, err := getUserID(c)
	if err != nil {
		return err
	}

	resp, err := h.svc.GetSchools(c.Context(), userID, page.Limit, page.Offset)
	if err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(resp)
}

// @Summary      Get school configuration
// @Description  Get the active school with its full configuration
// @Tags         schools
// @Produce      json
// @Success      200 {object} service.SchoolConfigResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/education/schools/config [get]
func (h *Handler) GetSchool(c fiber.Ctx) error {
	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	resp, err := h.svc.GetSchoolConfig(c.Context(), schoolID)
	if err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(resp)
}

// @Summary      Update school
// @Description  Update basic school information for the active school
// @Tags         schools
// @Accept       json
// @Produce      json
// @Param        request body object true "School update request"
// @Success      200 {object} map[string]interface{}
// @Failure      400 {object} apperr.ErrorResponse
// @Router       /api/v1/education/schools/config [put]
func (h *Handler) UpdateSchool(c fiber.Ctx) error {
	if err := requireSchoolAccess(c, h.svc); err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	type UpdateSchoolRequest struct {
		Name                  string `json:"name" validate:"required,max=255"`
		SchoolType            string `json:"school_type,omitempty" validate:"omitempty,max=64"`
		LanguageOfInstruction string `json:"language_of_instruction,omitempty" validate:"omitempty,max=64"`
	}
	var req UpdateSchoolRequest
	if err := h.validator.BindAndValidate(c, &req); err != nil {
		return err
	}

	if err := h.svc.UpdateSchool(c.Context(), schoolID, req.Name, req.SchoolType, req.LanguageOfInstruction); err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"ok": true})
}

// @Summary      Update grading bands
// @Description  Update grading bands for the active school's grading scale
// @Tags         schools
// @Accept       json
// @Produce      json
// @Param        request body []service.GradingBandInput true "Grading bands"
// @Success      200 {object} map[string]interface{}
// @Failure      400 {object} apperr.ErrorResponse
// @Router       /api/v1/education/schools/grading-bands [put]
func (h *Handler) UpdateSchoolGradingBands(c fiber.Ctx) error {
	if err := requireSchoolAccess(c, h.svc); err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	var bands []service.GradingBandInput
	if err := h.validator.BindAndValidateList(c, &bands, 1, h.cfg.MaxBatchSize); err != nil {
		return err
	}

	if err := h.svc.UpdateSchoolGradingBands(c.Context(), schoolID, bands); err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"ok": true})
}

// @Summary      Get school subjects
// @Description  Get all active subjects for the active school
// @Tags         schools
// @Produce      json
// @Param        limit query int false "Page size"
// @Param        offset query int false "Page offset"
// @Success      200 {object} []service.SchoolSubjectResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/education/schools/subjects [get]
func (h *Handler) GetSchoolSubjects(c fiber.Ctx) error {
	page, err := h.validator.Pagination(c, h.cfg.DefaultPageSize, h.cfg.MaxPageSize)
	if err != nil {
		return err
	}
	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	subjects, err := h.svc.GetSchoolSubjects(c.Context(), schoolID, page.Limit, page.Offset)
	if err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(subjects)
}

// @Summary      Upsert school subject
// @Description  Create or update a school subject for the active school
// @Tags         schools
// @Accept       json
// @Produce      json
// @Param        request body service.SchoolSubjectInput true "School subject"
// @Success      200 {object} map[string]interface{}
// @Failure      400 {object} apperr.ErrorResponse
// @Router       /api/v1/education/schools/subjects [put]
func (h *Handler) UpsertSchoolSubject(c fiber.Ctx) error {
	if err := requireSchoolAccess(c, h.svc); err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	var subj service.SchoolSubjectInput
	if err := h.validator.BindAndValidate(c, &subj); err != nil {
		return err
	}

	if err := h.svc.UpdateSchoolSubjects(c.Context(), schoolID, []service.SchoolSubjectInput{subj}); err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"ok": true})
}

// @Summary      List academic years
// @Description  Get all academic years for the active school
// @Tags         schools
// @Produce      json
// @Param        limit query int false "Page size"
// @Param        offset query int false "Page offset"
// @Success      200 {object} []service.AcademicYearResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/education/schools/academic-years [get]
func (h *Handler) ListAcademicYears(c fiber.Ctx) error {
	page, err := h.validator.Pagination(c, h.cfg.DefaultPageSize, h.cfg.MaxPageSize)
	if err != nil {
		return err
	}
	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	years, err := h.svc.ListAcademicYears(c.Context(), schoolID, page.Limit, page.Offset)
	if err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(years)
}

// @Summary      Create academic year
// @Description  Create a new academic year for the active school
// @Tags         schools
// @Accept       json
// @Produce      json
// @Param        request body object true "Academic year request"
// @Success      201 {object} service.AcademicYearResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Router       /api/v1/education/schools/academic-years [post]
func (h *Handler) CreateAcademicYear(c fiber.Ctx) error {
	if err := requireSchoolAccess(c, h.svc); err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	type CreateAcademicYearRequest struct {
		YearLabel string `json:"year_label" validate:"required,max=64"`
		StartDate string `json:"start_date" validate:"required,datetime=2006-01-02"`
		EndDate   string `json:"end_date" validate:"required,datetime=2006-01-02"`
		IsActive  bool   `json:"is_active"`
	}
	var req CreateAcademicYearRequest
	if err := h.validator.BindAndValidate(c, &req); err != nil {
		return err
	}

	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid start_date")
	}
	endDate, err := time.Parse("2006-01-02", req.EndDate)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid end_date")
	}
	if err := validation.DateRange(startDate, endDate); err != nil {
		return err
	}

	year, err := h.svc.CreateAcademicYear(c.Context(), schoolID, req.YearLabel, startDate, endDate, req.IsActive)
	if err != nil {
		return err
	}
	return c.Status(http.StatusCreated).JSON(year)
}

// @Summary      Update academic year
// @Description  Update an academic year for the active school
// @Tags         schools
// @Accept       json
// @Produce      json
// @Param        yearId path string true "Academic Year ID"
// @Param        request body object true "Academic year update request"
// @Success      200 {object} map[string]interface{}
// @Failure      400 {object} apperr.ErrorResponse
// @Router       /api/v1/education/schools/academic-years/{yearId} [put]
func (h *Handler) UpdateAcademicYear(c fiber.Ctx) error {
	parsedYearID, err := h.validator.UUIDParam(c, "yearId")
	if err != nil {
		return err
	}

	if err := requireSchoolAccess(c, h.svc); err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	type UpdateAcademicYearRequest struct {
		YearLabel string `json:"year_label" validate:"required,max=64"`
		StartDate string `json:"start_date" validate:"required,datetime=2006-01-02"`
		EndDate   string `json:"end_date" validate:"required,datetime=2006-01-02"`
		IsActive  bool   `json:"is_active"`
	}
	var req UpdateAcademicYearRequest
	if err := h.validator.BindAndValidate(c, &req); err != nil {
		return err
	}

	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid start_date")
	}
	endDate, err := time.Parse("2006-01-02", req.EndDate)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid end_date")
	}
	if err := validation.DateRange(startDate, endDate); err != nil {
		return err
	}

	if err := h.svc.UpdateAcademicYear(c.Context(), parsedYearID, schoolID, req.YearLabel, startDate, endDate, req.IsActive); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return apperr.New(apperr.NOT_FOUND, "academic year not found")
		}
		return err
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"ok": true})
}

// @Summary      Create academic term
// @Description  Create a new academic term for the active school
// @Tags         schools
// @Accept       json
// @Produce      json
// @Param        yearId path string true "Academic Year ID"
// @Param        request body object true "Academic term request"
// @Success      201 {object} service.AcademicTermResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Router       /api/v1/education/schools/academic-years/{yearId}/terms [post]
func (h *Handler) CreateAcademicTerm(c fiber.Ctx) error {
	parsedYearID, err := h.validator.UUIDParam(c, "yearId")
	if err != nil {
		return err
	}

	if err := requireSchoolAccess(c, h.svc); err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	// Verify the academic year belongs to the active school (BOLA check)
	year, err := h.svc.GetAcademicYearByID(c.Context(), parsedYearID)
	if err != nil {
		return apperr.New(apperr.NOT_FOUND, "academic year not found")
	}
	if year.SchoolID != schoolID {
		return apperr.New(apperr.INVALID_REQUEST, "academic year does not belong to this school")
	}

	type CreateAcademicTermRequest struct {
		TermName  string `json:"term_name" validate:"required,max=128"`
		StartDate string `json:"start_date" validate:"required,datetime=2006-01-02"`
		EndDate   string `json:"end_date" validate:"required,datetime=2006-01-02"`
		SortOrder int32  `json:"sort_order" validate:"gte=0,lte=1000"`
	}
	var req CreateAcademicTermRequest
	if err := h.validator.BindAndValidate(c, &req); err != nil {
		return err
	}

	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid start_date")
	}
	endDate, err := time.Parse("2006-01-02", req.EndDate)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid end_date")
	}
	if err := validation.DateRange(startDate, endDate); err != nil {
		return err
	}

	term, err := h.svc.CreateAcademicTerm(c.Context(), schoolID, parsedYearID, req.TermName, startDate, endDate, req.SortOrder)
	if err != nil {
		return err
	}
	return c.Status(http.StatusCreated).JSON(term)
}

// @Summary      List academic terms
// @Description  Get all academic terms for an academic year
// @Tags         schools
// @Produce      json
// @Param        yearId path string true "Academic Year ID"
// @Param        limit query int false "Page size"
// @Param        offset query int false "Page offset"
// @Success      200 {object} []service.AcademicTermResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/education/schools/academic-years/{yearId}/terms [get]
func (h *Handler) ListAcademicTerms(c fiber.Ctx) error {
	page, err := h.validator.Pagination(c, h.cfg.DefaultPageSize, h.cfg.MaxPageSize)
	if err != nil {
		return err
	}
	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	parsedYearID, err := h.validator.UUIDParam(c, "yearId")
	if err != nil {
		return err
	}

	// Verify the academic year belongs to the active school (BOLA check)
	year, err := h.svc.GetAcademicYearByID(c.Context(), parsedYearID)
	if err != nil {
		return apperr.New(apperr.NOT_FOUND, "academic year not found")
	}
	if year.SchoolID != schoolID {
		return apperr.New(apperr.INVALID_REQUEST, "academic year does not belong to this school")
	}

	terms, err := h.svc.ListAcademicTerms(c.Context(), schoolID, parsedYearID, page.Limit, page.Offset)
	if err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(terms)
}

// @Summary      Update academic term
// @Description  Update an academic term for the active school
// @Tags         schools
// @Accept       json
// @Produce      json
// @Param        yearId path string true "Academic Year ID"
// @Param        termId path string true "Term ID"
// @Param        request body object true "Academic term update request"
// @Success      200 {object} map[string]interface{}
// @Failure      400 {object} apperr.ErrorResponse
// @Router       /api/v1/education/schools/academic-years/{yearId}/terms/{termId} [put]
func (h *Handler) UpdateAcademicTerm(c fiber.Ctx) error {
	parsedYearID, err := h.validator.UUIDParam(c, "yearId")
	if err != nil {
		return err
	}

	parsedTermID, err := h.validator.UUIDParam(c, "termId")
	if err != nil {
		return err
	}

	if err := requireSchoolAccess(c, h.svc); err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	type UpdateAcademicTermRequest struct {
		TermName  string `json:"term_name" validate:"required,max=128"`
		StartDate string `json:"start_date" validate:"required,datetime=2006-01-02"`
		EndDate   string `json:"end_date" validate:"required,datetime=2006-01-02"`
		SortOrder int32  `json:"sort_order" validate:"gte=0,lte=1000"`
	}
	var req UpdateAcademicTermRequest
	if err := h.validator.BindAndValidate(c, &req); err != nil {
		return err
	}

	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid start_date")
	}
	endDate, err := time.Parse("2006-01-02", req.EndDate)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid end_date")
	}
	if err := validation.DateRange(startDate, endDate); err != nil {
		return err
	}

	if err := h.svc.UpdateAcademicTerm(c.Context(), parsedTermID, schoolID, parsedYearID, req.TermName, startDate, endDate, req.SortOrder); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return apperr.New(apperr.NOT_FOUND, "academic term not found")
		}
		return err
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"ok": true})
}

// RegisterRoutes registers education routes under /api/v1/education.
func (h *Handler) RegisterRoutes(edu fiber.Router) {
	edu.Get("/countries", h.ListCountries)
	edu.Get("/systems", h.ListEducationSystems)
	edu.Get("/systems/:id", h.GetEducationSystem)

	// School configuration routes
	// All school-scoped operations use the activeSchoolID from the session context,
	// not from URL parameters (see ADR-0028).
	// Read operations require at least the viewer role; write operations require admin.
	schools := edu.Group("/schools")
	schools.Use(rbac.RequireViewer(h.rbacCfg))
	schools.Get("/", h.ListSchools)
	schools.Get("/config", h.GetSchool)
	schools.Put("/config", rbac.RequireAdmin(h.rbacCfg), h.UpdateSchool)
	schools.Put("/grading-bands", rbac.RequireAdmin(h.rbacCfg), h.UpdateSchoolGradingBands)
	schools.Get("/subjects", h.GetSchoolSubjects)
	schools.Put("/subjects", rbac.RequireAdmin(h.rbacCfg), h.UpsertSchoolSubject)
	schools.Get("/academic-years", h.ListAcademicYears)
	schools.Post("/academic-years", rbac.RequireAdmin(h.rbacCfg), h.CreateAcademicYear)
	schools.Put("/academic-years/:yearId", rbac.RequireAdmin(h.rbacCfg), h.UpdateAcademicYear)
	schools.Get("/academic-years/:yearId/terms", h.ListAcademicTerms)
	schools.Post("/academic-years/:yearId/terms", rbac.RequireAdmin(h.rbacCfg), h.CreateAcademicTerm)
	schools.Put("/academic-years/:yearId/terms/:termId", rbac.RequireAdmin(h.rbacCfg), h.UpdateAcademicTerm)
}
