package handler

import (
	"crypto/sha256"
	"net/http"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"somotracker/internal/auth/store"
	"somotracker/internal/platform/apperr"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/logger"
	"somotracker/internal/platform/rbac"
	"somotracker/internal/platform/validation"
	"somotracker/internal/schools/service"
)

// Handler is the HTTP handler for the schools domain.
type Handler struct {
	svc       *service.Service
	authStore store.StoreInterface
	cfg       *config.Config
	log       *logger.Logger
	validator *validation.Validator
	rbacCfg   rbac.MiddlewareConfig
}

// New creates a schools handler.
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
// on the given school. Used for BFLA protection on mutation endpoints.
func requireSchoolAccess(c fiber.Ctx, svc *service.Service, schoolID uuid.UUID) error {
	userID, err := getUserID(c)
	if err != nil {
		return err
	}
	return svc.CheckSchoolAccess(c.Context(), userID, schoolID)
}

// ListSchools returns all schools for the current user.
// @Summary      List schools
// @Description  Get all schools for the current user
// @Tags         schools
// @Produce      json
// @Param        limit query int false "Page size"
// @Param        offset query int false "Page offset"
// @Success      200 {object} service.SchoolListResponse
// @Router       /api/v1/schools [get]
func (h *Handler) ListSchools(c fiber.Ctx) error {
	page, err := h.validator.Pagination(c, h.cfg.DefaultPageSize, h.cfg.MaxPageSize)
	if err != nil {
		return err
	}
	userID, err := getUserID(c)
	if err != nil {
		return err
	}

	resp, err := h.svc.ListSchools(c.Context(), userID, page.Limit, page.Offset)
	if err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(resp)
}

// GetSchool returns a school by ID with its full configuration.
// @Summary      Get school by ID
// @Description  Get a school with its full configuration by ID
// @Tags         schools
// @Produce      json
// @Param        schoolId path string true "School ID"
// @Success      200 {object} service.SchoolConfigResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/schools/{schoolId} [get]
func (h *Handler) GetSchool(c fiber.Ctx) error {
	schoolID, err := parseSchoolID(c)
	if err != nil {
		return err
	}

	if err := requireSchoolAccess(c, h.svc, schoolID); err != nil {
		return err
	}

	resp, err := h.svc.GetSchoolConfig(c.Context(), schoolID)
	if err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(resp)
}

// parseSchoolID parses the schoolId path parameter into a UUID.
func parseSchoolID(c fiber.Ctx) (uuid.UUID, error) {
	schoolIDStr := c.Params("schoolId")
	if schoolIDStr == "" {
		return uuid.Nil, apperr.New(apperr.INVALID_REQUEST, "schoolId is required")
	}
	schoolID, err := uuid.Parse(schoolIDStr)
	if err != nil {
		return uuid.Nil, apperr.New(apperr.INVALID_REQUEST, "invalid schoolId")
	}
	return schoolID, nil
}

// GetActiveSchool returns the active school from the user's session.
// @Summary      Get active school
// @Description  Get the active school from the current session
// @Tags         schools
// @Produce      json
// @Success      200 {object} service.SchoolResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/schools/active [get]
func (h *Handler) GetActiveSchool(c fiber.Ctx) error {
	sessionToken := c.Cookies(h.cfg.SessionCookieName)
	if sessionToken == "" {
		return apperr.New(apperr.UNAUTHENTICATED, "session cookie not found")
	}
	tokenHash := sha256.Sum256([]byte(sessionToken))
	session, err := h.authStore.GetSessionByTokenHash(c.Context(), tokenHash[:])
	if err != nil {
		return apperr.New(apperr.UNAUTHENTICATED, "session not found")
	}

	if !session.ActiveSchoolID.Valid {
		return apperr.New(apperr.INVALID_REQUEST, "no active school in session")
	}

	resp, err := h.svc.GetSchoolResponse(c.Context(), session.ActiveSchoolID.UUID)
	if err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(resp)
}

// PatchSchool updates basic school information.
// @Summary      Update school
// @Description  Update basic school information for a school
// @Tags         schools
// @Accept       json
// @Produce      json
// @Param        schoolId path string true "School ID"
// @Param        request body object true "School update request"
// @Success      200 {object} map[string]interface{}
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/schools/{schoolId} [patch]
func (h *Handler) PatchSchool(c fiber.Ctx) error {
	schoolID, err := parseSchoolID(c)
	if err != nil {
		return err
	}

	if err := requireSchoolAccess(c, h.svc, schoolID); err != nil {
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

// CreateSchoolSubject creates a single school subject.
// @Summary      Create school subject
// @Description  Create a new subject for the active school
// @Tags         schools
// @Accept       json
// @Produce      json
// @Param        request body service.SchoolSubjectInput true "School subject"
// @Success      200 {object} service.SchoolSubjectResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Router       /api/v1/schools/subjects [post]
func (h *Handler) CreateSchoolSubject(c fiber.Ctx) error {
	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}
	if err := requireSchoolAccess(c, h.svc, schoolID); err != nil {
		return err
	}

	var subj service.SchoolSubjectInput
	if err := h.validator.BindAndValidate(c, &subj); err != nil {
		return err
	}

	resp, err := h.svc.CreateSchoolSubject(c.Context(), schoolID, subj)
	if err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(resp)
}

// PatchSchoolSubject updates the compulsory/active flags of a subject.
// @Summary      Update school subject flags
// @Description  Update compulsory/active flags of a school subject
// @Tags         schools
// @Accept       json
// @Produce      json
// @Param        subjectId path string true "Subject ID"
// @Param        request body object true "Subject flags"
// @Success      200 {object} map[string]interface{}
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/schools/subjects/{subjectId} [patch]
func (h *Handler) PatchSchoolSubject(c fiber.Ctx) error {
	subjectIDStr := c.Params("subjectId")
	if subjectIDStr == "" {
		return apperr.New(apperr.INVALID_REQUEST, "subjectId is required")
	}
	subjectID, err := uuid.Parse(subjectIDStr)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid subjectId")
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}
	if err := requireSchoolAccess(c, h.svc, schoolID); err != nil {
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

	if err := h.svc.UpdateSchoolSubjectFlags(c.Context(), subjectID, schoolID, isCompulsory, isActive); err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"ok": true})
}

// GetSchoolGradingBands returns grading bands for the active school's scale.
// @Summary      Get grading bands
// @Description  Get grading bands for the active school's grading scale
// @Tags         schools
// @Produce      json
// @Success      200 {object} object
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/schools/grading-bands [get]
func (h *Handler) GetSchoolGradingBands(c fiber.Ctx) error {
	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}
	if err := requireSchoolAccess(c, h.svc, schoolID); err != nil {
		return err
	}

	scale, bands, err := h.svc.GetSchoolGradingBands(c.Context(), schoolID)
	if err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"scale":  scale,
		"bands":  bands,
	})
}

// CreateSchoolGradingBand creates a grading band for the active school's scale.
// @Summary      Create grading band
// @Description  Create a new grading band for the active school
// @Tags         schools
// @Accept       json
// @Produce      json
// @Param        request body service.GradingBandInput true "Grading band"
// @Success      200 {object} service.GradingBandResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/schools/grading-bands [post]
func (h *Handler) CreateSchoolGradingBand(c fiber.Ctx) error {
	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}
	if err := requireSchoolAccess(c, h.svc, schoolID); err != nil {
		return err
	}

	var input service.GradingBandInput
	if err := h.validator.BindAndValidate(c, &input); err != nil {
		return err
	}

	resp, err := h.svc.CreateSchoolGradingBand(c.Context(), schoolID, input)
	if err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(resp)
}

// PatchSchoolGradingBand updates a grading band by ID.
// @Summary      Update grading band
// @Description  Update a grading band by ID
// @Tags         schools
// @Accept       json
// @Produce      json
// @Param        bandId path string true "Grading band ID"
// @Param        request body service.GradingBandInput true "Grading band"
// @Success      200 {object} service.GradingBandResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/schools/grading-bands/{bandId} [patch]
func (h *Handler) PatchSchoolGradingBand(c fiber.Ctx) error {
	bandIDStr := c.Params("bandId")
	if bandIDStr == "" {
		return apperr.New(apperr.INVALID_REQUEST, "bandId is required")
	}
	bandID, err := uuid.Parse(bandIDStr)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid bandId")
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}
	if err := requireSchoolAccess(c, h.svc, schoolID); err != nil {
		return err
	}

	var input service.GradingBandInput
	if err := h.validator.BindAndValidate(c, &input); err != nil {
		return err
	}

	resp, err := h.svc.UpdateSchoolGradingBand(c.Context(), bandID, schoolID, input)
	if err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(resp)
}

// CreateSchool creates a new school within the user's organization.
// @Summary      Create school
// @Description  Create a new school within the authenticated user's organization
// @Tags         schools
// @Accept       json
// @Produce      json
// @Param        request body object true "School creation request"
// @Success      201 {object} service.SchoolResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Router       /api/v1/schools [post]
func (h *Handler) CreateSchool(c fiber.Ctx) error {
	orgIDStr, ok := c.Locals("organizationID").(string)
	if !ok {
		return apperr.New(apperr.UNAUTHENTICATED, "organization not found in session")
	}
	orgID, err := uuid.Parse(orgIDStr)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid organization ID")
	}

	type CreateSchoolRequest struct {
		Name              string  `json:"name" validate:"required,max=255"`
		CountryID         *string `json:"country_id,omitempty" validate:"omitempty,uuid"`
		EducationSystemID *string `json:"education_system_id,omitempty" validate:"omitempty,uuid"`
	}
	var req CreateSchoolRequest
	if err := h.validator.BindAndValidate(c, &req); err != nil {
		return err
	}

	var countryID, educationSystemID uuid.NullUUID
	if req.CountryID != nil && *req.CountryID != "" {
		countryID = uuid.NullUUID{UUID: uuid.Must(uuid.Parse(*req.CountryID)), Valid: true}
	}
	if req.EducationSystemID != nil && *req.EducationSystemID != "" {
		educationSystemID = uuid.NullUUID{UUID: uuid.Must(uuid.Parse(*req.EducationSystemID)), Valid: true}
	}

	school, err := h.svc.CreateSchool(c.Context(), orgID, req.Name, countryID, educationSystemID)
	if err != nil {
		return apperr.New(apperr.INTERNAL_ERROR, "create school failed")
	}

	return c.Status(http.StatusCreated).JSON(service.SchoolResponse{
		ID:             school.ID.String(),
		OrganizationID: school.OrganizationID.String(),
		Name:           school.Name,
		Status:         string(school.Status),
		CreatedAt:      school.CreatedAt,
		UpdatedAt:      school.UpdatedAt,
	})
}

// DeleteSchool soft-deletes a school by setting deleted_at.
// @Summary      Delete school
// @Description  Soft-delete a school by ID
// @Tags         schools
// @Produce      json
// @Param        schoolId path string true "School ID"
// @Success      200 {object} map[string]interface{}
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/schools/{schoolId} [delete]
func (h *Handler) DeleteSchool(c fiber.Ctx) error {
	schoolID, err := parseSchoolID(c)
	if err != nil {
		return err
	}

	if err := requireSchoolAccess(c, h.svc, schoolID); err != nil {
		return err
	}

	if err := h.svc.DeleteSchool(c.Context(), schoolID); err != nil {
		return apperr.New(apperr.INTERNAL_ERROR, "delete school failed")
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"ok": true})
}

// ActiveSchool sets the active school for the user's session.
// @Summary      Set active school
// @Description  Set the active school for the current session
// @Tags         schools
// @Accept       json
// @Produce      json
// @Param        request body object true "Active school request"
// @Success      200 {object} map[string]interface{}
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Router       /api/v1/schools/active [post]
func (h *Handler) ActiveSchool(c fiber.Ctx) error {
	userIDStr, ok := c.Locals("userID").(string)
	if !ok {
		return apperr.New(apperr.UNAUTHENTICATED, "user not authenticated")
	}
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid user ID")
	}

	type ActivateSchoolRequest struct {
		SchoolID string `json:"school_id" validate:"required,uuid"`
	}
	var req ActivateSchoolRequest
	if err := h.validator.BindAndValidate(c, &req); err != nil {
		return err
	}
	schoolID, err := uuid.Parse(req.SchoolID)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid school ID")
	}

	// Verify user has access to this school
	if err := requireSchoolAccess(c, h.svc, schoolID); err != nil {
		return err
	}

	// Look up current session to preserve session type and expiry
	sessionToken := c.Cookies(h.cfg.SessionCookieName)
	if sessionToken == "" {
		return apperr.New(apperr.UNAUTHENTICATED, "session cookie not found")
	}
	tokenHash := sha256.Sum256([]byte(sessionToken))
	session, err := h.authStore.GetSessionByTokenHash(c.Context(), tokenHash[:])
	if err != nil {
		return apperr.New(apperr.UNAUTHENTICATED, "session not found")
	}

	if err := h.authStore.UpdateSession(c.Context(), uuid.NullUUID{UUID: schoolID, Valid: true}, session.SessionType, session.ExpiresAt, userID); err != nil {
		return apperr.New(apperr.INTERNAL_ERROR, "failed to set active school")
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"ok": true})
}

// UpdateSchoolGradingBands updates grading bands for the active school's grading scale.
// @Summary      Update grading bands
// @Description  Update grading bands for the active school's grading scale
// @Tags         schools
// @Accept       json
// @Produce      json
// @Param        request body []service.GradingBandInput true "Grading bands"
// @Success      200 {object} map[string]interface{}
// @Failure      400 {object} apperr.ErrorResponse
// @Router       /api/v1/schools/grading-bands [put]
func (h *Handler) UpdateSchoolGradingBands(c fiber.Ctx) error {
	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}
	if err := requireSchoolAccess(c, h.svc, schoolID); err != nil {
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

// GetSchoolSubjects returns all active subjects for the active school.
// @Summary      Get school subjects
// @Description  Get all active subjects for the active school
// @Tags         schools
// @Produce      json
// @Param        limit query int false "Page size"
// @Param        offset query int false "Page offset"
// @Success      200 {object} []service.SchoolSubjectResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/schools/subjects [get]
func (h *Handler) GetSchoolSubjects(c fiber.Ctx) error {
	page, err := h.validator.Pagination(c, h.cfg.DefaultPageSize, h.cfg.MaxPageSize)
	if err != nil {
		return err
	}
	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}
	if err := requireSchoolAccess(c, h.svc, schoolID); err != nil {
		return err
	}

	subjects, err := h.svc.GetSchoolSubjects(c.Context(), schoolID, page.Limit, page.Offset)
	if err != nil {
		return err
	}

	resp := make([]service.SchoolSubjectResponse, len(subjects))
	for i, subj := range subjects {
		resp[i] = service.SchoolSubjectResponse{
			ID:               subj.ID.String(),
			SchoolID:         subj.SchoolID.String(),
			EducationLevelID: subj.EducationLevelID.String(),
			Code:             subj.Code,
			Name:             subj.Name,
			IsCompulsory:     subj.IsCompulsory,
			IsActive:         subj.IsActive,
			CreatedAt:        subj.CreatedAt,
		}
	}
	return c.Status(http.StatusOK).JSON(resp)
}

// UpsertSchoolSubject creates or updates a school subject for the active school.
// @Summary      Upsert school subject
// @Description  Create or update a school subject for the active school
// @Tags         schools
// @Accept       json
// @Produce      json
// @Param        request body service.SchoolSubjectInput true "School subject"
// @Success      200 {object} map[string]interface{}
// @Failure      400 {object} apperr.ErrorResponse
// @Router       /api/v1/schools/subjects [put]
func (h *Handler) UpsertSchoolSubject(c fiber.Ctx) error {
	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}
	if err := requireSchoolAccess(c, h.svc, schoolID); err != nil {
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

// RegisterRoutes registers school routes under /api/v1.
func (h *Handler) RegisterRoutes(router fiber.Router) {
	router.Get("/", h.ListSchools)
	router.Post("/", rbac.RequireAdmin(h.rbacCfg), h.CreateSchool)
	router.Get("/:schoolId", h.GetSchool)
	router.Patch("/:schoolId", rbac.RequireAdmin(h.rbacCfg), h.PatchSchool)
	router.Delete("/:schoolId", rbac.RequireAdmin(h.rbacCfg), h.DeleteSchool)
	router.Post("/active", h.ActiveSchool)
	router.Get("/active", rbac.RequireGuardian(h.rbacCfg), h.GetActiveSchool)
	router.Put("/grading-bands", rbac.RequireAdmin(h.rbacCfg), h.UpdateSchoolGradingBands)
	router.Post("/grading-bands", rbac.RequireAdmin(h.rbacCfg), h.CreateSchoolGradingBand)
	router.Patch("/grading-bands/:bandId", rbac.RequireAdmin(h.rbacCfg), h.PatchSchoolGradingBand)
	router.Get("/grading-bands", rbac.RequireGuardian(h.rbacCfg), h.GetSchoolGradingBands)
	router.Get("/subjects", h.GetSchoolSubjects)
	router.Post("/subjects", rbac.RequireAdmin(h.rbacCfg), h.CreateSchoolSubject)
	router.Put("/subjects", rbac.RequireAdmin(h.rbacCfg), h.UpsertSchoolSubject)
	router.Patch("/subjects/:subjectId", rbac.RequireAdmin(h.rbacCfg), h.PatchSchoolSubject)
}
