package service

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"somotracker/internal/auth/store"
	"somotracker/internal/platform/apperr"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/logger"
	"somotracker/internal/platform/rbac"
)

// InviteTTL is how long a school invite remains valid before expiring.
const InviteTTL = 7 * 24 * time.Hour

// GetSchoolStatusFunc looks up the current status of a school by ID.
// Used by InviteService to verify a school is still ACTIVE before accepting an invite.
type GetSchoolStatusFunc func(ctx context.Context, schoolID uuid.UUID) (string, error)

// InviteEmailSender sends school invite emails.
// Implemented by *brevo.Sender (see backend/internal/platform/brevo/invite.go).
type InviteEmailSender interface {
	SendInvite(ctx context.Context, email, token, inviterEmail, acceptURL string) error
}

// InviteService handles school invite business logic.
type InviteService struct {
	store             store.StoreInterface
	cfg               *config.Config
	log               *logger.Logger
	getSchoolStatus   GetSchoolStatusFunc
	redisClient       *redis.Client
	inviteEmailSender InviteEmailSender
}

// NewInviteService creates an invite service.
func NewInviteService(s store.StoreInterface, cfg *config.Config, log *logger.Logger) *InviteService {
	return &InviteService{store: s, cfg: cfg, log: log}
}

// WithSchoolStatusLookup sets the school status lookup function.
func (s *InviteService) WithSchoolStatusLookup(lookup GetSchoolStatusFunc) *InviteService {
	s.getSchoolStatus = lookup
	return s
}

// WithRedis sets the Redis client for session cache invalidation.
func (s *InviteService) WithRedis(redisClient *redis.Client) *InviteService {
	s.redisClient = redisClient
	return s
}

// WithInviteEmailSender sets the email sender for invite delivery.
func (s *InviteService) WithInviteEmailSender(sender InviteEmailSender) *InviteService {
	s.inviteEmailSender = sender
	return s
}

// CreateInviteRequest is the input for creating a school invite.
type CreateInviteRequest struct {
	Email     string `json:"email" validate:"required,email,max=254"`
	FirstName string `json:"first_name" validate:"omitempty,max=255"`
	LastName  string `json:"last_name"  validate:"omitempty,max=255"`
	Role      string `json:"role" validate:"required,oneof=guardian teacher admin owner"`
}

// CreateInviteResponse is the response for creating a school invite.
type CreateInviteResponse struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Role      string    `json:"role"`
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
	Status    string    `json:"status"`
}

// AcceptInviteRequest is the input for accepting a school invite.
type AcceptInviteRequest struct {
	Token string `json:"token" validate:"required"`
}

// AcceptInviteResponse is the response for accepting a school invite.
// Includes school_id and role so the frontend can redirect to the correct dashboard.
type AcceptInviteResponse struct {
	SchoolID string `json:"school_id"`
	Role     string `json:"role"`
}

// ListInvitesRequest is the input for listing school invites.
type ListInvitesRequest struct {
	Limit  int    `validate:"min=1,max=1000"`
	Cursor string `validate:"omitempty"` // base64-encoded cursor: created_at|id
	Search string `validate:"omitempty,max=254"`
	Status string `validate:"omitempty,oneof=pending accepted rescinded expired"`
	Sort   string `validate:"omitempty,oneof=created_at"`
	Order  string `validate:"omitempty,oneof=asc desc"`
}

// ListInvitesResponse is the response for listing school invites.
type ListInvitesResponse struct {
	Data       []ListInviteItem `json:"data"`
	NextCursor string           `json:"next_cursor"`
	HasMore    bool             `json:"has_more"`
}

// ListInviteItem is a single invite record in the list response.
type ListInviteItem struct {
	ID            string     `json:"id"`
	Email         string     `json:"email"`
	FirstName     string     `json:"first_name"`
	LastName      string     `json:"last_name"`
	Role          string     `json:"role"`
	Status        string     `json:"status"`
	InvitedBy     string     `json:"invited_by"`
	InvitedByName string     `json:"invited_by_name"`
	ExpiresAt     *time.Time `json:"expires_at"`
	AcceptedAt    *time.Time `json:"accepted_at"`
	CreatedAt     time.Time  `json:"created_at"`
}

// CreateInvite creates a pending school invite scoped to the given school.
// The inviter must have an active membership on the school:
// - Owner can invite any role (guardian, teacher, admin, owner)
// - Admin can invite up to Admin (guardian, teacher, admin), not Owner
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

	// Normalize optional name details
	firstName := strings.TrimSpace(req.FirstName)
	lastName := strings.TrimSpace(req.LastName)

	// Generate a secure random token
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return nil, apperr.Wrap(apperr.INTERNAL_ERROR, "generate invite token", err)
	}
	token := hex.EncodeToString(tokenBytes)

	expiresAt := time.Now().Add(InviteTTL)

	invite, err := s.store.CreateSchoolInvite(ctx, inviter.OrganizationID, schoolID, inviterID, normalizedEmail, firstName, lastName, requestedRole.String(), token, expiresAt)
	if err != nil {
		return nil, apperr.Wrap(apperr.INTERNAL_ERROR, "create invite", err)
	}

	// Send invite email to the invitee. If email delivery fails, we log the
	// error but do not fail the invite creation — the invite exists in the DB
	// and can be re-sent later via a resend endpoint.
	if s.inviteEmailSender != nil && s.cfg.AppURL != "" {
		acceptURL := s.cfg.AppURL + "/accept-invite"
		if err := s.inviteEmailSender.SendInvite(ctx, normalizedEmail, token, inviter.Email, acceptURL); err != nil {
			s.log.Error(ctx, err, "failed to send invite email", "email", normalizedEmail, "invite_id", invite.ID)
		}
	}

	return &CreateInviteResponse{
		ID:        invite.ID.String(),
		Email:     invite.Email,
		FirstName: invite.FirstName.String,
		LastName:  invite.LastName.String,
		Role:      invite.Role,
		Token:     invite.Token,
		ExpiresAt: invite.ExpiresAt,
		Status:    string(invite.Status),
	}, nil
}

// ListInvites returns a page of invites for a school with cursor-based
// pagination, optional email search, and status filtering.
// The inviter must have an active membership on the school.
// Cursor is base64-encoded: "<created_at_rfc3339>|<invite_id>"
func (s *InviteService) ListInvites(ctx context.Context, schoolID uuid.UUID, req ListInvitesRequest) (*ListInvitesResponse, error) {
	// Validate limit
	limit := req.Limit
	if limit == 0 {
		limit = 50
	}
	if limit > 1000 {
		limit = 1000
	}

	// Validate sort/order defaults
	sort := req.Sort
	if sort == "" {
		sort = "created_at"
	}
	order := req.Order
	if order == "" {
		order = "desc"
	}
	if sort != "created_at" {
		return nil, apperr.New(apperr.INVALID_REQUEST, "invalid sort field")
	}
	if order != "asc" && order != "desc" {
		return nil, apperr.New(apperr.INVALID_REQUEST, "invalid order")
	}

	// Parse cursor
	var cursorCreatedAt time.Time
	var cursorID uuid.UUID
	if req.Cursor != "" {
		decoded, err := base64.StdEncoding.DecodeString(req.Cursor)
		if err != nil {
			return nil, apperr.New(apperr.INVALID_REQUEST, "invalid cursor")
		}
		parts := strings.SplitN(string(decoded), "|", 2)
		if len(parts) != 2 {
			return nil, apperr.New(apperr.INVALID_REQUEST, "invalid cursor format")
		}
		parsedTime, err := time.Parse(time.RFC3339, parts[0])
		if err != nil {
			return nil, apperr.New(apperr.INVALID_REQUEST, "invalid cursor timestamp")
		}
		cursorCreatedAt = parsedTime
		parsedID, err := uuid.Parse(parts[1])
		if err != nil {
			return nil, apperr.New(apperr.INVALID_REQUEST, "invalid cursor id")
		}
		cursorID = parsedID
	}

	// Fetch limit+1 rows to detect has_more
	invites, err := s.store.ListSchoolInvites(ctx, schoolID, req.Status, req.Search, cursorCreatedAt, cursorID, int32(limit+1))
	if err != nil {
		return nil, apperr.Wrap(apperr.INTERNAL_ERROR, "list invites", err)
	}

	hasMore := len(invites) > limit
	if hasMore {
		invites = invites[:limit]
	}

	var nextCursor string
	if hasMore && len(invites) > 0 {
		last := invites[len(invites)-1]
		cursorPayload := last.CreatedAt.UTC().Format(time.RFC3339) + "|" + last.ID.String()
		nextCursor = base64.StdEncoding.EncodeToString([]byte(cursorPayload))
	}

	items := make([]ListInviteItem, len(invites))
	for i, inv := range invites {
		var acceptedAt *time.Time
		if inv.AcceptedAt.Valid {
			t := inv.AcceptedAt.Time
			acceptedAt = &t
		}
		items[i] = ListInviteItem{
			ID:            inv.ID.String(),
			Email:         inv.Email,
			FirstName:     inv.FirstName.String,
			LastName:      inv.LastName.String,
			Role:          inv.Role,
			Status:        string(inv.Status),
			InvitedBy:     inv.InvitedBy.String(),
			InvitedByName: inv.InvitedByName.String,
			ExpiresAt:     &inv.ExpiresAt,
			AcceptedAt:    acceptedAt,
			CreatedAt:     inv.CreatedAt,
		}
	}

	return &ListInvitesResponse{
		Data:       items,
		NextCursor: nextCursor,
		HasMore:    hasMore,
	}, nil
}

// ExpireInvites transitions pending invites whose expires_at has passed to
// 'expired' status. It is intended to be called periodically by a background
// job. Errors are returned but the caller should treat them as non-fatal so
// the next run can retry.
func (s *InviteService) ExpireInvites(ctx context.Context) error {
	expiredIDs, err := s.store.ExpireSchoolInvites(ctx)
	if err != nil {
		return apperr.Wrap(apperr.INTERNAL_ERROR, "expire invites", err)
	}
	if len(expiredIDs) > 0 {
		s.log.Info(ctx, "expired pending invites", "count", len(expiredIDs))
	}
	return nil
}

// ResendInviteRequest is the input for re-sending a school invite.
type ResendInviteRequest struct {
	InviteID uuid.UUID `validate:"required"`
}

// ResendInviteResponse is the response for re-sending a school invite.
type ResendInviteResponse struct {
	ID        string     `json:"id"`
	Email     string     `json:"email"`
	FirstName string     `json:"first_name"`
	LastName  string     `json:"last_name"`
	Role      string     `json:"role"`
	Status    string     `json:"status"`
	Token     string     `json:"token"`
	ExpiresAt *time.Time `json:"expires_at"`
}

// ResendInvite regenerates the token, resets expires_at, sets status to
// 'pending', and re-sends the invite email. Only the invite's creator
// (inviter) or a school Owner can resend. Only pending or expired invites
// can be re-sent.
func (s *InviteService) ResendInvite(ctx context.Context, inviterID, inviteID uuid.UUID) (*ResendInviteResponse, error) {
	// Look up the invite
	invite, err := s.store.GetSchoolInviteByID(ctx, inviteID)
	if err != nil {
		if errors.Is(err, errNoRows) {
			return nil, apperr.New(apperr.NOT_FOUND, "invite not found")
		}
		return nil, apperr.Wrap(apperr.INTERNAL_ERROR, "get invite", err)
	}

	// Only pending or expired invites can be re-sent
	if invite.Status != "pending" && invite.Status != "expired" {
		return nil, apperr.New(apperr.CONFLICT, "invite cannot be re-sent")
	}

	// Verify the inviter has an active membership on the school
	inviterSchool, err := s.store.GetUserSchoolByID(ctx, inviterID, invite.SchoolID)
	if err != nil {
		return nil, apperr.New(apperr.FORBIDDEN, "no access to this school")
	}
	if inviterSchool.Status != "ACTIVE" {
		return nil, apperr.New(apperr.FORBIDDEN, "school membership is not active")
	}

	// The inviter can resend their own invite
	if invite.InvitedBy == inviterID {
		// proceed
	} else {
		// Otherwise, only a school Owner can resend
		if rbac.Role(inviterSchool.Role) != rbac.RoleOwner {
			return nil, apperr.New(apperr.FORBIDDEN, "only the inviter or a school owner can resend this invite")
		}
	}

	// Generate a new secure random token
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return nil, apperr.Wrap(apperr.INTERNAL_ERROR, "generate invite token", err)
	}
	token := hex.EncodeToString(tokenBytes)

	expiresAt := time.Now().Add(InviteTTL)

	// Update the invite in the database
	updatedInvite, err := s.store.ResendSchoolInvite(ctx, inviteID, token, expiresAt)
	if err != nil {
		return nil, apperr.Wrap(apperr.INTERNAL_ERROR, "resend invite", err)
	}

	// Get the inviter's email for the email sender
	inviter, err := s.store.GetUserByID(ctx, inviterID)
	if err != nil {
		return nil, apperr.New(apperr.NOT_FOUND, "inviter not found")
	}

	// Send invite email to the invitee. If email delivery fails, we log the
	// error but do not fail the resend — the invite exists in the DB.
	if s.inviteEmailSender != nil && s.cfg.AppURL != "" {
		acceptURL := s.cfg.AppURL + "/accept-invite"
		if err := s.inviteEmailSender.SendInvite(ctx, invite.Email, token, inviter.Email, acceptURL); err != nil {
			s.log.Error(ctx, err, "failed to send invite email", "email", invite.Email, "invite_id", invite.ID)
		}
	}

	return &ResendInviteResponse{
		ID:        updatedInvite.ID.String(),
		Email:     updatedInvite.Email,
		FirstName: updatedInvite.FirstName.String,
		LastName:  updatedInvite.LastName.String,
		Role:      updatedInvite.Role,
		Status:    string(updatedInvite.Status),
		Token:     updatedInvite.Token,
		ExpiresAt: &updatedInvite.ExpiresAt,
	}, nil
}

// AcceptInvite accepts a pending school invite and creates a user-school membership.
// Edge cases handled:
//   - Concurrent accept: checks RowsAffected on AcceptSchoolInvite to detect if another
//     request already accepted the same invite.
//   - Existing membership: rejects if the user already has an ACTIVE membership on the school.
//   - Deactivated school: verifies the school is still ACTIVE before accepting.
func (s *InviteService) AcceptInvite(ctx context.Context, userID uuid.UUID, req AcceptInviteRequest) (*AcceptInviteResponse, error) {
	invite, err := s.store.GetSchoolInviteByToken(ctx, req.Token)
	if err != nil {
		if errors.Is(err, errNoRows) {
			return nil, apperr.New(apperr.NOT_FOUND, "invite not found or already used")
		}
		return nil, apperr.Wrap(apperr.INTERNAL_ERROR, "get invite", err)
	}

	// Check expiry
	if time.Now().After(invite.ExpiresAt) {
		return nil, apperr.New(apperr.INVALID_REQUEST, "invite expired")
	}

	// Verify the school is still ACTIVE (not suspended/revoked while invite was pending)
	if s.getSchoolStatus != nil {
		schoolStatus, err := s.getSchoolStatus(ctx, invite.SchoolID)
		if err != nil {
			return nil, apperr.Wrap(apperr.INTERNAL_ERROR, "verify school status", err)
		}
		if schoolStatus != "ACTIVE" {
			return nil, apperr.New(apperr.FORBIDDEN, "school is not active")
		}
	}

	// Get the user to verify email matches
	user, err := s.store.GetUserByID(ctx, userID)
	if err != nil {
		return nil, apperr.New(apperr.NOT_FOUND, "user not found")
	}

	normalizedEmail := strings.ToLower(strings.TrimSpace(user.Email))
	if strings.ToLower(strings.TrimSpace(invite.Email)) != normalizedEmail {
		return nil, apperr.New(apperr.FORBIDDEN, "invite email does not match your account")
	}

	// Pre-check: user must not already have an ACTIVE membership on this school.
	// Prevents unique constraint violation on (user_id, school_id) and gives a
	// clear error message instead of a 500.
	existingMembership, err := s.store.GetUserSchoolByID(ctx, userID, invite.SchoolID)
	if err == nil && existingMembership != nil && existingMembership.Status == "ACTIVE" {
		return nil, apperr.New(apperr.INVALID_REQUEST, "user is already a member of this school")
	}

	// Create the user-school membership and mark invite accepted in one transaction.
	tx, err := s.store.BeginTx(ctx)
	if err != nil {
		return nil, apperr.Wrap(apperr.INTERNAL_ERROR, "begin transaction", err)
	}
	if tx != nil {
		defer func() { _ = tx.Rollback() }()
	}
	txStore := s.store.WithTx(tx)

	if _, err := txStore.CreateUserSchool(ctx, invite.OrganizationID, userID, invite.SchoolID, invite.Role); err != nil {
		return nil, apperr.Wrap(apperr.INTERNAL_ERROR, "create school membership", err)
	}

	result, err := txStore.AcceptSchoolInvite(ctx, invite.ID)
	if err != nil {
		return nil, apperr.Wrap(apperr.INTERNAL_ERROR, "mark invite accepted", err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return nil, apperr.New(apperr.INVALID_REQUEST, "invite was already accepted")
	}

	// If the invite carried name details, persist the invitee's display name
	// on the users table so their name is set when they accept the invitation.
	if invite.FirstName.Valid || invite.LastName.Valid {
		name := strings.TrimSpace(strings.Join([]string{invite.FirstName.String, invite.LastName.String}, " "))
		if name != "" {
			if err := txStore.UpdateUser(ctx, userID, name); err != nil {
				return nil, apperr.Wrap(apperr.INTERNAL_ERROR, "set user name", err)
			}
		}
	}

	if tx != nil {
		if err := tx.Commit(); err != nil {
			return nil, apperr.Wrap(apperr.INTERNAL_ERROR, "commit transaction", err)
		}
	}

	// Invalidate the user's session cache so the new role is picked up immediately
	// instead of waiting for the 5-minute TTL. We delete all session cache keys
	// for the user by scanning for session:* keys — this is best-effort; a 5-minute
	// TTL bounds the staleness window if Redis is unavailable.
	if s.redisClient != nil {
		if err := s.invalidateUserSessionCache(ctx, userID); err != nil {
			s.log.Error(ctx, err, "session cache invalidation failed", "user_id", userID)
		}
	}

	return &AcceptInviteResponse{
		SchoolID: invite.SchoolID.String(),
		Role:     invite.Role,
	}, nil
}

// invalidateUserSessionCache deletes Redis session cache entries for a user.
// Uses the user:sessions:<userID> index set for O(1) invalidation instead of
// scanning all session:* keys. Falls back gracefully if the index is missing.
func (s *InviteService) invalidateUserSessionCache(ctx context.Context, userID uuid.UUID) error {
	userSessionsKey := "user:sessions:" + userID.String()

	// Get all session token hashes for this user from the index set
	tokens, err := s.redisClient.SMembers(ctx, userSessionsKey).Result()
	if err != nil {
		s.log.Error(ctx, err, "session cache user index lookup failed", "user_id", userID)
		return err
	}

	if len(tokens) == 0 {
		return nil
	}

	// Delete each session cache key
	for _, token := range tokens {
		if err := s.redisClient.Del(ctx, "session:"+token).Err(); err != nil {
			s.log.Error(ctx, err, "delete session cache key failed", "key", "session:"+token)
		}
	}

	// Delete the index set itself
	if err := s.redisClient.Del(ctx, userSessionsKey).Err(); err != nil {
		s.log.Error(ctx, err, "delete session cache index failed", "key", userSessionsKey)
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
