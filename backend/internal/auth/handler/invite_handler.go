package handler

import (
	"net/http"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"somotracker/internal/auth/service"
	"somotracker/internal/platform/apperr"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/logger"
	"somotracker/internal/platform/middleware"
	"somotracker/internal/platform/rbac"
	"somotracker/internal/platform/validation"
)

// InviteHandler handles school invite endpoints.
type InviteHandler struct {
	inviteSvc       *service.InviteService
	validator       *validation.Validator
	log             *logger.Logger
	rbacCfg         rbac.MiddlewareConfig
	sessionResolver *middleware.SessionResolver
}

// NewInviteHandler creates an invite handler.
func NewInviteHandler(inviteSvc *service.InviteService, cfg *config.Config, log *logger.Logger, rbacCfg rbac.MiddlewareConfig, sessionResolver *middleware.SessionResolver) *InviteHandler {
	return &InviteHandler{
		inviteSvc:       inviteSvc,
		validator:       validation.New(),
		log:             log,
		rbacCfg:         rbacCfg,
		sessionResolver: sessionResolver,
	}
}

// CreateInviteRequest is the request body for POST /api/v1/school-invites.
type CreateInviteRequest struct {
	Email     string `json:"email" validate:"required,email,max=254"`
	FirstName string `json:"first_name" validate:"omitempty,max=255"`
	LastName  string `json:"last_name"  validate:"omitempty,max=255"`
	Role      string `json:"role" validate:"required,oneof=guardian teacher admin owner"`
}

// CreateInviteResponse is the response body for POST /api/v1/school-invites.
type CreateInviteResponse struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Role      string    `json:"role"`
	Token     string    `json:"token"`
	ExpiresAt string    `json:"expires_at"`
	Status    string    `json:"status"`
}

// ResendInviteResponse is the response body for POST /api/v1/school-invites/{id}/resend.
type ResendInviteResponse struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	Status    string    `json:"status"`
	Token     string    `json:"token"`
	ExpiresAt *time.Time `json:"expires_at"`
}

// AcceptInviteRequest is the request body for POST /api/v1/school-invites/accept.
type AcceptInviteRequest struct {
	Token string `json:"token" validate:"required"`
}

// @Summary      List school invites
// @Description  List pending invites for the active school with cursor-based pagination, email search, and status filtering.
// @Tags         invites
// @Produce      json
// @Param        limit query integer false "Page size (default 50, max 1000)"
// @Param        cursor query string false "Opaque pagination cursor"
// @Param        search query string false "Search by invitee email"
// @Param        status query string false "Filter by status (pending, accepted, rescinded, expired)"
// @Param        sort query string false "Sort field (default created_at)"
// @Param        order query string false "Sort order asc or desc (default desc)"
// @Success      200 {object} service.ListInvitesResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Router       /api/v1/school-invites [get]
func (h *InviteHandler) ListInvites(c fiber.Ctx) error {
	userID := rbac.GetUserIDFromContext(c)
	if userID == "" {
		return apperr.New(apperr.UNAUTHENTICATED, "session required")
	}

	schoolIDStr := rbac.GetActiveSchoolIDFromContext(c)
	if schoolIDStr == "" {
		return apperr.New(apperr.INVALID_REQUEST, "no active school in session")
	}

	schoolIDUUID, err := uuid.Parse(schoolIDStr)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid school ID")
	}

	var req service.ListInvitesRequest
	if err := h.validator.BindAndValidateQuery(c, &req); err != nil {
		return err
	}

	resp, err := h.inviteSvc.ListInvites(c.Context(), schoolIDUUID, req)
	if err != nil {
		return err
	}

	return c.Status(http.StatusOK).JSON(resp)
}

// @Summary      Create school invite
// @Description  Create a pending invite for a user to join a school. Requires admin or owner role on the active school.
// @Tags         invites
// @Accept       json
// @Produce      json
// @Param        request body CreateInviteRequest true "Invite request"
// @Success      201 {object} CreateInviteResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Router       /api/v1/school-invites [post]
func (h *InviteHandler) CreateInvite(c fiber.Ctx) error {
	var req CreateInviteRequest
	if err := h.validator.BindAndValidate(c, &req); err != nil {
		return err
	}

	userID := rbac.GetUserIDFromContext(c)
	if userID == "" {
		return apperr.New(apperr.UNAUTHENTICATED, "session required")
	}

	schoolIDStr := rbac.GetActiveSchoolIDFromContext(c)
	if schoolIDStr == "" {
		return apperr.New(apperr.INVALID_REQUEST, "no active school in session")
	}

	userIDUUID, err := uuid.Parse(userID)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid user ID")
	}
	schoolIDUUID, err := uuid.Parse(schoolIDStr)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid school ID")
	}

	resp, err := h.inviteSvc.CreateInvite(c.Context(), userIDUUID, schoolIDUUID, service.CreateInviteRequest{
		Email:     req.Email,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Role:      req.Role,
	})
	if err != nil {
		return err
	}

	return c.Status(http.StatusCreated).JSON(CreateInviteResponse{
		ID:        resp.ID,
		Email:     resp.Email,
		FirstName: resp.FirstName,
		LastName:  resp.LastName,
		Role:      resp.Role,
		Token:     resp.Token,
		ExpiresAt: resp.ExpiresAt.UTC().Format(time.RFC3339),
		Status:    resp.Status,
	})
}

// @Summary      Accept school invite
// @Description  Accept a pending school invite and create a user-school membership. Returns school_id and role for post-accept redirect.
// @Tags         invites
// @Accept       json
// @Produce      json
// @Param        request body AcceptInviteRequest true "Accept invite request"
// @Success      200 {object} service.AcceptInviteResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Router       /api/v1/school-invites/accept [post]
func (h *InviteHandler) AcceptInvite(c fiber.Ctx) error {
	var req AcceptInviteRequest
	if err := h.validator.BindAndValidate(c, &req); err != nil {
		return err
	}

	userID := rbac.GetUserIDFromContext(c)
	if userID == "" {
		return apperr.New(apperr.UNAUTHENTICATED, "session required")
	}

	userIDUUID, err := uuid.Parse(userID)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid user ID")
	}

	resp, err := h.inviteSvc.AcceptInvite(c.Context(), userIDUUID, service.AcceptInviteRequest{
		Token: req.Token,
	})
	if err != nil {
		return err
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"ok":      true,
		"message": "Invite accepted",
		"school_id": resp.SchoolID,
		"role":      resp.Role,
	})
}

// @Summary      Resend school invite
// @Description  Resend a pending or expired school invite with a new token. Only the inviter or a school owner can resend.
// @Tags         invites
// @Produce      json
// @Param        id path string true "Invite ID"
// @Success      200 {object} service.ResendInviteResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Failure      409 {object} apperr.ErrorResponse
// @Router       /api/v1/school-invites/{id}/resend [post]
func (h *InviteHandler) ResendInvite(c fiber.Ctx) error {
	inviteIDStr := c.Params("id")
	if inviteIDStr == "" {
		return apperr.New(apperr.INVALID_REQUEST, "invite ID required")
	}

	inviteID, err := uuid.Parse(inviteIDStr)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid invite ID")
	}

	userID := rbac.GetUserIDFromContext(c)
	if userID == "" {
		return apperr.New(apperr.UNAUTHENTICATED, "session required")
	}

	userIDUUID, err := uuid.Parse(userID)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid user ID")
	}

	resp, err := h.inviteSvc.ResendInvite(c.Context(), userIDUUID, inviteID)
	if err != nil {
		return err
	}

	return c.Status(http.StatusOK).JSON(ResendInviteResponse{
		ID:        resp.ID,
		Email:     resp.Email,
		Role:      resp.Role,
		Status:    resp.Status,
		Token:     resp.Token,
		ExpiresAt: resp.ExpiresAt,
	})
}

// @Summary      Rescind school invite
// @Description  Rescind a pending school invite. Only the inviter or a school owner can rescind.
// @Tags         invites
// @Produce      json
// @Param        id path string true "Invite ID"
// @Success      200 {object} map[string]interface{}
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/school-invites/{id} [delete]
func (h *InviteHandler) RescindInvite(c fiber.Ctx) error {
	inviteIDStr := c.Params("id")
	if inviteIDStr == "" {
		return apperr.New(apperr.INVALID_REQUEST, "invite ID required")
	}

	inviteID, err := uuid.Parse(inviteIDStr)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid invite ID")
	}

	userID := rbac.GetUserIDFromContext(c)
	if userID == "" {
		return apperr.New(apperr.UNAUTHENTICATED, "session required")
	}

	userIDUUID, err := uuid.Parse(userID)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid user ID")
	}

	if err := h.inviteSvc.RescindInvite(c.Context(), userIDUUID, inviteID); err != nil {
		return err
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"ok":      true,
		"message": "Invite rescinded",
	})
}

// RegisterRoutes registers invite routes under /api/v1/school-invites.
func (h *InviteHandler) RegisterRoutes(invites fiber.Router) {
	// Content-Type validation applies to all invite routes.
	invites.Use(validation.ContentTypeMiddleware())

	// List invites: requires an authenticated session on the active school.
	invites.Get("/", h.sessionResolver.RequireSession(), h.ListInvites)

	// Create invite: requires admin or owner on the active school.
	invites.Post("/", rbac.RequireAdmin(h.rbacCfg), h.CreateInvite)

	// Accept invite: requires an authenticated session.
	invites.Post("/accept", h.sessionResolver.RequireSession(), h.AcceptInvite)

	// Resend invite: requires admin or owner on the active school.
	invites.Post("/:id/resend", rbac.RequireAdmin(h.rbacCfg), h.ResendInvite)

	// Rescind invite: requires admin or owner on the active school.
	invites.Delete("/:id", rbac.RequireAdmin(h.rbacCfg), h.RescindInvite)
}


