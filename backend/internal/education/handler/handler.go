package handler

import (
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/gofiber/fiber/v3"

	"somotracker/internal/platform/apperr"
	"somotracker/internal/platform/config"
	"somotracker/internal/education/service"
	"somotracker/internal/platform/logger"
)

// Handler is the HTTP handler for the education domain.
type Handler struct {
	svc  *service.Service
	cfg  *config.Config
	log  *logger.Logger
}

// New creates an education handler.
func New(svc *service.Service, cfg *config.Config, log *logger.Logger) *Handler {
	return &Handler{
		svc: svc,
		cfg: cfg,
		log: log,
	}
}

// @Summary      List countries
// @Description  Get all countries ordered by name
// @Tags         education
// @Produce      json
// @Success      200 {object} service.CountryListResponse
// @Router       /api/v1/education/countries [get]
func (h *Handler) ListCountries(c fiber.Ctx) error {
	resp, err := h.svc.ListCountries(c.Context())
	if err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(resp)
}

// @Summary      List education systems
// @Description  Get all education systems with country info
// @Tags         education
// @Produce      json
// @Success      200 {object} service.EducationSystemListResponse
// @Router       /api/v1/education/systems [get]
func (h *Handler) ListEducationSystems(c fiber.Ctx) error {
	resp, err := h.svc.ListEducationSystems(c.Context())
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
// @Failure      400 {object} map[string]interface{}
// @Failure      404 {object} map[string]interface{}
// @Router       /api/v1/education/systems/{id} [get]
func (h *Handler) GetEducationSystem(c fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return apperr.New(apperr.INVALID_REQUEST, "education system ID required")
	}

	resp, err := h.svc.GetEducationSystem(c.Context(), id)
	if err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(resp)
}

// @Summary      List schools
// @Description  Get all schools for the current user
// @Tags         schools
// @Produce      json
// @Success      200 {object} service.SchoolListResponse
// @Router       /api/v1/schools [get]
func (h *Handler) ListSchools(c fiber.Ctx) error {
	userIDStr := c.Locals("userID")
	if userIDStr == nil {
		return apperr.New(apperr.UNAUTHENTICATED, "user not authenticated")
	}
	userID, err := uuid.Parse(userIDStr.(string))
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid user ID")
	}

	resp, err := h.svc.GetSchools(c.Context(), userID)
	if err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(resp)
}

// @Summary      Get school configuration
// @Description  Get a school with its full configuration
// @Tags         schools
// @Produce      json
// @Param        id path string true "School ID"
// @Success      200 {object} service.SchoolConfigResponse
// @Failure      404 {object} map[string]interface{}
// @Router       /api/v1/schools/{id} [get]
func (h *Handler) GetSchool(c fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return apperr.New(apperr.INVALID_REQUEST, "school ID required")
	}

	schoolID, err := uuid.Parse(id)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid school ID")
	}

	resp, err := h.svc.GetSchoolConfig(c.Context(), schoolID)
	if err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(resp)
}

// @Summary      Update school
// @Description  Update basic school information
// @Tags         schools
// @Accept       json
// @Produce      json
// @Param        id path string true "School ID"
// @Param        request body object true "School update request"
// @Success      200 {object} map[string]interface{}
// @Failure      400 {object} map[string]interface{}
// @Router       /api/v1/schools/{id} [put]
func (h *Handler) UpdateSchool(c fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return apperr.New(apperr.INVALID_REQUEST, "school ID required")
	}

	schoolID, err := uuid.Parse(id)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid school ID")
	}

	type UpdateSchoolRequest struct {
		Name                 string `json:"name"`
		SchoolType           string `json:"school_type,omitempty"`
		LanguageOfInstruction string `json:"language_of_instruction,omitempty"`
	}
	var req UpdateSchoolRequest
	if err := c.Bind().Body(&req); err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid request body")
	}

	if err := h.svc.UpdateSchool(c.Context(), schoolID, req.Name, req.SchoolType, req.LanguageOfInstruction); err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"ok": true})
}

// @Summary      Update grading bands
// @Description  Update grading bands for a school's active grading scale
// @Tags         schools
// @Accept       json
// @Produce      json
// @Param        id path string true "School ID"
// @Param        request body []service.GradingBandInput true "Grading bands"
// @Success      200 {object} map[string]interface{}
// @Failure      400 {object} map[string]interface{}
// @Router       /api/v1/schools/{id}/grading-bands [put]
func (h *Handler) UpdateSchoolGradingBands(c fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return apperr.New(apperr.INVALID_REQUEST, "school ID required")
	}

	schoolID, err := uuid.Parse(id)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid school ID")
	}

	var bands []service.GradingBandInput
	if err := c.Bind().Body(&bands); err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid request body")
	}

	if err := h.svc.UpdateSchoolGradingBands(c.Context(), schoolID, bands); err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"ok": true})
}

// @Summary      Get school subjects
// @Description  Get all active subjects for a school
// @Tags         schools
// @Produce      json
// @Param        id path string true "School ID"
// @Success      200 {object} []service.SchoolSubjectResponse
// @Failure      404 {object} map[string]interface{}
// @Router       /api/v1/schools/{id}/subjects [get]
func (h *Handler) GetSchoolSubjects(c fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return apperr.New(apperr.INVALID_REQUEST, "school ID required")
	}

	schoolID, err := uuid.Parse(id)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid school ID")
	}

	subjects, err := h.svc.Store().GetSchoolSubjects(c.Context(), schoolID)
	if err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(subjects)
}

// @Summary      Upsert school subject
// @Description  Create or update a school subject
// @Tags         schools
// @Accept       json
// @Produce      json
// @Param        id path string true "School ID"
// @Param        request body service.SchoolSubjectInput true "School subject"
// @Success      200 {object} map[string]interface{}
// @Failure      400 {object} map[string]interface{}
// @Router       /api/v1/schools/{id}/subjects [put]
func (h *Handler) UpsertSchoolSubject(c fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return apperr.New(apperr.INVALID_REQUEST, "school ID required")
	}

	schoolID, err := uuid.Parse(id)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid school ID")
	}

	var subj service.SchoolSubjectInput
	if err := c.Bind().Body(&subj); err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid request body")
	}

	if err := h.svc.UpdateSchoolSubjects(c.Context(), schoolID, []service.SchoolSubjectInput{subj}); err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"ok": true})
}

// @Summary      List academic years
// @Description  Get all academic years for a school
// @Tags         schools
// @Produce      json
// @Param        id path string true "School ID"
// @Success      200 {object} []service.AcademicYearResponse
// @Failure      404 {object} map[string]interface{}
// @Router       /api/v1/schools/{id}/academic-years [get]
func (h *Handler) ListAcademicYears(c fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return apperr.New(apperr.INVALID_REQUEST, "school ID required")
	}

	schoolID, err := uuid.Parse(id)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid school ID")
	}

	years, err := h.svc.Store().ListAcademicYears(c.Context(), schoolID)
	if err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(years)
}

// @Summary      Create academic year
// @Description  Create a new academic year for a school
// @Tags         schools
// @Accept       json
// @Produce      json
// @Param        id path string true "School ID"
// @Param        request body object true "Academic year request"
// @Success      201 {object} service.AcademicYearResponse
// @Failure      400 {object} map[string]interface{}
// @Router       /api/v1/schools/{id}/academic-years [post]
func (h *Handler) CreateAcademicYear(c fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return apperr.New(apperr.INVALID_REQUEST, "school ID required")
	}

	schoolID, err := uuid.Parse(id)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid school ID")
	}

	type CreateAcademicYearRequest struct {
		YearLabel  string `json:"year_label"`
		StartDate  string `json:"start_date"`
		EndDate    string `json:"end_date"`
		IsActive   bool   `json:"is_active"`
	}
	var req CreateAcademicYearRequest
	if err := c.Bind().Body(&req); err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid request body")
	}

	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid start_date")
	}
	endDate, err := time.Parse("2006-01-02", req.EndDate)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid end_date")
	}

	year, err := h.svc.Store().CreateAcademicYear(c.Context(), schoolID, req.YearLabel, startDate, endDate, req.IsActive)
	if err != nil {
		return err
	}
	return c.Status(http.StatusCreated).JSON(year)
}

// @Summary      Update academic year
// @Description  Update an academic year
// @Tags         schools
// @Accept       json
// @Produce      json
// @Param        id path string true "School ID"
// @Param        yearId path string true "Academic Year ID"
// @Param        request body object true "Academic year update request"
// @Success      200 {object} map[string]interface{}
// @Failure      400 {object} map[string]interface{}
// @Router       /api/v1/schools/{id}/academic-years/{yearId} [put]
func (h *Handler) UpdateAcademicYear(c fiber.Ctx) error {
	_ = uuid.MustParse(c.Params("id"))

	yearID := c.Params("yearId")
	if yearID == "" {
		return apperr.New(apperr.INVALID_REQUEST, "academic year ID required")
	}

	_ = uuid.MustParse(yearID)

	type UpdateAcademicYearRequest struct {
		YearLabel string `json:"year_label"`
		StartDate string `json:"start_date"`
		EndDate   string `json:"end_date"`
		IsActive  bool   `json:"is_active"`
	}
	var req UpdateAcademicYearRequest
	if err := c.Bind().Body(&req); err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid request body")
	}

	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid start_date")
	}
	endDate, err := time.Parse("2006-01-02", req.EndDate)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid end_date")
	}

	if err := h.svc.Store().UpdateAcademicYear(c.Context(), uuid.MustParse(yearID), req.YearLabel, startDate, endDate, req.IsActive); err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"ok": true})
}

// @Summary      Create academic term
// @Description  Create a new academic term for a school
// @Tags         schools
// @Accept       json
// @Produce      json
// @Param        id path string true "School ID"
// @Param        yearId path string true "Academic Year ID"
// @Param        request body object true "Academic term request"
// @Success      201 {object} service.AcademicTermResponse
// @Failure      400 {object} map[string]interface{}
// @Router       /api/v1/schools/{id}/academic-years/{yearId}/terms [post]
func (h *Handler) CreateAcademicTerm(c fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return apperr.New(apperr.INVALID_REQUEST, "school ID required")
	}

	schoolID, err := uuid.Parse(id)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid school ID")
	}

	yearID := c.Params("yearId")
	if yearID == "" {
		return apperr.New(apperr.INVALID_REQUEST, "academic year ID required")
	}

	_ = uuid.MustParse(yearID)

	type CreateAcademicTermRequest struct {
		TermName   string `json:"term_name"`
		StartDate  string `json:"start_date"`
		EndDate    string `json:"end_date"`
		SortOrder  int32  `json:"sort_order"`
	}
	var req CreateAcademicTermRequest
	if err := c.Bind().Body(&req); err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid request body")
	}

	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid start_date")
	}
	endDate, err := time.Parse("2006-01-02", req.EndDate)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid end_date")
	}

	term, err := h.svc.Store().CreateAcademicTerm(c.Context(), schoolID, uuid.MustParse(yearID), req.TermName, startDate, endDate, req.SortOrder)
	if err != nil {
		return err
	}
	return c.Status(http.StatusCreated).JSON(term)
}

// @Summary      Update academic term
// @Description  Update an academic term
// @Tags         schools
// @Accept       json
// @Produce      json
// @Param        id path string true "School ID"
// @Param        yearId path string true "Academic Year ID"
// @Param        termId path string true "Term ID"
// @Param        request body object true "Academic term update request"
// @Success      200 {object} map[string]interface{}
// @Failure      400 {object} map[string]interface{}
// @Router       /api/v1/schools/{id}/academic-years/{yearId}/terms/{termId} [put]
func (h *Handler) UpdateAcademicTerm(c fiber.Ctx) error {
	_ = uuid.MustParse(c.Params("id"))

	yearID := c.Params("yearId")
	if yearID == "" {
		return apperr.New(apperr.INVALID_REQUEST, "academic year ID required")
	}

	_ = uuid.MustParse(yearID)

	termID := c.Params("termId")
	if termID == "" {
		return apperr.New(apperr.INVALID_REQUEST, "term ID required")
	}

	_ = uuid.MustParse(termID)

	type UpdateAcademicTermRequest struct {
		TermName  string `json:"term_name"`
		StartDate string `json:"start_date"`
		EndDate   string `json:"end_date"`
		SortOrder int32  `json:"sort_order"`
	}
	var req UpdateAcademicTermRequest
	if err := c.Bind().Body(&req); err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid request body")
	}

	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid start_date")
	}
	endDate, err := time.Parse("2006-01-02", req.EndDate)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid end_date")
	}

	if err := h.svc.Store().UpdateAcademicTerm(c.Context(), uuid.MustParse(termID), req.TermName, startDate, endDate, req.SortOrder); err != nil {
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
	schools := edu.Group("/schools")
	schools.Get("/", h.ListSchools)
	schools.Get("/:id", h.GetSchool)
	schools.Put("/:id", h.UpdateSchool)
	schools.Put("/:id/grading-bands", h.UpdateSchoolGradingBands)
	schools.Get("/:id/subjects", h.GetSchoolSubjects)
	schools.Put("/:id/subjects", h.UpsertSchoolSubject)
	schools.Get("/:id/academic-years", h.ListAcademicYears)
	schools.Post("/:id/academic-years", h.CreateAcademicYear)
	schools.Put("/:id/academic-years/:yearId", h.UpdateAcademicYear)
	schools.Post("/:id/academic-years/:yearId/terms", h.CreateAcademicTerm)
	schools.Put("/:id/academic-years/:yearId/terms/:termId", h.UpdateAcademicTerm)
}
