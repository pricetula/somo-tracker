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
	"somotracker/internal/teachers/service"
)

// Handler is the HTTP handler for the teachers domain.
type Handler struct {
	svc       *service.Service
	authStore store.StoreInterface
	cfg       *config.Config
	log       *logger.Logger
	validator *validation.Validator
	rbacCfg   rbac.MiddlewareConfig
}

// New creates a teachers handler.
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

// ListTeachers returns all teachers for the current user's active school.
// @Summary      List teachers
// @Description  Get a paginated list of teachers for the active school
// @Tags         teachers
// @Produce      json
// @Param        limit query int false "Page size (default 20, max 100)"
// @Param        offset query int false "Page offset (used when no cursor)"
// @Param        search query string false "Search by full name or employee number"
// @Param        sort query string false "Sort column (full_name, created_at)"
// @Param        order query string false "Sort direction (asc, desc)"
// @Param        cursor query string false "Cursor for keyset pagination (from next_cursor in previous response)"
// @Success      200 {object} service.TeacherListResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Router       /api/v1/teachers [get]
func (h *Handler) ListTeachers(c fiber.Ctx) error {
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
	validSort := map[string]bool{"full_name": true, "created_at": true}
	if !validSort[sortBy] {
		sortBy = "created_at"
		sortOrder = "desc"
	}
	if sortOrder != "asc" && sortOrder != "desc" {
		sortOrder = "desc"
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

	resp, err := h.svc.ListTeachers(c.Context(), schoolID, page.Limit, page.Offset, search, sortBy, sortOrder, cursorCreatedAt, cursorID)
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

// GetTeacher returns a teacher by ID.
// @Summary      Get teacher by ID
// @Description  Get a single teacher by ID within the active school
// @Tags         teachers
// @Produce      json
// @Param        id path string true "Teacher ID"
// @Success      200 {object} service.TeacherResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/teachers/{id} [get]
func (h *Handler) GetTeacher(c fiber.Ctx) error {
	teacherID, err := h.validator.UUIDParam(c, "id")
	if err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	resp, err := h.svc.GetTeacher(c.Context(), teacherID, schoolID)
	if err != nil {
		return err
	}

	return c.Status(http.StatusOK).JSON(resp)
}

// CreateTeacher creates a new teacher.
// @Summary      Create teacher
// @Description  Create a new teacher within the active school
// @Tags         teachers
// @Accept       json
// @Produce      json
// @Param        request body service.CreateTeacherRequest true "Teacher request"
// @Success      201 {object} service.TeacherResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Router       /api/v1/teachers [post]
func (h *Handler) CreateTeacher(c fiber.Ctx) error {
	var req service.CreateTeacherRequest
	if err := h.validator.BindAndValidate(c, &req); err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	resp, err := h.svc.CreateTeacher(c.Context(), schoolID, req.EmployeeNumber, req.FullName)
	if err != nil {
		return err
	}

	return c.Status(http.StatusCreated).JSON(resp)
}

// UpdateTeacher updates a teacher.
// @Summary      Update teacher
// @Description  Update a teacher's employee number and full name
// @Tags         teachers
// @Accept       json
// @Produce      json
// @Param        id path string true "Teacher ID"
// @Param        request body service.UpdateTeacherRequest true "Teacher update request"
// @Success      200 {object} service.TeacherResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/teachers/{id} [patch]
func (h *Handler) UpdateTeacher(c fiber.Ctx) error {
	teacherID, err := h.validator.UUIDParam(c, "id")
	if err != nil {
		return err
	}

	var req service.UpdateTeacherRequest
	if err := h.validator.BindAndValidate(c, &req); err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	var employeeNumber string
	if req.EmployeeNumber != nil {
		employeeNumber = *req.EmployeeNumber
	}

	var fullName string
	if req.FullName != nil {
		fullName = *req.FullName
	}

	if err := h.svc.UpdateTeacher(c.Context(), teacherID, schoolID, employeeNumber, fullName); err != nil {
		return err
	}

	resp, err := h.svc.GetTeacher(c.Context(), teacherID, schoolID)
	if err != nil {
		return err
	}

	return c.Status(http.StatusOK).JSON(resp)
}

// DeleteTeacher soft-deletes a teacher.
// @Summary      Delete teacher
// @Description  Soft-delete a teacher
// @Tags         teachers
// @Produce      json
// @Param        id path string true "Teacher ID"
// @Success      200 {object} map[string]interface{}
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/teachers/{id} [delete]
func (h *Handler) DeleteTeacher(c fiber.Ctx) error {
	teacherID, err := h.validator.UUIDParam(c, "id")
	if err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	if err := h.svc.DeleteTeacher(c.Context(), teacherID, schoolID); err != nil {
		return err
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"ok":      true,
		"message": "teacher deleted",
	})
}

// RegisterRoutes registers teacher routes under /api/v1/teachers.
func (h *Handler) RegisterRoutes(teachers fiber.Router) {
	// Content-Type validation applies to all teacher routes.
	teachers.Use(validation.ContentTypeMiddleware())

	// List teachers: requires an authenticated session on the active school with guardian role.
	teachers.Get("/", rbac.RequireGuardian(h.rbacCfg), h.ListTeachers)

	// Get teacher by ID: requires guardian role.
	teachers.Get("/:id", rbac.RequireGuardian(h.rbacCfg), h.GetTeacher)

	// Create teacher: requires admin or owner role.
	teachers.Post("/", rbac.RequireAdmin(h.rbacCfg), h.CreateTeacher)

	// Update teacher: requires admin or owner role.
	teachers.Patch("/:id", rbac.RequireAdmin(h.rbacCfg), h.UpdateTeacher)

	// Delete teacher: requires admin or owner role.
	teachers.Delete("/:id", rbac.RequireAdmin(h.rbacCfg), h.DeleteTeacher)
}
