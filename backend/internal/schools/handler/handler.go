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
	"somotracker/internal/schools/service"
)

// Handler is the HTTP handler for the schools domain.
type Handler struct {
	svc       *service.Service
	cfg       *config.Config
	log       *logger.Logger
	validator *validation.Validator
	rbacCfg   rbac.MiddlewareConfig
}

// New creates a schools handler.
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

// GetSchool returns the active school with its full configuration.
// @Summary      Get school configuration
// @Description  Get the active school with its full configuration
// @Tags         schools
// @Produce      json
// @Success      200 {object} service.SchoolConfigResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/schools/config [get]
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

// UpdateSchool updates basic school information for the active school.
// @Summary      Update school
// @Description  Update basic school information for the active school
// @Tags         schools
// @Accept       json
// @Produce      json
// @Param        request body object true "School update request"
// @Success      200 {object} map[string]interface{}
// @Failure      400 {object} apperr.ErrorResponse
// @Router       /api/v1/schools/config [put]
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

// RegisterRoutes registers school routes under /api/v1.
func (h *Handler) RegisterRoutes(router fiber.Router) {
	router.Get("/schools", h.ListSchools)
	router.Get("/schools/config", h.GetSchool)
	router.Put("/schools/config", rbac.RequireAdmin(h.rbacCfg), h.UpdateSchool)
	router.Put("/schools/grading-bands", rbac.RequireAdmin(h.rbacCfg), h.UpdateSchoolGradingBands)
	router.Get("/schools/subjects", h.GetSchoolSubjects)
	router.Put("/schools/subjects", rbac.RequireAdmin(h.rbacCfg), h.UpsertSchoolSubject)
}
