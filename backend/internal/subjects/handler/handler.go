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
	"somotracker/internal/schools/service"
	systemsStoreGen "somotracker/internal/systems/store/gen"
)

// SystemSubjectResponse represents a system-level subject in the catalog.
type SystemSubjectResponse struct {
	ID                  string    `json:"id"`
	Code                string    `json:"code"`
	Name                string    `json:"name"`
	IsCompulsoryDefault bool      `json:"is_compulsory_default"`
	LevelName           string    `json:"level_name"`
	LevelSortOrder      int32     `json:"level_sort_order"`
	CreatedAt           time.Time `json:"created_at"`
}

// SystemSubjectListResponse is the response for listing system subjects.
type SystemSubjectListResponse struct {
	Subjects []SystemSubjectResponse `json:"subjects"`
}

// SchoolSubjectWithLevelResponse represents a school subject with education level info.
type SchoolSubjectWithLevelResponse struct {
	ID               string    `json:"id"`
	SchoolID         string    `json:"school_id"`
	EducationLevelID string    `json:"education_level_id"`
	Code             string    `json:"code"`
	Name             string    `json:"name"`
	IsCompulsory     bool      `json:"is_compulsory"`
	IsActive         bool      `json:"is_active"`
	CreatedAt        time.Time `json:"created_at"`
	LevelName        string    `json:"level_name"`
	LevelSortOrder   int32     `json:"level_sort_order"`
}

// SchoolSubjectListResponse is the paginated response for listing school subjects.
type SchoolSubjectListResponse struct {
	Subjects   []SchoolSubjectWithLevelResponse `json:"subjects"`
	Limit      int32                            `json:"limit"`
	Offset     int32                            `json:"offset"`
	NextCursor string                           `json:"next_cursor,omitempty"`
	HasMore    bool                             `json:"has_more"`
}

// Handler is the HTTP handler for the subjects domain.
type Handler struct {
	schoolsSvc *service.Service
	systemsSvc *systemsStoreGen.Queries
	cfg        *config.Config
	log        *logger.Logger
	validator  *validation.Validator
	rbacCfg    rbac.MiddlewareConfig
}

// New creates a subjects handler.
func New(schoolsSvc *service.Service, systemsSvc *systemsStoreGen.Queries, cfg *config.Config, log *logger.Logger, rbacCfg rbac.MiddlewareConfig) *Handler {
	return &Handler{
		schoolsSvc: schoolsSvc,
		systemsSvc: systemsSvc,
		cfg:        cfg,
		log:        log,
		validator:  validation.New(),
		rbacCfg:    rbacCfg,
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

// requireSchoolAccess verifies the authenticated user has an active membership
// on the given school. Used for BFLA protection on mutation endpoints.
func requireSchoolAccess(c fiber.Ctx, svc *service.Service, schoolID uuid.UUID) error {
	userID, err := getUserID(c)
	if err != nil {
		return err
	}
	return svc.CheckSchoolAccess(c.Context(), userID, schoolID)
}

// parseSubjectID parses the subjectId path parameter into a UUID.
func parseSubjectID(c fiber.Ctx) (uuid.UUID, error) {
	subjectIDStr := c.Params("subjectId")
	if subjectIDStr == "" {
		return uuid.Nil, apperr.New(apperr.INVALID_REQUEST, "subjectId is required")
	}
	subjectID, err := uuid.Parse(subjectIDStr)
	if err != nil {
		return uuid.Nil, apperr.New(apperr.INVALID_REQUEST, "invalid subjectId")
	}
	return subjectID, nil
}

// ListSystemSubjects returns all system-level subjects (catalog).
// @Summary      List system subjects
// @Description  Get all system-level subjects from the catalog
// @Tags         subjects
// @Produce      json
// @Param        education_system_id query string true "Education system ID"
// @Param        limit query int false "Page size"
// @Param        offset query int false "Page offset"
// @Success      200 {object} handler.SystemSubjectListResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Router       /api/v1/subjects [get]
func (h *Handler) ListSystemSubjects(c fiber.Ctx) error {
	// We require an education_system_id to list subjects
	educationSystemIDStr := c.Query("education_system_id")
	if educationSystemIDStr == "" {
		return apperr.New(apperr.INVALID_REQUEST, "education_system_id is required")
	}
	educationSystemID, err := uuid.Parse(educationSystemIDStr)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid education_system_id")
	}

	subjects, err := h.systemsSvc.ListEducationSystemSubjects(c.Context(), educationSystemID)
	if err != nil {
		return err
	}

	resp := SystemSubjectListResponse{
		Subjects: make([]SystemSubjectResponse, len(subjects)),
	}
	for i, subj := range subjects {
		resp.Subjects[i] = SystemSubjectResponse{
			ID:                  subj.ID.String(),
			Code:                subj.Code,
			Name:                subj.Name,
			IsCompulsoryDefault: subj.IsCompulsoryDefault,
			LevelName:           subj.LevelName,
			LevelSortOrder:      subj.SortOrder,
			CreatedAt:           subj.CreatedAt,
		}
	}

	return c.Status(http.StatusOK).JSON(resp)
}

// ListSchoolSubjects returns all active subjects for the active school.
// @Summary      List school subjects
// @Description  Get all active subjects for the active school with education level info
// @Tags         subjects
// @Produce      json
// @Param        education_level_id query string false "Filter by education level ID"
// @Param        search query string false "Search by code or name"
// @Param        is_compulsory query string false "Filter by compulsory (true/false)"
// @Param        is_active query string false "Filter by active status (true/false)"
// @Param        sort query string false "Sort column (code, name, level_name)"
// @Param        order query string false "Sort direction (asc, desc)"
// @Param        limit query int false "Page size"
// @Param        offset query int false "Page offset"
// @Success      200 {object} handler.SchoolSubjectListResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/school-subjects [get]
func (h *Handler) ListSchoolSubjects(c fiber.Ctx) error {
	page, err := h.validator.Pagination(c, h.cfg.DefaultPageSize, h.cfg.MaxPageSize)
	if err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}
	if err := requireSchoolAccess(c, h.schoolsSvc, schoolID); err != nil {
		return err
	}

	var educationLevelID uuid.NullUUID
	educationLevelIDStr := c.Query("education_level_id")
	if educationLevelIDStr != "" {
		parsedID, err := uuid.Parse(educationLevelIDStr)
		if err != nil {
			return apperr.New(apperr.INVALID_REQUEST, "invalid education_level_id")
		}
		educationLevelID = uuid.NullUUID{UUID: parsedID, Valid: true}
	}

	search := c.Query("search")

	var isCompulsory string
	isCompulsoryStr := c.Query("is_compulsory")
	if isCompulsoryStr != "" {
		if isCompulsoryStr != "true" && isCompulsoryStr != "false" {
			return apperr.New(apperr.INVALID_REQUEST, "is_compulsory must be true or false")
		}
		isCompulsory = isCompulsoryStr
	}

	var isActive string
	isActiveStr := c.Query("is_active")
	if isActiveStr != "" {
		if isActiveStr != "true" && isActiveStr != "false" {
			return apperr.New(apperr.INVALID_REQUEST, "is_active must be true or false")
		}
		isActive = isActiveStr
	}

	sortBy := c.Query("sort")
	sortOrder := c.Query("order")
	validSort := map[string]bool{"code": true, "name": true, "level_name": true}
	if !validSort[sortBy] {
		sortBy = "code"
		sortOrder = "asc"
	}
	if sortOrder != "asc" && sortOrder != "desc" {
		sortOrder = "asc"
	}

	rows, hasMore, nextCursor := h.schoolsSvc.GetSchoolSubjectsWithLevel(
		c.Context(), schoolID, educationLevelID, page.Limit, page.Offset,
		search, isCompulsory, isActive, sortBy, sortOrder,
	)

	resp := SchoolSubjectListResponse{
		Subjects:   make([]SchoolSubjectWithLevelResponse, len(rows)),
		Limit:      page.Limit,
		Offset:     page.Offset,
		NextCursor: nextCursor,
		HasMore:    hasMore,
	}
	for i, subj := range rows {
		resp.Subjects[i] = SchoolSubjectWithLevelResponse{
			ID:               subj.ID.String(),
			SchoolID:         subj.SchoolID.String(),
			EducationLevelID: subj.EducationLevelID.String(),
			Code:             subj.Code,
			Name:             subj.Name,
			IsCompulsory:     subj.IsCompulsory,
			IsActive:         subj.IsActive,
			CreatedAt:        subj.CreatedAt,
			LevelName:        subj.LevelName,
			LevelSortOrder:   subj.SortOrder,
		}
	}
	return c.Status(http.StatusOK).JSON(resp)
}

// CreateSchoolSubject creates a new school subject.
// @Summary      Create school subject
// @Description  Create/activate a subject for the active school
// @Tags         subjects
// @Accept       json
// @Produce      json
// @Param        request body service.SchoolSubjectInput true "School subject"
// @Success      200 {object} service.SchoolSubjectResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Router       /api/v1/school-subjects [post]
func (h *Handler) CreateSchoolSubject(c fiber.Ctx) error {
	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}
	if err := requireSchoolAccess(c, h.schoolsSvc, schoolID); err != nil {
		return err
	}

	var subj service.SchoolSubjectInput
	if err := h.validator.BindAndValidate(c, &subj); err != nil {
		return err
	}

	resp, err := h.schoolsSvc.CreateSchoolSubject(c.Context(), schoolID, subj)
	if err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(resp)
}

// GetSchoolSubject returns a single school subject by ID.
// @Summary      Get school subject
// @Description  Get a school subject by ID with education level info
// @Tags         subjects
// @Produce      json
// @Param        subjectId path string true "Subject ID"
// @Success      200 {object} handler.SchoolSubjectWithLevelResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/school-subjects/{subjectId} [get]
func (h *Handler) GetSchoolSubject(c fiber.Ctx) error {
	subjectID, err := parseSubjectID(c)
	if err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}
	if err := requireSchoolAccess(c, h.schoolsSvc, schoolID); err != nil {
		return err
	}

	// Fetch subject with level info
	subjectRows, _, _ := h.schoolsSvc.GetSchoolSubjectsWithLevel(c.Context(), schoolID, uuid.NullUUID{UUID: subjectID, Valid: true}, 1, 0, "", "", "", "code", "asc")
	if len(subjectRows) == 0 {
		return apperr.New(apperr.NOT_FOUND, "subject not found")
	}

	subj := subjectRows[0]
	resp := SchoolSubjectWithLevelResponse{
		ID:               subj.ID.String(),
		SchoolID:         subj.SchoolID.String(),
		EducationLevelID: subj.EducationLevelID.String(),
		Code:             subj.Code,
		Name:             subj.Name,
		IsCompulsory:     subj.IsCompulsory,
		IsActive:         subj.IsActive,
		CreatedAt:        subj.CreatedAt,
		LevelName:        subj.LevelName,
		LevelSortOrder:   subj.SortOrder,
	}
	return c.Status(http.StatusOK).JSON(resp)
}

// UpdateSchoolSubjectFlags updates the compulsory/active flags of a school subject.
// @Summary      Update school subject flags
// @Description  Update compulsory/active flags of a school subject
// @Tags         subjects
// @Accept       json
// @Produce      json
// @Param        subjectId path string true "Subject ID"
// @Param        request body object true "Subject flags"
// @Success      200 {object} map[string]interface{}
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/school-subjects/{subjectId} [patch]
func (h *Handler) UpdateSchoolSubjectFlags(c fiber.Ctx) error {
	subjectID, err := parseSubjectID(c)
	if err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}
	if err := requireSchoolAccess(c, h.schoolsSvc, schoolID); err != nil {
		return err
	}

	type PatchSubjectRequest struct {
		IsCompulsory *bool `json:"is_compulsory,omitempty"`
		IsActive     *bool `json:"is_active,omitempty"`
	}
	var req PatchSubjectRequest
	if err := h.validator.BindAndValidate(c, &req); err != nil {
		return err
	}

	if req.IsCompulsory == nil && req.IsActive == nil {
		return apperr.New(apperr.INVALID_REQUEST, "at least one of is_compulsory or is_active is required")
	}

	isCompulsory := false
	isActive := false
	if req.IsCompulsory != nil {
		isCompulsory = *req.IsCompulsory
	}
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	if err := h.schoolsSvc.UpdateSchoolSubjectFlags(c.Context(), subjectID, schoolID, isCompulsory, isActive); err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"ok": true})
}

// RegisterRoutes registers subject routes under /api/v1.
func (h *Handler) RegisterRoutes(router fiber.Router) {
	// System subjects catalog (flat path)
	systemSubjects := router.Group("/subjects")
	systemSubjects.Get("/", rbac.RequireGuardian(h.rbacCfg), h.ListSystemSubjects)

	// School subjects (flat path)
	schoolSubjects := router.Group("/school-subjects")
	schoolSubjects.Get("/", rbac.RequireGuardian(h.rbacCfg), h.ListSchoolSubjects)
	schoolSubjects.Post("/", rbac.RequireAdmin(h.rbacCfg), h.CreateSchoolSubject)
	schoolSubjects.Get("/:subjectId", rbac.RequireGuardian(h.rbacCfg), h.GetSchoolSubject)
	schoolSubjects.Patch("/:subjectId", rbac.RequireAdmin(h.rbacCfg), h.UpdateSchoolSubjectFlags)
}