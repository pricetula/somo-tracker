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
	"somotracker/internal/assessments/service"
)

// Handler is the HTTP handler for the assessments domain.
type Handler struct {
	svc       *service.Service
	cfg       *config.Config
	log       *logger.Logger
	validator *validation.Validator
	rbacCfg   rbac.MiddlewareConfig
}

// New creates an assessments handler.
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

// ListAssessments returns a page of assessments for the active school.
// @Summary      List assessments
// @Description  Get a paginated list of assessments for the active school with optional filters
// @Tags         assessments
// @Produce      json
// @Param        class_id query string false "Filter by class ID"
// @Param        subject_id query string false "Filter by subject ID"
// @Param        assessment_type_id query string false "Filter by assessment type ID"
// @Param        academic_term_id query string false "Filter by academic term ID"
// @Param        limit query int false "Page size (default 20, max 100)"
// @Param        offset query int false "Page offset"
// @Success      200 {object} service.AssessmentListResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Router       /api/v1/assessments [get]
func (h *Handler) ListAssessments(c fiber.Ctx) error {
	page, err := h.validator.Pagination(c, h.cfg.DefaultPageSize, h.cfg.MaxPageSize)
	if err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	// Parse optional filters.
	var classID, subjectID, assessmentTypeID, academicTermID *uuid.UUID
	if raw := c.Query("class_id"); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			return apperr.New(apperr.INVALID_REQUEST, "invalid class_id")
		}
		classID = &parsed
	}
	if raw := c.Query("subject_id"); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			return apperr.New(apperr.INVALID_REQUEST, "invalid subject_id")
		}
		subjectID = &parsed
	}
	if raw := c.Query("assessment_type_id"); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			return apperr.New(apperr.INVALID_REQUEST, "invalid assessment_type_id")
		}
		assessmentTypeID = &parsed
	}
	if raw := c.Query("academic_term_id"); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			return apperr.New(apperr.INVALID_REQUEST, "invalid academic_term_id")
		}
		academicTermID = &parsed
	}

	resp, err := h.svc.ListAssessments(c.Context(), schoolID, classID, subjectID, assessmentTypeID, academicTermID, page.Limit, page.Offset)
	if err != nil {
		return err
	}

	return c.Status(http.StatusOK).JSON(resp)
}

// GetAssessment returns an assessment by ID.
// @Summary      Get assessment by ID
// @Description  Get a single assessment by ID within the active school
// @Tags         assessments
// @Produce      json
// @Param        id path string true "Assessment ID"
// @Success      200 {object} service.AssessmentResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/assessments/{id} [get]
func (h *Handler) GetAssessment(c fiber.Ctx) error {
	id, err := h.validator.UUIDParam(c, "id")
	if err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	resp, err := h.svc.GetAssessment(c.Context(), id, schoolID)
	if err != nil {
		return err
	}

	return c.Status(http.StatusOK).JSON(resp)
}

// CreateAssessment creates a new assessment.
// @Summary      Create assessment
// @Description  Create a new assessment for a class, subject, and term
// @Tags         assessments
// @Accept       json
// @Produce      json
// @Param        request body service.CreateAssessmentRequest true "Assessment request"
// @Success      201 {object} service.AssessmentResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Router       /api/v1/assessments [post]
func (h *Handler) CreateAssessment(c fiber.Ctx) error {
	var req service.CreateAssessmentRequest
	if err := h.validator.BindAndValidate(c, &req); err != nil {
		return err
	}

	teacherID, err := getUserID(c)
	if err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	classID, err := uuid.Parse(req.ClassID)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid class_id")
	}
	subjectID, err := uuid.Parse(req.SubjectID)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid subject_id")
	}
	assessmentTypeID, err := uuid.Parse(req.AssessmentTypeID)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid assessment_type_id")
	}
	academicTermID, err := uuid.Parse(req.AcademicTermID)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid academic_term_id")
	}

	resp, err := h.svc.CreateAssessment(c.Context(), schoolID, classID, subjectID, assessmentTypeID, academicTermID, teacherID, req.Title, req.MaxScore, req.DateAssessed)
	if err != nil {
		return err
	}

	return c.Status(http.StatusCreated).JSON(resp)
}

// UpdateAssessment updates an assessment.
// @Summary      Update assessment
// @Description  Update an assessment's title, max_score, or date_assessed
// @Tags         assessments
// @Accept       json
// @Produce      json
// @Param        id path string true "Assessment ID"
// @Param        request body service.UpdateAssessmentRequest true "Assessment update request"
// @Success      200 {object} service.AssessmentResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/assessments/{id} [patch]
func (h *Handler) UpdateAssessment(c fiber.Ctx) error {
	id, err := h.validator.UUIDParam(c, "id")
	if err != nil {
		return err
	}

	var req service.UpdateAssessmentRequest
	if err := h.validator.BindAndValidate(c, &req); err != nil {
		return err
	}

	teacherID, err := getUserID(c)
	if err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	var title *string
	if req.Title != nil {
		title = req.Title
	}
	var maxScore *string
	if req.MaxScore != nil {
		maxScore = req.MaxScore
	}
	var dateAssessed *string
	if req.DateAssessed != nil {
		dateAssessed = req.DateAssessed
	}

	resp, err := h.svc.UpdateAssessment(c.Context(), id, schoolID, teacherID, title, maxScore, dateAssessed)
	if err != nil {
		return err
	}

	return c.Status(http.StatusOK).JSON(resp)
}

// DeleteAssessment deletes an assessment.
// @Summary      Delete assessment
// @Description  Delete an assessment if no results have been entered
// @Tags         assessments
// @Produce      json
// @Param        id path string true "Assessment ID"
// @Success      200 {object} map[string]interface{}
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/assessments/{id} [delete]
func (h *Handler) DeleteAssessment(c fiber.Ctx) error {
	id, err := h.validator.UUIDParam(c, "id")
	if err != nil {
		return err
	}

	teacherID, err := getUserID(c)
	if err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	if err := h.svc.DeleteAssessment(c.Context(), id, schoolID, teacherID); err != nil {
		return err
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"ok":      true,
		"message": "assessment deleted",
	})
}

// ListAssessmentResults returns a page of assessment results for the active school.
// @Summary      List assessment results
// @Description  Get a paginated list of assessment results with optional filters
// @Tags         assessment-results
// @Produce      json
// @Param        assessment_id query string false "Filter by assessment ID"
// @Param        student_id query string false "Filter by student ID"
// @Param        limit query int false "Page size (default 20, max 100)"
// @Param        offset query int false "Page offset"
// @Success      200 {object} service.AssessmentResultListResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Router       /api/v1/assessment-results [get]
func (h *Handler) ListAssessmentResults(c fiber.Ctx) error {
	page, err := h.validator.Pagination(c, h.cfg.DefaultPageSize, h.cfg.MaxPageSize)
	if err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	var assessmentID, studentID *uuid.UUID
	if raw := c.Query("assessment_id"); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			return apperr.New(apperr.INVALID_REQUEST, "invalid assessment_id")
		}
		assessmentID = &parsed
	}
	if raw := c.Query("student_id"); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			return apperr.New(apperr.INVALID_REQUEST, "invalid student_id")
		}
		studentID = &parsed
	}

	resp, err := h.svc.ListAssessmentResults(c.Context(), schoolID, assessmentID, studentID, page.Limit, page.Offset)
	if err != nil {
		return err
	}

	return c.Status(http.StatusOK).JSON(resp)
}

// EnterResult enters or updates an assessment result for a student.
// @Summary      Enter assessment result
// @Description  Enter or update a student's score for an assessment; grade is auto-derived
// @Tags         assessment-results
// @Accept       json
// @Produce      json
// @Param        request body service.EnterResultRequest true "Result entry request"
// @Success      200 {object} service.AssessmentResultResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/assessment-results [post]
func (h *Handler) EnterResult(c fiber.Ctx) error {
	var req service.EnterResultRequest
	if err := h.validator.BindAndValidate(c, &req); err != nil {
		return err
	}

	teacherID, err := getUserID(c)
	if err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	assessmentID, err := uuid.Parse(req.AssessmentID)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid assessment_id")
	}
	studentID, err := uuid.Parse(req.StudentID)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid student_id")
	}

	resp, err := h.svc.EnterResult(c.Context(), schoolID, assessmentID, studentID, teacherID, req.Score)
	if err != nil {
		return err
	}

	return c.Status(http.StatusOK).JSON(resp)
}

// RegisterRoutes registers assessment routes under /api/v1/assessments and
// assessment-result routes under /api/v1/assessment-results.
func (h *Handler) RegisterRoutes(assessments fiber.Router, results fiber.Router) {
	// Content-Type validation applies to all mutation routes.
	assessments.Use(validation.ContentTypeMiddleware())
	results.Use(validation.ContentTypeMiddleware())

	// Assessment routes
	// List assessments: owner/admin see all; teacher sees own + own classes;
	// viewer/guardian get 403 (RequireTeacher ensures this).
	assessments.Get("/", rbac.RequireTeacher(h.rbacCfg), h.ListAssessments)

	// Get assessment detail: same scoping as list.
	assessments.Get("/:id", rbac.RequireTeacher(h.rbacCfg), h.GetAssessment)

	// Create assessment: teacher qualified for the subject at class level.
	assessments.Post("/", rbac.RequireTeacher(h.rbacCfg), h.CreateAssessment)

	// Update assessment: only creating teacher, before results entered.
	assessments.Patch("/:id", rbac.RequireTeacher(h.rbacCfg), h.UpdateAssessment)

	// Delete assessment: only creating teacher, before results entered.
	assessments.Delete("/:id", rbac.RequireTeacher(h.rbacCfg), h.DeleteAssessment)

	// Assessment results routes
	// List results: owner/admin see all; teacher sees own + own classes.
	results.Get("/", rbac.RequireTeacher(h.rbacCfg), h.ListAssessmentResults)

	// Enter/update result: teacher must be assessment creator or teacher of class.
	results.Post("/", rbac.RequireTeacher(h.rbacCfg), h.EnterResult)
}
