package handler

import (
	"net/http"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"somotracker/internal/platform/apperr"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/logger"
	"somotracker/internal/platform/rbac"
	"somotracker/internal/platform/validation"
	"somotracker/internal/attendance/service"
)

// Handler is the HTTP handler for the attendance domain.
type Handler struct {
	svc       *service.Service
	cfg       *config.Config
	log       *logger.Logger
	validator *validation.Validator
	rbacCfg   rbac.MiddlewareConfig
}

// New creates an attendance handler.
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

// ListAttendance returns attendance records for the active school.
// @Summary      List attendance
// @Description  Get attendance records with optional filters
// @Tags         attendance
// @Produce      json
// @Param        class_id query string false "Filter by class ID"
// @Param        student_id query string false "Filter by student ID"
// @Param        attendance_date query string false "Filter by attendance date (YYYY-MM-DD)"
// @Param        start_date query string false "Filter by start date (YYYY-MM-DD)"
// @Param        end_date query string false "Filter by end date (YYYY-MM-DD)"
// @Param        academic_year_id query string false "Filter by academic year ID"
// @Param        limit query int false "Page size (default 20, max 100)"
// @Param        offset query int false "Page offset"
// @Success      200 {object} service.AttendanceListResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Router       /api/v1/attendance [get]
func (h *Handler) ListAttendance(c fiber.Ctx) error {
	page, err := h.validator.Pagination(c, h.cfg.DefaultPageSize, h.cfg.MaxPageSize)
	if err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	var classID, studentID, academicYearID *uuid.UUID
	var attendanceDate, startDate, endDate *string
	if raw := c.Query("class_id"); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			return apperr.New(apperr.INVALID_REQUEST, "invalid class_id")
		}
		classID = &parsed
	}
	if raw := c.Query("student_id"); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			return apperr.New(apperr.INVALID_REQUEST, "invalid student_id")
		}
		studentID = &parsed
	}
	if raw := c.Query("academic_year_id"); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			return apperr.New(apperr.INVALID_REQUEST, "invalid academic_year_id")
		}
		academicYearID = &parsed
	}
	if raw := c.Query("attendance_date"); raw != "" {
		attendanceDate = &raw
	}
	if raw := c.Query("start_date"); raw != "" {
		startDate = &raw
	}
	if raw := c.Query("end_date"); raw != "" {
		endDate = &raw
	}

	resp, err := h.svc.ListAttendance(c.Context(), schoolID, classID, studentID, academicYearID,
		attendanceDate, startDate, endDate,
		page.Limit, page.Offset)
	if err != nil {
		return err
	}

	return c.Status(http.StatusOK).JSON(resp)
}

// GetAttendanceByDate returns attendance records for a given date.
// @Summary      Get attendance by date
// @Description  Get all attendance records for a given date
// @Tags         attendance
// @Produce      json
// @Param        date path string true "Attendance date (YYYY-MM-DD)"
// @Success      200 {object} service.AttendanceListResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Router       /api/v1/attendance/{date} [get]
func (h *Handler) GetAttendanceByDate(c fiber.Ctx) error {
	attendanceDate := c.Params("date")
	if attendanceDate == "" {
		return apperr.New(apperr.INVALID_REQUEST, "date is required")
	}
	if _, err := time.Parse("2006-01-02", attendanceDate); err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "date must be in YYYY-MM-DD format")
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	resp, err := h.svc.GetAttendanceByDate(c.Context(), schoolID, attendanceDate)
	if err != nil {
		return err
	}

	return c.Status(http.StatusOK).JSON(resp)
}

// RecordAttendance records attendance for a student.
// @Summary      Record attendance
// @Description  Record or update attendance for a student on a given date
// @Tags         attendance
// @Accept       json
// @Produce      json
// @Param        request body service.RecordAttendanceRequest true "Attendance record request"
// @Success      200 {object} service.AttendanceResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Router       /api/v1/attendance [post]
func (h *Handler) RecordAttendance(c fiber.Ctx) error {
	var req service.RecordAttendanceRequest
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

	studentID, err := uuid.Parse(req.StudentID)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid student_id")
	}
	classID, err := uuid.Parse(req.ClassID)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid class_id")
	}
	termID, err := uuid.Parse(req.TermID)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid term_id")
	}

	resp, err := h.svc.RecordAttendance(c.Context(), schoolID, studentID, classID, uuid.Nil, termID, teacherID, req.AttendanceDate, req.Status)
	if err != nil {
		return err
	}

	return c.Status(http.StatusOK).JSON(resp)
}

// GetAttendanceByStudent returns attendance history for a student.
// @Summary      Get student attendance history
// @Description  Get attendance records for a student within a date range
// @Tags         attendance
// @Produce      json
// @Param        id path string true "Student ID"
// @Param        start_date query string false "Start date (YYYY-MM-DD)"
// @Param        end_date query string false "End date (YYYY-MM-DD)"
// @Success      200 {object} service.AttendanceListResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Router       /api/v1/attendance/student/{id} [get]
func (h *Handler) GetAttendanceByStudent(c fiber.Ctx) error {
	studentID, err := h.validator.UUIDParam(c, "id")
	if err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	var startDate, endDate *string
	if raw := c.Query("start_date"); raw != "" {
		startDate = &raw
	}
	if raw := c.Query("end_date"); raw != "" {
		endDate = &raw
	}

	resp, err := h.svc.GetAttendanceByStudent(c.Context(), schoolID, studentID, startDate, endDate)
	if err != nil {
		return err
	}

	return c.Status(http.StatusOK).JSON(resp)
}

// UpdateAttendance updates an attendance record's status.
// @Summary      Update attendance
// @Description  Update an attendance record's status
// @Tags         attendance
// @Accept       json
// @Produce      json
// @Param        id path string true "Attendance ID"
// @Param        request body service.UpdateAttendanceRequest true "Attendance update request"
// @Success      200 {object} service.AttendanceResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/attendance/{id} [patch]
func (h *Handler) UpdateAttendance(c fiber.Ctx) error {
	id, err := h.validator.UUIDParam(c, "id")
	if err != nil {
		return err
	}

	var req service.UpdateAttendanceRequest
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

	resp, err := h.svc.UpdateAttendance(c.Context(), id, schoolID, teacherID, req.Status)
	if err != nil {
		return err
	}

	return c.Status(http.StatusOK).JSON(resp)
}

// RegisterRoutes registers attendance routes under /api/v1/attendance.
func (h *Handler) RegisterRoutes(attendance fiber.Router) {
	// Content-Type validation applies to all mutation routes.
	attendance.Use(validation.ContentTypeMiddleware())

	// List attendance: teacher+ access.
	attendance.Get("/", rbac.RequireTeacher(h.rbacCfg), h.ListAttendance)

	// Get attendance by date: teacher+ access.
	attendance.Get("/:date", rbac.RequireTeacher(h.rbacCfg), h.GetAttendanceByDate)

	// Record attendance: teacher must be assigned to class.
	attendance.Post("/", rbac.RequireTeacher(h.rbacCfg), h.RecordAttendance)

	// Get student attendance history: teacher+ access.
	attendance.Get("/student/:id", rbac.RequireTeacher(h.rbacCfg), h.GetAttendanceByStudent)

	// Update attendance: only recording teacher can update.
	attendance.Patch("/:id", rbac.RequireTeacher(h.rbacCfg), h.UpdateAttendance)
}
