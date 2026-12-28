package handler

import (
	"encoding/base64"
	"net/http"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"somotracker/internal/auth/store"
	"somotracker/internal/guardians/service"
	"somotracker/internal/platform/apperr"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/logger"
	"somotracker/internal/platform/rbac"
	"somotracker/internal/platform/validation"
)

// Handler is the HTTP handler for the guardians domain.
type Handler struct {
	svc       *service.Service
	authStore store.StoreInterface
	cfg       *config.Config
	log       *logger.Logger
	validator *validation.Validator
	rbacCfg   rbac.MiddlewareConfig
}

// New creates a guardians handler.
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

// ListGuardians returns all guardians for the current user's active school.
// @Summary      List guardians
// @Description  Get a paginated list of guardians for the active school
// @Tags         guardians
// @Produce      json
// @Param        limit query int false "Page size (default 20, max 100)"
// @Param        offset query int false "Page offset (used when no cursor)"
// @Param        search query string false "Search by full name, phone, or email"
// @Param        sort query string false "Sort column (full_name, created_at)"
// @Param        order query string false "Sort direction (asc, desc)"
// @Param        relationship query string false "Filter by relationship (repeat for multiple, e.g. ?relationship=father&relationship=mother)"
// @Param        is_emergency_contact query string false "Filter by emergency contact (true/false)"
// @Param        cursor query string false "Cursor for keyset pagination (from next_cursor in previous response)"
// @Success      200 {object} service.GuardianListResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Router       /api/v1/guardians [get]
func (h *Handler) ListGuardians(c fiber.Ctx) error {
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

	// Relationship filter: repeated query params.
	relationships := make([]string, 0)
	for key, value := range c.RequestCtx().QueryArgs().All() {
		if string(key) == "relationship" {
			relationships = append(relationships, string(value))
		}
	}
	relationshipParam := ""
	if len(relationships) > 0 {
		filtered := make([]string, 0, len(relationships))
		for _, r := range relationships {
			if r != "" {
				filtered = append(filtered, r)
			}
		}
		if len(filtered) > 0 {
			relationshipParam = strings.Join(filtered, ",")
		}
	}

	// Emergency contact filter: single value.
	isEmergencyContactParam := c.Query("is_emergency_contact")

	var cursorCreatedAt time.Time
	var cursorID uuid.UUID
	if cursorStr := c.Query("cursor"); cursorStr != "" {
		var err error
		cursorCreatedAt, cursorID, err = decodeCursor(cursorStr)
		if err != nil {
			return apperr.New(apperr.INVALID_REQUEST, "invalid cursor")
		}
	}

	resp, err := h.svc.ListGuardians(c.Context(), schoolID, page.Limit, page.Offset, search, sortBy, sortOrder, relationshipParam, isEmergencyContactParam, cursorCreatedAt, cursorID)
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

// GetGuardian returns a guardian by ID.
// @Summary      Get guardian by ID
// @Description  Get a single guardian by ID within the active school
// @Tags         guardians
// @Produce      json
// @Param        id path string true "Guardian ID"
// @Success      200 {object} service.GuardianResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/guardians/{id} [get]
func (h *Handler) GetGuardian(c fiber.Ctx) error {
	guardianID, err := h.validator.UUIDParam(c, "id")
	if err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	resp, err := h.svc.GetGuardian(c.Context(), guardianID, schoolID)
	if err != nil {
		return err
	}

	return c.Status(http.StatusOK).JSON(resp)
}

// CreateGuardian creates a new guardian.
// @Summary      Create guardian
// @Description  Create a new guardian within the active school
// @Tags         guardians
// @Accept       json
// @Produce      json
// @Param        request body service.CreateGuardianRequest true "Guardian request"
// @Success      201 {object} service.GuardianResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Router       /api/v1/guardians [post]
func (h *Handler) CreateGuardian(c fiber.Ctx) error {
	var req service.CreateGuardianRequest
	if err := h.validator.BindAndValidate(c, &req); err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	resp, err := h.svc.CreateGuardian(c.Context(), schoolID, req.FullName, req.Phone, req.Email, req.Relationship, req.Address, req.IsEmergencyContact)
	if err != nil {
		return err
	}

	return c.Status(http.StatusCreated).JSON(resp)
}

// UpdateGuardian updates a guardian.
// @Summary      Update guardian
// @Description  Update a guardian's contact information
// @Tags         guardians
// @Accept       json
// @Produce      json
// @Param        id path string true "Guardian ID"
// @Param        request body service.UpdateGuardianRequest true "Guardian update request"
// @Success      200 {object} service.GuardianResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/guardians/{id} [patch]
func (h *Handler) UpdateGuardian(c fiber.Ctx) error {
	guardianID, err := h.validator.UUIDParam(c, "id")
	if err != nil {
		return err
	}

	var req service.UpdateGuardianRequest
	if err := h.validator.BindAndValidate(c, &req); err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	var fullName string
	if req.FullName != nil {
		fullName = *req.FullName
	}

	var phone string
	if req.Phone != nil {
		phone = *req.Phone
	}

	var email string
	if req.Email != nil {
		email = *req.Email
	}

	var relationship string
	if req.Relationship != nil {
		relationship = *req.Relationship
	}

	var address string
	if req.Address != nil {
		address = *req.Address
	}

	var isEmergencyContact bool
	if req.IsEmergencyContact != nil {
		isEmergencyContact = *req.IsEmergencyContact
	}

	if err := h.svc.UpdateGuardian(c.Context(), guardianID, schoolID, fullName, phone, email, relationship, address, isEmergencyContact); err != nil {
		return err
	}

	resp, err := h.svc.GetGuardian(c.Context(), guardianID, schoolID)
	if err != nil {
		return err
	}

	return c.Status(http.StatusOK).JSON(resp)
}

// DeleteGuardian soft-deletes a guardian.
// @Summary      Delete guardian
// @Description  Soft-delete a guardian
// @Tags         guardians
// @Produce      json
// @Param        id path string true "Guardian ID"
// @Success      200 {object} map[string]interface{}
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/guardians/{id} [delete]
func (h *Handler) DeleteGuardian(c fiber.Ctx) error {
	guardianID, err := h.validator.UUIDParam(c, "id")
	if err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}

	if err := h.svc.DeleteGuardian(c.Context(), guardianID, schoolID); err != nil {
		return err
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"ok":      true,
		"message": "guardian deleted",
	})
}

// CreateStudentGuardian creates a student-guardian link.
// @Summary      Link student to guardian
// @Description  Link a student to a guardian
// @Tags         guardians
// @Accept       json
// @Produce      json
// @Param        request body service.CreateStudentGuardianRequest true "Student-guardian link request"
// @Success      201 {object} service.StudentGuardianResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Router       /api/v1/student-guardians [post]
func (h *Handler) CreateStudentGuardian(c fiber.Ctx) error {
	var req service.CreateStudentGuardianRequest
	if err := h.validator.BindAndValidate(c, &req); err != nil {
		return err
	}

	studentID, err := uuid.Parse(req.StudentID)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid student ID")
	}

	guardianID, err := uuid.Parse(req.GuardianID)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid guardian ID")
	}

	resp, err := h.svc.CreateStudentGuardian(c.Context(), studentID, guardianID, req.IsPrimary)
	if err != nil {
		return err
	}

	return c.Status(http.StatusCreated).JSON(resp)
}

// DeleteStudentGuardian removes a student-guardian link.
// @Summary      Unlink student from guardian
// @Description  Remove a student-guardian link
// @Tags         guardians
// @Produce      json
// @Param        id path string true "Student-guardian link ID"
// @Success      200 {object} map[string]interface{}
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/student-guardians/{id} [delete]
func (h *Handler) DeleteStudentGuardian(c fiber.Ctx) error {
	linkID, err := h.validator.UUIDParam(c, "id")
	if err != nil {
		return err
	}

	if err := h.svc.DeleteStudentGuardian(c.Context(), linkID); err != nil {
		return err
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"ok":      true,
		"message": "student-guardian link removed",
	})
}

// RegisterRoutes registers guardian routes under /api/v1/guardians and /api/v1/student-guardians.
func (h *Handler) RegisterRoutes(guardians fiber.Router) {
	// Content-Type validation applies to all guardian routes.
	guardians.Use(validation.ContentTypeMiddleware())

	// Guardians
	guardians.Get("/guardians", rbac.RequireAdmin(h.rbacCfg), h.ListGuardians)
	guardians.Post("/guardians", rbac.RequireAdmin(h.rbacCfg), h.CreateGuardian)
	guardians.Get("/guardians/:id", rbac.RequireAdmin(h.rbacCfg), h.GetGuardian)
	guardians.Patch("/guardians/:id", rbac.RequireAdmin(h.rbacCfg), h.UpdateGuardian)
	guardians.Delete("/guardians/:id", rbac.RequireAdmin(h.rbacCfg), h.DeleteGuardian)

	// Student-guardians
	guardians.Post("/student-guardians", rbac.RequireAdmin(h.rbacCfg), h.CreateStudentGuardian)
	guardians.Delete("/student-guardians/:id", rbac.RequireAdmin(h.rbacCfg), h.DeleteStudentGuardian)
}
