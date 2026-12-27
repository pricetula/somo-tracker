package handler

import (
	"database/sql"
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
	"somotracker/internal/students/service"
)

// Handler is the HTTP handler for the students domain.
type Handler struct {
	svc       *service.Service
	authStore store.StoreInterface
	cfg       *config.Config
	log       *logger.Logger
	validator *validation.Validator
	rbacCfg   rbac.MiddlewareConfig
}

// New creates a students handler.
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

// CreateStudentRequest is the request body for POST /api/v1/students.
type CreateStudentRequest struct {
	AdmissionNumber string  `json:"admission_number" validate:"required,min=1,max=50"`
	FullName        string  `json:"full_name" validate:"required,min=1,max=255"`
	DateOfBirth     *string `json:"date_of_birth,omitempty" validate:"omitempty,datetime"`
}

// UpdateStudentRequest is the request body for PATCH /api/v1/students/:id.
type UpdateStudentRequest struct {
	FullName    *string `json:"full_name,omitempty" validate:"omitempty,min=1,max=255"`
	DateOfBirth *string `json:"date_of_birth,omitempty" validate:"omitempty,datetime"`
}

// ListStudents returns all students for the current user's active school.
// @Summary      List students
// @Description  Get a paginated list of students for the active school
// @Tags         students
// @Produce      json
// @Param        limit query int false "Page size (default 20, max 100)"
// @Param        offset query int false "Page offset (used when no cursor)"
// @Param        search query string false "Search by full name or admission number"
// @Param        sort query string false "Sort column (full_name, admission_number, created_at)"
// @Param        order query string false "Sort direction (asc, desc)"
// @Param        status query string false "Filter by status (repeat for multiple, e.g. ?status=active&status=inactive)"
// @Param        cursor query string false "Cursor for keyset pagination (from next_cursor in previous response)"
// @Success      200 {object} service.StudentListResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Router       /api/v1/students [get]
func (h *Handler) ListStudents(c fiber.Ctx) error {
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
	// Validate sort column against a whitelist; default to created_at desc.
	validSort := map[string]bool{"full_name": true, "admission_number": true, "created_at": true}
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
		// Filter out empty values.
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

	// Cursor for keyset pagination.
	var cursorCreatedAt time.Time
	var cursorID uuid.UUID
	if cursorStr := c.Query("cursor"); cursorStr != "" {
		var err error
		cursorCreatedAt, cursorID, err = decodeCursor(cursorStr)
		if err != nil {
			return apperr.New(apperr.INVALID_REQUEST, "invalid cursor")
		}
	}

	resp, err := h.svc.ListStudents(c.Context(), schoolID, page.Limit, page.Offset, search, statusParam, sortBy, sortOrder, cursorCreatedAt, cursorID)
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

// GetStudent returns a student by ID.
// @Summary      Get student by ID
// @Description  Get a single student by ID within the active school
// @Tags         students
// @Produce      json
// @Param        id path string true "Student ID"
// @Success      200 {object} service.StudentResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/students/{id} [get]
func (h *Handler) GetStudent(c fiber.Ctx) error {
	studentID, err := h.validator.UUIDParam(c, "id")
	if err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	resp, err := h.svc.GetStudent(c.Context(), studentID, schoolID)
	if err != nil {
		return err
	}

	return c.Status(http.StatusOK).JSON(resp)
}

// CreateStudent creates a new student.
// @Summary      Create student
// @Description  Create a new student within the active school
// @Tags         students
// @Accept       json
// @Produce      json
// @Param        request body CreateStudentRequest true "Student request"
// @Success      201 {object} service.StudentResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Router       /api/v1/students [post]
func (h *Handler) CreateStudent(c fiber.Ctx) error {
	var req CreateStudentRequest
	if err := h.validator.BindAndValidate(c, &req); err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	var dob sql.NullTime
	if req.DateOfBirth != nil {
		parsed, err := time.Parse(time.RFC3339, *req.DateOfBirth)
		if err != nil {
			return apperr.New(apperr.INVALID_REQUEST, "date_of_birth must be a valid date in YYYY-MM-DD format")
		}
		dob = sql.NullTime{Time: parsed, Valid: true}
	}

	resp, err := h.svc.CreateStudent(c.Context(), schoolID, req.AdmissionNumber, req.FullName, dob)
	if err != nil {
		return err
	}

	return c.Status(http.StatusCreated).JSON(resp)
}

// UpdateStudent updates a student.
// @Summary      Update student
// @Description  Update a student's full name and date of birth
// @Tags         students
// @Accept       json
// @Produce      json
// @Param        id path string true "Student ID"
// @Param        request body UpdateStudentRequest true "Student update request"
// @Success      200 {object} service.StudentResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/students/{id} [patch]
func (h *Handler) UpdateStudent(c fiber.Ctx) error {
	studentID, err := h.validator.UUIDParam(c, "id")
	if err != nil {
		return err
	}

	var req UpdateStudentRequest
	if err := h.validator.BindAndValidate(c, &req); err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	var dob sql.NullTime
	if req.DateOfBirth != nil {
		parsed, err := time.Parse(time.RFC3339, *req.DateOfBirth)
		if err != nil {
			return apperr.New(apperr.INVALID_REQUEST, "date_of_birth must be a valid date in YYYY-MM-DD format")
		}
		dob = sql.NullTime{Time: parsed, Valid: true}
	}

	var fullName string
	if req.FullName != nil {
		fullName = *req.FullName
	}

	if err := h.svc.UpdateStudent(c.Context(), studentID, schoolID, fullName, dob); err != nil {
		return err
	}

	// Return the updated student.
	resp, err := h.svc.GetStudent(c.Context(), studentID, schoolID)
	if err != nil {
		return err
	}

	return c.Status(http.StatusOK).JSON(resp)
}

// DeleteStudent soft-deletes a student.
// @Summary      Delete student
// @Description  Soft-delete a student and withdraw their active enrollments
// @Tags         students
// @Produce      json
// @Param        id path string true "Student ID"
// @Success      200 {object} map[string]interface{}
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/students/{id} [delete]
func (h *Handler) DeleteStudent(c fiber.Ctx) error {
	studentID, err := h.validator.UUIDParam(c, "id")
	if err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	if err := h.svc.DeleteStudent(c.Context(), studentID, schoolID); err != nil {
		return err
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"ok":      true,
		"message": "student deleted",
	})
}

// BulkEnrollRequest is the request body for POST /api/v1/students/enroll.
type BulkEnrollRequest struct {
	StudentIDs     []string `json:"student_ids" validate:"required,min=1,max=100"`
	ClassID        string   `json:"class_id" validate:"required,uuid"`
	AcademicYearID string   `json:"academic_year_id" validate:"required,uuid"`
}

// BulkEnrollResponse is the response for bulk enroll.
type BulkEnrollResponse struct {
	EnrolledIDs []string                     `json:"enrolled_ids"`
	Failed      []service.BulkOperationError `json:"failed"`
}

// BulkEnroll enrolls multiple students in a class for an academic year.
// @Summary      Bulk enroll students
// @Description  Enroll multiple students in a class for an academic year
// @Tags         students
// @Accept       json
// @Produce      json
// @Param        request body BulkEnrollRequest true "Bulk enroll request"
// @Success      200 {object} service.BulkEnrollResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Router       /api/v1/students/enroll [post]
func (h *Handler) BulkEnroll(c fiber.Ctx) error {
	var req BulkEnrollRequest
	if err := h.validator.BindAndValidate(c, &req); err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	classID, err := uuid.Parse(req.ClassID)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid class ID")
	}

	academicYearID, err := uuid.Parse(req.AcademicYearID)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid academic year ID")
	}

	studentIDs := make([]uuid.UUID, 0, len(req.StudentIDs))
	for _, idStr := range req.StudentIDs {
		id, err := uuid.Parse(idStr)
		if err != nil {
			return apperr.New(apperr.INVALID_REQUEST, "invalid student ID: "+idStr)
		}
		studentIDs = append(studentIDs, id)
	}

	resp, err := h.svc.BulkEnrollStudents(c.Context(), schoolID, studentIDs, classID, academicYearID)
	if err != nil {
		return err
	}

	return c.Status(http.StatusOK).JSON(resp)
}

// BulkDeleteRequest is the request body for POST /api/v1/students/bulk-delete.
type BulkDeleteRequest struct {
	StudentIDs []string `json:"student_ids" validate:"required,min=1,max=100"`
}

// BulkDeleteResponse is the response for bulk delete.
type BulkDeleteResponse struct {
	DeletedIDs []string                     `json:"deleted_ids"`
	Failed     []service.BulkOperationError `json:"failed"`
}

// BulkDelete soft-deletes multiple students.
// @Summary      Bulk delete students
// @Description  Soft-delete multiple students within the active school
// @Tags         students
// @Accept       json
// @Produce      json
// @Param        request body BulkDeleteRequest true "Bulk delete request"
// @Success      200 {object} service.BulkDeleteResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Router       /api/v1/students/bulk-delete [post]
func (h *Handler) BulkDelete(c fiber.Ctx) error {
	var req BulkDeleteRequest
	if err := h.validator.BindAndValidate(c, &req); err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	studentIDs := make([]uuid.UUID, 0, len(req.StudentIDs))
	for _, idStr := range req.StudentIDs {
		id, err := uuid.Parse(idStr)
		if err != nil {
			return apperr.New(apperr.INVALID_REQUEST, "invalid student ID: "+idStr)
		}
		studentIDs = append(studentIDs, id)
	}

	resp, err := h.svc.BulkDeleteStudents(c.Context(), studentIDs, schoolID)
	if err != nil {
		return err
	}

	return c.Status(http.StatusOK).JSON(resp)
}

// RegisterRoutes registers student routes under /api/v1/students.
func (h *Handler) RegisterRoutes(students fiber.Router) {
	// Content-Type validation applies to all student routes.
	students.Use(validation.ContentTypeMiddleware())

	// List students: requires an authenticated session on the active school with guardian role.
	students.Get("/", rbac.RequireGuardian(h.rbacCfg), h.ListStudents)

	// Get student by ID: requires guardian role.
	students.Get("/:id", rbac.RequireGuardian(h.rbacCfg), h.GetStudent)

	// Create student: requires admin or owner role.
	students.Post("/", rbac.RequireAdmin(h.rbacCfg), h.CreateStudent)

	// Update student: requires admin or owner role.
	students.Patch("/:id", rbac.RequireAdmin(h.rbacCfg), h.UpdateStudent)

	// Delete student: requires admin or owner role.
	students.Delete("/:id", rbac.RequireAdmin(h.rbacCfg), h.DeleteStudent)

	// Bulk enroll students: requires admin or owner role.
	students.Post("/enroll", rbac.RequireAdmin(h.rbacCfg), h.BulkEnroll)

	// Bulk delete students: requires admin or owner role.
	students.Post("/bulk-delete", rbac.RequireAdmin(h.rbacCfg), h.BulkDelete)
}
