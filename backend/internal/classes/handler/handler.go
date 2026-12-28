package handler

import (
	"encoding/base64"
	"net/http"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"somotracker/internal/auth/store"
	"somotracker/internal/classes/service"
	"somotracker/internal/platform/apperr"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/logger"
	"somotracker/internal/platform/rbac"
	"somotracker/internal/platform/validation"
)

// Handler is the HTTP handler for the classes domain.
type Handler struct {
	svc       *service.Service
	authStore store.StoreInterface
	cfg       *config.Config
	log       *logger.Logger
	validator *validation.Validator
	rbacCfg   rbac.MiddlewareConfig
}

// New creates a classes handler.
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

// ListGradeYears returns all grade years for the current user's active school.
// @Summary      List grade years
// @Description  Get a paginated list of grade years for the active school
// @Tags         classes
// @Produce      json
// @Param        limit query int false "Page size (default 20, max 100)"
// @Param        offset query int false "Page offset"
// @Success      200 {object} []service.GradeYearResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Router       /api/v1/grade-years [get]
func (h *Handler) ListGradeYears(c fiber.Ctx) error {
	page, err := h.validator.Pagination(c, h.cfg.DefaultPageSize, h.cfg.MaxPageSize)
	if err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	resp, err := h.svc.ListGradeYears(c.Context(), schoolID, page.Limit, page.Offset)
	if err != nil {
		return err
	}

	return c.Status(http.StatusOK).JSON(resp)
}

// GetGradeYear returns a grade year by ID.
// @Summary      Get grade year by ID
// @Description  Get a single grade year by ID within the active school
// @Tags         classes
// @Produce      json
// @Param        id path string true "Grade year ID"
// @Success      200 {object} service.GradeYearResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/grade-years/{id} [get]
func (h *Handler) GetGradeYear(c fiber.Ctx) error {
	gradeYearID, err := h.validator.UUIDParam(c, "id")
	if err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	resp, err := h.svc.GetGradeYear(c.Context(), gradeYearID, schoolID)
	if err != nil {
		return err
	}

	return c.Status(http.StatusOK).JSON(resp)
}

// CreateGradeYear creates a new grade year.
// @Summary      Create grade year
// @Description  Create a new grade year within the active school
// @Tags         classes
// @Accept       json
// @Produce      json
// @Param        request body service.CreateGradeYearRequest true "Grade year request"
// @Success      201 {object} service.GradeYearResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Router       /api/v1/grade-years [post]
func (h *Handler) CreateGradeYear(c fiber.Ctx) error {
	var req service.CreateGradeYearRequest
	if err := h.validator.BindAndValidate(c, &req); err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	eduLevelID, err := uuid.Parse(req.EducationLevelID)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid education level ID")
	}

	resp, err := h.svc.CreateGradeYear(c.Context(), schoolID, eduLevelID, req.GradeName, req.GradeNumber)
	if err != nil {
		return err
	}

	return c.Status(http.StatusCreated).JSON(resp)
}

// UpdateGradeYear updates a grade year.
// @Summary      Update grade year
// @Description  Update a grade year's details
// @Tags         classes
// @Accept       json
// @Produce      json
// @Param        id path string true "Grade year ID"
// @Param        request body service.UpdateGradeYearRequest true "Grade year update request"
// @Success      200 {object} service.GradeYearResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/grade-years/{id} [patch]
func (h *Handler) UpdateGradeYear(c fiber.Ctx) error {
	gradeYearID, err := h.validator.UUIDParam(c, "id")
	if err != nil {
		return err
	}

	var req service.UpdateGradeYearRequest
	if err := h.validator.BindAndValidate(c, &req); err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	var eduLevelID uuid.UUID
	if req.EducationLevelID != nil {
		eduLevelID, err = uuid.Parse(*req.EducationLevelID)
		if err != nil {
			return apperr.New(apperr.INVALID_REQUEST, "invalid education level ID")
		}
	}

	var gradeName string
	if req.GradeName != nil {
		gradeName = *req.GradeName
	}

	var gradeNumber int32
	if req.GradeNumber != nil {
		gradeNumber = *req.GradeNumber
	}

	var isActive bool
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	if err := h.svc.UpdateGradeYear(c.Context(), gradeYearID, schoolID, eduLevelID, gradeName, gradeNumber, isActive); err != nil {
		return err
	}

	resp, err := h.svc.GetGradeYear(c.Context(), gradeYearID, schoolID)
	if err != nil {
		return err
	}

	return c.Status(http.StatusOK).JSON(resp)
}

// ListStreams returns all streams for the current user's active school.
// @Summary      List streams
// @Description  Get a paginated list of streams for the active school
// @Tags         classes
// @Produce      json
// @Param        limit query int false "Page size (default 20, max 100)"
// @Param        offset query int false "Page offset"
// @Success      200 {object} []service.StreamResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Router       /api/v1/streams [get]
func (h *Handler) ListStreams(c fiber.Ctx) error {
	page, err := h.validator.Pagination(c, h.cfg.DefaultPageSize, h.cfg.MaxPageSize)
	if err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	resp, err := h.svc.ListStreams(c.Context(), schoolID, page.Limit, page.Offset)
	if err != nil {
		return err
	}

	return c.Status(http.StatusOK).JSON(resp)
}

// GetStream returns a stream by ID.
// @Summary      Get stream by ID
// @Description  Get a single stream by ID within the active school
// @Tags         classes
// @Produce      json
// @Param        id path string true "Stream ID"
// @Success      200 {object} service.StreamResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/streams/{id} [get]
func (h *Handler) GetStream(c fiber.Ctx) error {
	streamID, err := h.validator.UUIDParam(c, "id")
	if err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	resp, err := h.svc.GetStream(c.Context(), streamID, schoolID)
	if err != nil {
		return err
	}

	return c.Status(http.StatusOK).JSON(resp)
}

// CreateStream creates a new stream.
// @Summary      Create stream
// @Description  Create a new stream within the active school
// @Tags         classes
// @Accept       json
// @Produce      json
// @Param        request body service.CreateStreamRequest true "Stream request"
// @Success      201 {object} service.StreamResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Router       /api/v1/streams [post]
func (h *Handler) CreateStream(c fiber.Ctx) error {
	var req service.CreateStreamRequest
	if err := h.validator.BindAndValidate(c, &req); err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	resp, err := h.svc.CreateStream(c.Context(), schoolID, req.Name, req.SortOrder)
	if err != nil {
		return err
	}

	return c.Status(http.StatusCreated).JSON(resp)
}

// UpdateStream updates a stream.
// @Summary      Update stream
// @Description  Update a stream's details
// @Tags         classes
// @Accept       json
// @Produce      json
// @Param        id path string true "Stream ID"
// @Param        request body service.UpdateStreamRequest true "Stream update request"
// @Success      200 {object} service.StreamResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/streams/{id} [patch]
func (h *Handler) UpdateStream(c fiber.Ctx) error {
	streamID, err := h.validator.UUIDParam(c, "id")
	if err != nil {
		return err
	}

	var req service.UpdateStreamRequest
	if err := h.validator.BindAndValidate(c, &req); err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	var name string
	if req.Name != nil {
		name = *req.Name
	}

	var sortOrder int32
	if req.SortOrder != nil {
		sortOrder = *req.SortOrder
	}

	var isActive bool
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	if err := h.svc.UpdateStream(c.Context(), streamID, schoolID, name, sortOrder, isActive); err != nil {
		return err
	}

	resp, err := h.svc.GetStream(c.Context(), streamID, schoolID)
	if err != nil {
		return err
	}

	return c.Status(http.StatusOK).JSON(resp)
}

// ListClasses returns all classes for the current user's active school.
// @Summary      List classes
// @Description  Get a paginated list of classes for the active school
// @Tags         classes
// @Produce      json
// @Param        limit query int false "Page size (default 20, max 100)"
// @Param        offset query int false "Page offset (used when no cursor)"
// @Param        search query string false "Search by class name"
// @Param        sort query string false "Sort column (class_name, created_at)"
// @Param        order query string false "Sort direction (asc, desc)"
// @Param        is_active query string false "Filter by active status (true/false)"
// @Param        cursor query string false "Cursor for keyset pagination (from next_cursor in previous response)"
// @Success      200 {object} service.ClassListResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Router       /api/v1/classes [get]
func (h *Handler) ListClasses(c fiber.Ctx) error {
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
	validSort := map[string]bool{"class_name": true, "created_at": true}
	if !validSort[sortBy] {
		sortBy = "created_at"
		sortOrder = "desc"
	}
	if sortOrder != "asc" && sortOrder != "desc" {
		sortOrder = "desc"
	}

	// Active status filter: true/false.
	isActiveParam := c.Query("is_active")

	var cursorCreatedAt time.Time
	var cursorID uuid.UUID
	if cursorStr := c.Query("cursor"); cursorStr != "" {
		var err error
		cursorCreatedAt, cursorID, err = decodeCursor(cursorStr)
		if err != nil {
			return apperr.New(apperr.INVALID_REQUEST, "invalid cursor")
		}
	}

	resp, err := h.svc.ListClasses(c.Context(), schoolID, page.Limit, page.Offset, search, sortBy, sortOrder, isActiveParam, cursorCreatedAt, cursorID)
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

// GetClass returns a class by ID.
// @Summary      Get class by ID
// @Description  Get a single class by ID within the active school
// @Tags         classes
// @Produce      json
// @Param        id path string true "Class ID"
// @Success      200 {object} service.ClassResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/classes/{id} [get]
func (h *Handler) GetClass(c fiber.Ctx) error {
	classID, err := h.validator.UUIDParam(c, "id")
	if err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	resp, err := h.svc.GetClass(c.Context(), classID, schoolID)
	if err != nil {
		return err
	}

	return c.Status(http.StatusOK).JSON(resp)
}

// CreateClass creates a new class.
// @Summary      Create class
// @Description  Create a new class within the active school
// @Tags         classes
// @Accept       json
// @Produce      json
// @Param        request body service.CreateClassRequest true "Class request"
// @Success      201 {object} service.ClassResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Router       /api/v1/classes [post]
func (h *Handler) CreateClass(c fiber.Ctx) error {
	var req service.CreateClassRequest
	if err := h.validator.BindAndValidate(c, &req); err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	gradeYearID, err := uuid.Parse(req.GradeYearID)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid grade year ID")
	}

	streamID, err := uuid.Parse(req.StreamID)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid stream ID")
	}

	resp, err := h.svc.CreateClass(c.Context(), schoolID, gradeYearID, streamID, req.ClassName)
	if err != nil {
		return err
	}

	return c.Status(http.StatusCreated).JSON(resp)
}

// UpdateClass updates a class.
// @Summary      Update class
// @Description  Update a class's details
// @Tags         classes
// @Accept       json
// @Produce      json
// @Param        id path string true "Class ID"
// @Param        request body service.UpdateClassRequest true "Class update request"
// @Success      200 {object} service.ClassResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/classes/{id} [patch]
func (h *Handler) UpdateClass(c fiber.Ctx) error {
	classID, err := h.validator.UUIDParam(c, "id")
	if err != nil {
		return err
	}

	var req service.UpdateClassRequest
	if err := h.validator.BindAndValidate(c, &req); err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	var gradeYearID uuid.UUID
	if req.GradeYearID != nil {
		gradeYearID, err = uuid.Parse(*req.GradeYearID)
		if err != nil {
			return apperr.New(apperr.INVALID_REQUEST, "invalid grade year ID")
		}
	}

	var streamID uuid.UUID
	if req.StreamID != nil {
		streamID, err = uuid.Parse(*req.StreamID)
		if err != nil {
			return apperr.New(apperr.INVALID_REQUEST, "invalid stream ID")
		}
	}

	var className string
	if req.ClassName != nil {
		className = *req.ClassName
	}

	var isActive bool
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	if err := h.svc.UpdateClass(c.Context(), classID, schoolID, gradeYearID, streamID, className, isActive); err != nil {
		return err
	}

	resp, err := h.svc.GetClass(c.Context(), classID, schoolID)
	if err != nil {
		return err
	}

	return c.Status(http.StatusOK).JSON(resp)
}

// RegisterRoutes registers class routes under /api/v1/classes, /api/v1/streams, and /api/v1/grade-years.
func (h *Handler) RegisterRoutes(classes fiber.Router) {
	// Content-Type validation applies to all class routes.
	classes.Use(validation.ContentTypeMiddleware())

	// Grade years
	classes.Get("/grade-years", rbac.RequireGuardian(h.rbacCfg), h.ListGradeYears)
	classes.Post("/grade-years", rbac.RequireAdmin(h.rbacCfg), h.CreateGradeYear)
	classes.Get("/grade-years/:id", rbac.RequireGuardian(h.rbacCfg), h.GetGradeYear)
	classes.Patch("/grade-years/:id", rbac.RequireAdmin(h.rbacCfg), h.UpdateGradeYear)

	// Streams
	classes.Get("/streams", rbac.RequireGuardian(h.rbacCfg), h.ListStreams)
	classes.Post("/streams", rbac.RequireAdmin(h.rbacCfg), h.CreateStream)
	classes.Get("/streams/:id", rbac.RequireGuardian(h.rbacCfg), h.GetStream)
	classes.Patch("/streams/:id", rbac.RequireAdmin(h.rbacCfg), h.UpdateStream)

	// Classes
	classes.Get("/classes", rbac.RequireGuardian(h.rbacCfg), h.ListClasses)
	classes.Post("/classes", rbac.RequireAdmin(h.rbacCfg), h.CreateClass)
	classes.Get("/classes/:id", rbac.RequireGuardian(h.rbacCfg), h.GetClass)
	classes.Patch("/classes/:id", rbac.RequireAdmin(h.rbacCfg), h.UpdateClass)
}
