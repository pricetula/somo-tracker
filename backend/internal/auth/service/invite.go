package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"somotracker/internal/auth/store"
	"somotracker/internal/platform/apperr"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/logger"
	"somotracker/internal/platform/rbac"
)

// InviteTTL is how long a school invite remains valid before expiring.
const InviteTTL = 7 * 24 * time.Hour

// InviteService handles school invite business logic.
type InviteService struct {
	store store.StoreInterface
	cfg   *config.Config
	log   *logger.Logger
}

// NewInviteService creates an invite service.
func NewInviteService(s store.StoreInterface, cfg *config.Config, log *logger.Logger) *InviteService {
	return &InviteService{store: s, cfg: cfg, log: log}
}

// CreateInviteRequest is the input for creating a school invite.
type CreateInviteRequest struct {
	Email string `json:"email" validate:"required,email,max=254"`
	Role  string `json:"role" validate:"required,oneof=viewer teacher admin owner"`
}

// CreateInviteResponse is the response for creating a school invite.
type CreateInviteResponse struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
	Status    string    `json:"status"`
}

// AcceptInviteRequest is the input for accepting a school invite.
type AcceptInviteRequest struct {
	Token string `json:"token" validate:"required"`
}

// CreateInvite creates a pending school invite scoped to the given school.
// The inviter must have an active membership on the school:
// - Owner can invite any role (viewer, teacher, admin, owner)
// - Admin can invite up to Admin (viewer, teacher, admin), not Owner
func (s *InviteService) CreateInvite(ctx context.Context, inviterID, schoolID uuid.UUID, req CreateInviteRequest) (*CreateInviteResponse, error) {
	// Normalize email
	normalizedEmail := strings.ToLower(strings.TrimSpace(req.Email))

	// Validate the requested role
	requestedRole := rbac.Role(req.Role)
	if !requestedRole.IsValid() {
		return nil, apperr.New(apperr.INVALID_REQUEST, "invalid role")
	}

	// Get the inviter's user record to determine their organization
	inviter, err := s.store.GetUserByID(ctx, inviterID)
	if err != nil {
		return nil, apperr.New(apperr.NOT_FOUND, "inviter not found")
	}

	// Verify the inviter has an active membership on the school
	inviterSchool, err := s.store.GetUserSchoolByID(ctx, inviterID, schoolID)
	if err != nil {
		return nil, apperr.New(apperr.FORBIDDEN, "no access to this school")
	}
	if inviterSchool.Status != "ACTIVE" {
		return nil, apperr.New(apperr.FORBIDDEN, "school membership is not active")
	}
	inviterRole := rbac.Role(inviterSchool.Role)

	// Enforce role-based invite rules:
	// - Owner can invite any role
	// - Admin can invite up to Admin (not Owner)
	if inviterRole != rbac.RoleOwner && !inviterRole.Gte(requestedRole) {
		return nil, apperr.New(apperr.FORBIDDEN, "insufficient role to invite this role")
	}

	// Cross-org prevention: if the email already belongs to a user in a
	// different organization, reject the invite.
	if existingUser, err := s.store.GetUserByNormalizedEmail(ctx, normalizedEmail); err == nil {
		if existingUser.OrganizationID != inviter.OrganizationID {
			return nil, apperr.New(apperr.FORBIDDEN, "cannot invite a user from a different organization")
		}
	}

	// Generate a secure random token
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return nil, apperr.Wrap(apperr.INTERNAL_ERROR, "generate invite token", err)
	}
	token := hex.EncodeToString(tokenBytes)

	expiresAt := time.Now().Add(InviteTTL)

	invite, err := s.store.CreateSchoolInvite(ctx, inviter.OrganizationID, schoolID, inviterID, normalizedEmail, requestedRole.String(), token, expiresAt)
	if err != nil {
		return nil, apperr.Wrap(apperr.INTERNAL_ERROR, "create invite", err)
	}

	return &CreateInviteResponse{
		ID:        invite.ID.String(),
		Email:     invite.Email,
		Role:      invite.Role,
		Token:     invite.Token,
		ExpiresAt: invite.ExpiresAt,
		Status:    string(invite.Status),
	}, nil
}

// AcceptInvite accepts a pending school invite and creates a user-school membership.
func (s *InviteService) AcceptInvite(ctx context.Context, userID uuid.UUID, req AcceptInviteRequest) error {
	invite, err := s.store.GetSchoolInviteByToken(ctx, req.Token)
	if err != nil {
		if errors.Is(err, errNoRows) {
			return apperr.New(apperr.NOT_FOUND, "invite not found or already used")
		}
		return apperr.Wrap(apperr.INTERNAL_ERROR, "get invite", err)
	}

	// Check expiry
	if time.Now().After(invite.ExpiresAt) {
		return apperr.New(apperr.INVALID_REQUEST, "invite expired")
	}

	// Get the user to verify email matches
	user, err := s.store.GetUserByID(ctx, userID)
	if err != nil {
		return apperr.New(apperr.NOT_FOUND, "user not found")
	}

	normalizedEmail := strings.ToLower(strings.TrimSpace(user.Email))
	if strings.ToLower(strings.TrimSpace(invite.Email)) != normalizedEmail {
		return apperr.New(apperr.FORBIDDEN, "invite email does not match your account")
	}

	// Create the user-school membership and mark invite accepted in one transaction
	tx, err := s.store.BeginTx(ctx)
	if err != nil {
		return apperr.Wrap(apperr.INTERNAL_ERROR, "begin transaction", err)
	}
	if tx != nil {
		defer func() { _ = tx.Rollback() }()
	}
	txStore := s.store.WithTx(tx)

	if _, err := txStore.CreateUserSchool(ctx, invite.OrganizationID, userID, invite.SchoolID, invite.Role); err != nil {
		return apperr.Wrap(apperr.INTERNAL_ERROR, "create school membership", err)
	}

	if err := txStore.AcceptSchoolInvite(ctx, invite.ID); err != nil {
		return apperr.Wrap(apperr.INTERNAL_ERROR, "mark invite accepted", err)
	}

	if tx != nil {
		if err := tx.Commit(); err != nil {
			return apperr.Wrap(apperr.INTERNAL_ERROR, "commit transaction", err)
		}
	}

	return nil
}

// RescindInvite marks a pending invite as rescinded.
// The inviter can rescind their own invite, or a school Owner can rescind any invite.
func (s *InviteService) RescindInvite(ctx context.Context, inviterID, inviteID uuid.UUID) error {
	invite, err := s.store.GetSchoolInviteByID(ctx, inviteID)
	if err != nil {
		if errors.Is(err, errNoRows) {
			return apperr.New(apperr.NOT_FOUND, "invite not found")
		}
		return apperr.Wrap(apperr.INTERNAL_ERROR, "get invite", err)
	}

	if invite.Status != "pending" {
		return apperr.New(apperr.INVALID_REQUEST, "invite is no longer pending")
	}

	// The inviter can rescind their own invite
	if invite.InvitedBy == inviterID {
		return s.store.RescindSchoolInvite(ctx, inviteID)
	}

	// Otherwise, only a school Owner can rescind
	userSchool, err := s.store.GetUserSchoolByID(ctx, inviterID, invite.SchoolID)
	if err != nil {
		return apperr.New(apperr.FORBIDDEN, "no access to this school")
	}
	if userSchool.Status != "ACTIVE" || rbac.Role(userSchool.Role) != rbac.RoleOwner {
		return apperr.New(apperr.FORBIDDEN, "only the inviter or a school owner can rescind this invite")
	}

	return s.store.RescindSchoolInvite(ctx, inviteID)
}

// ensure compile-time interface satisfaction if an interface is defined later.
// var _ InviteServiceInterface = (*InviteService)(nil)
