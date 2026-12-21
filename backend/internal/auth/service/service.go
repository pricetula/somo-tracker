package service

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"somotracker/internal/auth/store"
	storegen "somotracker/internal/auth/store/gen"
	"somotracker/internal/platform/apperr"
	"somotracker/internal/platform/brevo"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/crypto"
	"somotracker/internal/platform/email"
	"somotracker/internal/platform/logger"
	"somotracker/internal/platform/ratelimit"
	"somotracker/internal/platform/rbac"
	schoolsSvc "somotracker/internal/schools/service"
)

// errNoRows is returned when a database query finds no matching row.
var errNoRows = sql.ErrNoRows

// Service handles auth business logic: OTP, sessions, school context.
type Service struct {
	store       store.StoreInterface
	codeSender  brevo.CodeSender
	rateLimiter ratelimit.Limiter
	keyBuilder  ratelimit.KeyBuilder
	cfg         *config.Config
	log         *logger.Logger
	redisClient *redis.Client
	schoolsSvc  schoolsSvc.ServiceInterface
}

// New creates an auth service.
func New(s store.StoreInterface, cs brevo.CodeSender, rateLimiter ratelimit.Limiter, keyBuilder ratelimit.KeyBuilder, cfg *config.Config, log *logger.Logger, schoolsSvc schoolsSvc.ServiceInterface) *Service {
	return &Service{store: s, codeSender: cs, rateLimiter: rateLimiter, keyBuilder: keyBuilder, cfg: cfg, log: log, schoolsSvc: schoolsSvc}
}

// WithRedis sets the Redis client for session cache invalidation.
func (s *Service) WithRedis(redisClient *redis.Client) *Service {
	s.redisClient = redisClient
	return s
}

// RequestOTPRequest is the input for requesting an OTP.
type RequestOTPRequest struct {
	Email string
}

// RequestOTPResponse is the response for requesting an OTP.
type RequestOTPResponse struct {
	OK          bool   `json:"ok"`
	Message     string `json:"message"`
	ChallengeID string `json:"challenge_id"`
}

// RequestOTP handles the OTP request flow.
func (s *Service) RequestOTP(ctx context.Context, req RequestOTPRequest) (RequestOTPResponse, error) {
	// Normalize email
	normalizedEmail := email.NormalizeEmail(req.Email)

	// Validate email syntax
	if !isValidEmail(normalizedEmail) {
		return RequestOTPResponse{}, apperr.New(apperr.INVALID_EMAIL, "invalid email address")
	}

	// Invalidate any existing unused challenges for this email
	if err := s.store.InvalidateChallengesByEmail(ctx, normalizedEmail); err != nil {
		s.log.Error(ctx, err, "invalidate existing challenges failed", "email", s.keyBuilder.EmailLogID(normalizedEmail))
		// Non-fatal, continue
	}

	// Generate 6-digit OTP code
	code, err := generateOTP()
	if err != nil {
		return RequestOTPResponse{}, apperr.Wrap(apperr.INTERNAL_ERROR, "generate OTP", err)
	}

	// Compute HMAC of challenge_id || code
	challengeID := uuid.New()
	codeMac := computeHMAC(s.cfg.EmailHMACKey, challengeID, code)

	expiresAt := time.Now().Add(s.cfg.OTPValidity())

	// Encrypt the outbox payload (email + code + expiry) with a key derived
	// from EMAIL_HMAC_KEY. The plaintext code is never stored in the database.
	encryptedPayload, err := crypto.EncryptOTPPayload(normalizedEmail, code, expiresAt, crypto.DeriveKey(s.cfg.EmailHMACKey))
	if err != nil {
		return RequestOTPResponse{}, apperr.Wrap(apperr.INTERNAL_ERROR, "encrypt outbox payload", err)
	}

	// Write the challenge and the outbox row in a single transaction so the
	// outbox entry is durable even though email delivery is deferred to the
	// background worker (ADR-0004).
	tx, err := s.store.BeginTx(ctx)
	if err != nil {
		return RequestOTPResponse{}, apperr.Wrap(apperr.INTERNAL_ERROR, "begin transaction", err)
	}
	// Rollback returns an error if the transaction was already committed,
	// which is safe to ignore. Guard against nil tx (e.g. in tests).
	if tx != nil {
		defer func() { _ = tx.Rollback() }()
	}
	txStore := s.store.WithTx(tx)

	challenge, err := txStore.CreateLoginChallenge(ctx, challengeID, normalizedEmail, codeMac, expiresAt)
	if err != nil {
		return RequestOTPResponse{}, apperr.Wrap(apperr.INTERNAL_ERROR, "create login challenge", err)
	}

	_, err = txStore.CreateEmailOutbox(ctx, challenge.ID, encryptedPayload)
	if err != nil {
		return RequestOTPResponse{}, apperr.Wrap(apperr.INTERNAL_ERROR, "create email outbox", err)
	}

	if tx != nil {
		if err := tx.Commit(); err != nil {
			return RequestOTPResponse{}, apperr.Wrap(apperr.INTERNAL_ERROR, "commit transaction", err)
		}
	}

	// Email delivery is handled asynchronously by the outbox worker
	// (internal/platform/outbox). Do not send Brevo here; the worker polls
	// pending outbox rows, retries on transient failures, and transitions
	// rows to sent/failed.

	// Always return generic success - never reveal account existence
	return RequestOTPResponse{
		OK:          true,
		Message:     "If an account exists for this email, a code has been sent.",
		ChallengeID: challenge.ID.String(),
	}, nil
}

// isValidEmail performs basic email syntax validation.
func isValidEmail(email string) bool {
	atIndex := -1
	for i, c := range email {
		if c == '@' {
			atIndex = i
			break
		}
	}
	if atIndex <= 0 || atIndex == len(email)-1 {
		return false
	}
	for i := atIndex + 1; i < len(email); i++ {
		if email[i] == '.' {
			return true
		}
	}
	return false
}

// generateOTP creates a 6-digit numeric OTP.
func generateOTP() (string, error) {
	bytes := make([]byte, 6)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	result := ""
	for _, b := range bytes {
		digit := int(b) % 10
		result += string(rune('0' + digit))
	}
	return result, nil
}

// computeHMAC computes HMAC-SHA256(server_secret, challenge_id || code).
func computeHMAC(secret string, challengeID uuid.UUID, code string) []byte {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(challengeID[:])
	mac.Write([]byte(code))
	return mac.Sum(nil)
}

// generateSessionToken creates a 256-bit opaque random session token.
func generateSessionToken() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// HashToken computes SHA-256 of the raw token.
func HashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

// VerifyOTPRequest is the input for verifying an OTP.
type VerifyOTPRequest struct {
	ChallengeID uuid.UUID
	Code        string
	ClientIP    string // client IP for IP-based rate limiting
}

// VerifyOTPResponse is the response for verifying an OTP.
// SessionToken is internal only (used by handler to set HttpOnly cookie).
// It is NOT serialized to JSON for the browser.
type VerifyOTPResponse struct {
	OK              bool   `json:"ok"`
	Message         string `json:"message"`
	SessionToken    string `json:"-"`
	NeedsOnboarding bool   `json:"needs_onboarding"`
}

// VerifyOTP handles OTP verification and session creation.
func (s *Service) VerifyOTP(ctx context.Context, req VerifyOTPRequest) (VerifyOTPResponse, error) {
	challenge, err := s.store.GetLoginChallengeByID(ctx, req.ChallengeID)
	if err != nil {
		if errors.Is(err, errNoRows) {
			return VerifyOTPResponse{}, apperr.New(apperr.INVALID_TOKEN, "invalid or expired challenge")
		}
		return VerifyOTPResponse{}, apperr.Wrap(apperr.INTERNAL_ERROR, "get challenge", err)
	}

	// Check invalidation (superseded by resend)
	if challenge.InvalidatedAt.Valid {
		return VerifyOTPResponse{}, apperr.New(apperr.INVALID_TOKEN, "challenge invalidated")
	}

	// Check expiry
	if time.Now().After(challenge.ExpiresAt) {
		return VerifyOTPResponse{}, apperr.New(apperr.INVALID_TOKEN, "challenge expired")
	}

	// Rate limit per email (max 20 verification attempts per day)
	if s.rateLimiter != nil {
		emailKey := s.keyBuilder.OTPVerifyEmailKey(challenge.EmailNormalized)
		decision, err := s.rateLimiter.Allow(ctx, emailKey, s.cfg.RateLimitOTPVerifyEmailPerDay, 24*time.Hour)
		decision = ratelimit.ApplyShadowMode(s.cfg, "otp_verify", decision)
		if err != nil {
			s.log.Error(ctx, err, "email rate limit check failed", "challenge_id", challenge.ID)
			return VerifyOTPResponse{}, apperr.New(apperr.INTERNAL_ERROR, "rate limit check failed")
		}
		if !decision.Allowed {
			return VerifyOTPResponse{}, apperr.New(apperr.RATE_LIMITED, "too many verification attempts for this email")
		}
	}

	// Rate limit per IP (max 50 verification attempts per minute)
	if s.rateLimiter != nil {
		if req.ClientIP != "" {
			ipKey := s.keyBuilder.OTPVerifyIPKey(ratelimit.NormalizeIP(req.ClientIP))
			decision, err := s.rateLimiter.Allow(ctx, ipKey, s.cfg.RateLimitOTPVerifyIPPerMin, time.Minute)
			decision = ratelimit.ApplyShadowMode(s.cfg, "otp_verify", decision)
			if err != nil {
				s.log.Error(ctx, err, "IP rate limit check failed", "challenge_id", challenge.ID)
				return VerifyOTPResponse{}, apperr.New(apperr.INTERNAL_ERROR, "rate limit check failed")
			}
			if !decision.Allowed {
				return VerifyOTPResponse{}, apperr.New(apperr.RATE_LIMITED, "too many verification attempts from this IP")
			}
		}
	}

	// Check attempts (database authoritative limit)
	if challenge.AttemptCount >= challenge.MaxAttempts {
		return VerifyOTPResponse{}, apperr.New(apperr.INVALID_TOKEN, "max attempts exceeded")
	}

	// Check already used
	if challenge.UsedAt.Valid {
		return VerifyOTPResponse{}, apperr.New(apperr.INVALID_TOKEN, "challenge already used")
	}

	// Compute expected HMAC
	expectedMac := computeHMAC(s.cfg.EmailHMACKey, challenge.ID, req.Code)

	// Constant-time comparison
	if !hmac.Equal(challenge.CodeMac, expectedMac) {
		// Atomically increment attempt count on incorrect code
		if err := s.store.IncrementChallengeAttempt(ctx, challenge.ID); err != nil {
			s.log.Error(ctx, err, "increment challenge attempt failed", "challenge_id", challenge.ID)
		}
		return VerifyOTPResponse{}, apperr.New(apperr.INVALID_TOKEN, "invalid code")
	}

	// Mark challenge as used atomically (conditional update).
	// RowsAffected == 0 means a concurrent request already claimed it.
	result, err := s.store.MarkChallengeUsed(ctx, challenge.ID)
	if err != nil {
		return VerifyOTPResponse{}, apperr.Wrap(apperr.INTERNAL_ERROR, "mark challenge used", err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return VerifyOTPResponse{}, apperr.New(apperr.INVALID_TOKEN, "challenge already claimed")
	}

	// Resolve user by email. If none exists, check for a pending school invite.
	// If an invite exists, provision the user in the inviter's organization and
	// school (skip onboarding). Otherwise, just-in-time provision a standalone
	// account with a temporary session for onboarding.
	user, err := s.store.GetUserByNormalizedEmail(ctx, challenge.EmailNormalized)
	justCreated := false
	if err != nil {
		if !errors.Is(err, errNoRows) {
			return VerifyOTPResponse{}, apperr.Wrap(apperr.INTERNAL_ERROR, "get user", err)
		}

		// Check for a pending school invite for this email.
		invite, inviteErr := s.store.GetPendingSchoolInviteByEmail(ctx, challenge.EmailNormalized)
		if inviteErr == nil {
			// Invite found: create user in the inviter's organization, create
			// the school membership, and accept the invite — all atomically.
			// The user is fully provisioned (org + school already exist), so
			// onboarding is not required.
			user, err = s.store.CreateUser(ctx, invite.OrganizationID, challenge.EmailNormalized, challenge.EmailNormalized, "")
			if err != nil {
				return VerifyOTPResponse{}, apperr.Wrap(apperr.INTERNAL_ERROR, "create user", err)
			}

			tx, txErr := s.store.BeginTx(ctx)
			if txErr != nil {
				return VerifyOTPResponse{}, apperr.Wrap(apperr.INTERNAL_ERROR, "begin transaction", txErr)
			}
			txStore := s.store.WithTx(tx)
			defer func() { _ = tx.Rollback() }()

			if _, err := txStore.CreateUserSchool(ctx, invite.OrganizationID, user.ID, invite.SchoolID, invite.Role); err != nil {
				return VerifyOTPResponse{}, apperr.Wrap(apperr.INTERNAL_ERROR, "create school membership", err)
			}
			if _, err := txStore.AcceptSchoolInvite(ctx, invite.ID); err != nil {
				return VerifyOTPResponse{}, apperr.Wrap(apperr.INTERNAL_ERROR, "accept invite", err)
			}
			if err := tx.Commit(); err != nil {
				return VerifyOTPResponse{}, apperr.Wrap(apperr.INTERNAL_ERROR, "commit transaction", err)
			}

			justCreated = false
		} else {
			// No pending invite: standard JIT provisioning with a new org.
			orgName := fmt.Sprintf("org-%s", challenge.ID.String()[:8])
			org, createOrgErr := s.store.CreateOrganization(ctx, orgName)
			if createOrgErr != nil {
				return VerifyOTPResponse{}, apperr.Wrap(apperr.INTERNAL_ERROR, "create organization", createOrgErr)
			}

			// NOTE: Do NOT create a school here during JIT provisioning. The school
			// is created during onboarding (POST /api/v1/auth/onboard) when the user
			// provides the proper school name. Creating a placeholder "School" here
			// would leave an orphaned record with no user_school membership if the
			// user never completes onboarding.
			user, err = s.store.CreateUser(ctx, org.ID, challenge.EmailNormalized, challenge.EmailNormalized, "")
			if err != nil {
				return VerifyOTPResponse{}, apperr.Wrap(apperr.INTERNAL_ERROR, "create user", err)
			}
			justCreated = true
		}
	}

	// Generate opaque session token
	rawToken, err := generateSessionToken()
	if err != nil {
		return VerifyOTPResponse{}, apperr.Wrap(apperr.INTERNAL_ERROR, "generate session token", err)
	}
	tokenHash := HashToken(rawToken)

	// Get user's schools
	schools, err := s.store.GetSchoolsByUser(ctx, user.ID)
	if err != nil {
		return VerifyOTPResponse{}, apperr.Wrap(apperr.INTERNAL_ERROR, "get user schools", err)
	}

	// Determine active school: auto-select if exactly one, NULL if multiple
	var activeSchoolID uuid.NullUUID
	if len(schools) == 1 {
		activeSchoolID = uuid.NullUUID{UUID: schools[0].ID, Valid: true}
	}

	// Temp session TTL: 30 minutes for onboarding, full timeout otherwise
	sessionTTL := s.cfg.SessionAbsoluteTimeout()
	sessionType := "full"
	if justCreated {
		sessionTTL = 30 * time.Minute
		sessionType = "temporary"
	}

	expiresAt := time.Now().Add(sessionTTL)

	// Create session
	_, err = s.store.CreateSession(ctx, tokenHash, user.ID, user.OrganizationID, activeSchoolID, sessionType, expiresAt)
	if err != nil {
		return VerifyOTPResponse{}, apperr.Wrap(apperr.INTERNAL_ERROR, "create session", err)
	}

	return VerifyOTPResponse{
		OK:              true,
		Message:         "Code verified successfully.",
		SessionToken:    rawToken,
		NeedsOnboarding: justCreated,
	}, nil
}

// Onboard completes organization onboarding: sets org name, school name,
// user name, marks onboarding complete, and upgrades the session from
// temporary to full.
// Onboard completes organization onboarding: sets org name, school name,
// user name, marks onboarding complete, and upgrades the session from
// temporary to full. All mutations run in a single transaction; the old
// temporary session is revoked and a new full session is created with the
// active school set and an extended expiry (session token rotation on
// privilege elevation).
func (s *Service) Onboard(ctx context.Context, userID, orgID uuid.UUID, oldTokenHash []byte, orgName, schoolName, userName string, countryID, educationSystemID uuid.NullUUID) (string, error) {
	// Begin a transaction so all onboarding mutations are atomic.
	tx, err := s.store.BeginTx(ctx)
	if err != nil {
		return "", apperr.Wrap(apperr.INTERNAL_ERROR, "begin transaction", err)
	}
	// Rollback returns an error if the transaction was already committed,
	// which is safe to ignore. Guard against nil tx (e.g. in tests).
	if tx != nil {
		defer func() { _ = tx.Rollback() }()
	}

	// All subsequent store operations run within the transaction.
	txStore := s.store.WithTx(tx)

	// Update organization name and mark onboarding complete
	if err := txStore.UpdateOrganization(ctx, orgID, orgName); err != nil {
		return "", apperr.Wrap(apperr.INTERNAL_ERROR, "update organization", err)
	}

	// Update user name
	if err := txStore.UpdateUser(ctx, userID, userName); err != nil {
		return "", apperr.Wrap(apperr.INTERNAL_ERROR, "update user", err)
	}

	// Create school
	school, err := s.schoolsSvc.CreateSchoolWithTx(ctx, tx, orgID, schoolName, countryID, educationSystemID)
	if err != nil {
		return "", apperr.Wrap(apperr.INTERNAL_ERROR, "create school", err)
	}

	// Add the user as an owner of the new school
	if _, err := txStore.CreateUserSchool(ctx, orgID, userID, school.ID, string(rbac.RoleOwner)); err != nil {
		return "", apperr.Wrap(apperr.INTERNAL_ERROR, "add user to school", err)
	}

	// Revoke the old temporary session (token rotation on privilege elevation)
	if err := txStore.RevokeSession(ctx, oldTokenHash, "onboarded"); err != nil {
		return "", apperr.Wrap(apperr.INTERNAL_ERROR, "revoke old session", err)
	}
	// Invalidate the old session from Redis cache
	if s.redisClient != nil {
		if err := s.redisClient.Del(ctx, "session:"+hex.EncodeToString(oldTokenHash)).Err(); err != nil {
			s.log.Error(ctx, err, "session cache invalidation failed on onboard")
		}
	}

	// Generate a new session token for the upgraded full session
	rawToken, err := generateSessionToken()
	if err != nil {
		return "", apperr.Wrap(apperr.INTERNAL_ERROR, "generate session token", err)
	}
	tokenHash := HashToken(rawToken)

	// Extended expiry for full session
	sessionTTL := s.cfg.SessionAbsoluteTimeout()
	expiresAt := time.Now().Add(sessionTTL)

	// Create new full session with active school set
	if _, err := txStore.CreateSession(ctx, tokenHash, userID, orgID, uuid.NullUUID{UUID: school.ID, Valid: true}, "full", expiresAt); err != nil {
		return "", apperr.Wrap(apperr.INTERNAL_ERROR, "create session", err)
	}

	// Per-school seeding is enqueued asynchronously by CreateSchoolWithTx via
	// the school_seeding_outbox table. No synchronous seeding here.

	if tx != nil {
		if err := tx.Commit(); err != nil {
			return "", apperr.Wrap(apperr.INTERNAL_ERROR, "commit transaction", err)
		}
	}

	return rawToken, nil
}

// GetSessionByTokenHash retrieves a session by its token hash.
func (s *Service) GetSessionByTokenHash(ctx context.Context, tokenHash []byte) (storegen.Session, error) {
	return s.store.GetSessionByTokenHash(ctx, tokenHash)
}

// GetCurrentUser retrieves the authenticated user's profile details by ID.
func (s *Service) GetCurrentUser(ctx context.Context, userID uuid.UUID) (storegen.User, error) {
	return s.store.GetUserByID(ctx, userID)
}

// RecoverAccount performs account recovery for a user who has lost email
// access. An administrator of the same organization verifies the user's
// identity through out-of-band channels, then updates the user's email and
// invalidates all existing sessions. The new email is NOT logged (PII
// protection per ADR-0026).
//
// All mutations run in a single transaction: email update, session revocation,
// and audit logging are atomic.
func (s *Service) RecoverAccount(ctx context.Context, adminID, targetUserID uuid.UUID, newEmail, reason string) error {
	normalizedEmail := normalizeEmail(newEmail)

	tx, err := s.store.BeginTx(ctx)
	if err != nil {
		return apperr.Wrap(apperr.INTERNAL_ERROR, "begin transaction", err)
	}
	if tx != nil {
		defer func() { _ = tx.Rollback() }()
	}
	txStore := s.store.WithTx(tx)

	// Verify the target user exists
	targetUser, err := txStore.GetUserByID(ctx, targetUserID)
	if err != nil {
		return apperr.Wrap(apperr.NOT_FOUND, "target user not found", err)
	}

	// Verify the admin exists and is an admin on the same organization
	adminUser, err := txStore.GetUserByID(ctx, adminID)
	if err != nil {
		return apperr.Wrap(apperr.NOT_FOUND, "admin user not found", err)
	}
	if adminUser.OrganizationID != targetUser.OrganizationID {
		return apperr.New(apperr.FORBIDDEN, "admin and target user are not in the same organization")
	}

	// Verify the admin has admin or owner role on at least one school in
	// the same organization. This is enforced at the handler layer by
	// rbac.RequireAdmin; here we verify org membership only.

	// Update the user's email
	if err := txStore.UpdateUserEmail(ctx, targetUserID, newEmail, normalizedEmail); err != nil {
		return apperr.Wrap(apperr.INTERNAL_ERROR, "update user email", err)
	}

	// Revoke all existing sessions for the target user
	if err := txStore.RevokeAllSessionsForUser(ctx, targetUserID, "account_recovery"); err != nil {
		return apperr.Wrap(apperr.INTERNAL_ERROR, "revoke all sessions", err)
	}

	// Record the recovery audit event (new email is NOT logged)
	if err := txStore.CreateAccountRecoveryAuditLog(ctx, targetUserID, adminID, "email_change", reason); err != nil {
		return apperr.Wrap(apperr.INTERNAL_ERROR, "create audit log", err)
	}

	if tx != nil {
		if err := tx.Commit(); err != nil {
			return apperr.Wrap(apperr.INTERNAL_ERROR, "commit transaction", err)
		}
	}

	return nil
}

// ListUsersParams holds parameters for listing users.
type ListUsersParams struct {
	Search  string
	Status  string
	Role    string
	Cursor  string
	Limit   int
}

// ListUsers returns a page of users with optional search, status, and role filters.
func (s *Service) ListUsers(ctx context.Context, params ListUsersParams) ([]storegen.User, string, error) {
	users, nextCursor, err := s.store.ListUsers(ctx, store.ListUsersParams{
		Search:  params.Search,
		Status:  params.Status,
		Role:    params.Role,
		Cursor:  params.Cursor,
		Limit:   params.Limit,
	})
	if err != nil {
		return nil, "", apperr.Wrap(apperr.INTERNAL_ERROR, "list users", err)
	}
	return users, nextCursor, nil
}

// normalizeEmail lowercases and trims an email address.
func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// RevokeSession marks a session as revoked by token hash and invalidates
// the session cache so revoked sessions cannot be served from Redis.
func (s *Service) RevokeSession(ctx context.Context, tokenHash []byte, reason string) error {
	if err := s.store.RevokeSession(ctx, tokenHash, reason); err != nil {
		return err
	}
	if s.redisClient != nil {
		if err := s.redisClient.Del(ctx, "session:"+hex.EncodeToString(tokenHash)).Err(); err != nil {
			s.log.Error(ctx, err, "session cache invalidation failed")
		}
	}
	return nil
}
