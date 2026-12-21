package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	storegen "somotracker/internal/auth/store/gen"
)

// StoreInterface defines the methods the auth service needs from the store.
// *Store satisfies this interface automatically.
type StoreInterface interface {
	CreateLoginChallenge(ctx context.Context, challengeID uuid.UUID, emailNormalized string, codeMac []byte, expiresAt time.Time) (storegen.LoginChallenge, error)
	CreateEmailOutbox(ctx context.Context, challengeID uuid.UUID, encryptedPayload []byte) (storegen.EmailOutbox, error)
	// ClaimNextPendingOutbox claims the next due pending outbox row with FOR UPDATE SKIP LOCKED.
	ClaimNextPendingOutbox(ctx context.Context) (storegen.EmailOutbox, error)
	// MarkOutboxSent marks an outbox row as sent, storing the provider message id.
	MarkOutboxSent(ctx context.Context, id uuid.UUID, providerMessageID string) error
	// MarkOutboxFailed increments attempts, sets the next attempt time, and transitions
	// to 'failed' when the attempt budget is exhausted.
	MarkOutboxFailed(ctx context.Context, id uuid.UUID, nextAttemptAt time.Time, status string) error
	GetLoginChallengeByID(ctx context.Context, id uuid.UUID) (storegen.LoginChallenge, error)
	// MarkChallengeUsed atomically marks a challenge as used if still valid.
	// Returns sql.Result so callers can check RowsAffected() for concurrency safety.
	MarkChallengeUsed(ctx context.Context, id uuid.UUID) (sql.Result, error)
	GetUserByNormalizedEmail(ctx context.Context, email string) (storegen.User, error)
	CreateOrganization(ctx context.Context, name string) (storegen.Organization, error)
	CreateUser(ctx context.Context, orgID uuid.UUID, email, normalizedEmail, name string) (storegen.User, error)
	CreateUserSchool(ctx context.Context, orgID, userID, schoolID uuid.UUID, role string) (storegen.UserSchool, error)
	UpdateOrganization(ctx context.Context, orgID uuid.UUID, name string) error
	UpdateUser(ctx context.Context, userID uuid.UUID, name string) error
	UpdateSessionType(ctx context.Context, userID uuid.UUID) error
	// UpdateSession updates all temporary sessions for a user: active school,
	// session type, and expiry.
	UpdateSession(ctx context.Context, activeSchoolID uuid.NullUUID, sessionType string, expiresAt time.Time, userID uuid.UUID) error
	// RevokeSession marks a session as revoked by token hash.
	RevokeSession(ctx context.Context, tokenHash []byte, reason string) error
	GetSessionByTokenHash(ctx context.Context, tokenHash []byte) (storegen.Session, error)
	GetSchoolsByUser(ctx context.Context, userID uuid.UUID) ([]storegen.School, error)
	CreateSession(ctx context.Context, tokenHash []byte, userID, orgID uuid.UUID, activeSchoolID uuid.NullUUID, sessionType string, expiresAt time.Time) (storegen.Session, error)
	// WithTx returns a StoreInterface bound to the given transaction, so that
	// multiple store operations can run atomically.
	WithTx(tx *sql.Tx) StoreInterface
	// BeginTx starts a new transaction on the store's connection pool.
	BeginTx(ctx context.Context) (*sql.Tx, error)
	// InvalidateChallengesByEmail marks all unused challenges for an email as used.
	InvalidateChallengesByEmail(ctx context.Context, emailNormalized string) error
	// IncrementChallengeAttempt atomically increments the attempt counter.
	IncrementChallengeAttempt(ctx context.Context, id uuid.UUID) error
	// GetUserByID retrieves a user by ID (for session revalidation).
	GetUserByID(ctx context.Context, id uuid.UUID) (storegen.User, error)
	// GetOrganizationByID retrieves an organization by ID (for session revalidation).
	GetOrganizationByID(ctx context.Context, id uuid.UUID) (storegen.Organization, error)
	// GetUserSchoolByID retrieves a user-school membership by IDs (for session revalidation).
	GetUserSchoolByID(ctx context.Context, userID, schoolID uuid.UUID) (*storegen.UserSchool, error)

	// ListUsers returns a page of users with optional search, status, and role filters.
	// The second return value is the next cursor for pagination (empty if no more pages).
	ListUsers(ctx context.Context, params ListUsersParams) ([]storegen.User, string, error)

	// FindExpiredTempSessions returns organizations that were JIT-provisioned
	// (name like 'org-%') with an expired temporary session and no completed
	// onboarding (no user_school membership).
	FindExpiredTempSessions(ctx context.Context) ([]AbandonedOrgInfo, error)

	// CleanupAbandonedOrg deletes all data associated with an abandoned
	// organization: sessions, challenges, outbox rows, user-school memberships,
	// schools, users, and the organization itself. Operations run in a single
	// transaction ordered to respect foreign key constraints.
	CleanupAbandonedOrg(ctx context.Context, orgID uuid.UUID) error

	// School invite management
	CreateSchoolInvite(ctx context.Context, orgID, schoolID, invitedBy uuid.UUID, email, role, token string, expiresAt time.Time) (storegen.SchoolInvite, error)
	GetSchoolInviteByToken(ctx context.Context, token string) (storegen.SchoolInvite, error)
	// GetPendingSchoolInviteByEmail retrieves a pending school invite by email address.
	GetPendingSchoolInviteByEmail(ctx context.Context, email string) (storegen.SchoolInvite, error)
	GetSchoolInviteByID(ctx context.Context, id uuid.UUID) (storegen.SchoolInvite, error)
	RescindSchoolInvite(ctx context.Context, id uuid.UUID) error
	// AcceptSchoolInvite returns sql.Result so callers can check RowsAffected()
	// for concurrency safety (two requests accepting the same invite simultaneously).
	AcceptSchoolInvite(ctx context.Context, id uuid.UUID) (sql.Result, error)
	// ListSchoolInvites returns a page of invites for a school with cursor-based
	// pagination. limit+1 rows are fetched so the caller can detect has_more.
	ListSchoolInvites(ctx context.Context, schoolID uuid.UUID, status, search string, cursorCreatedAt time.Time, cursorID uuid.UUID, limit int32) ([]storegen.SchoolInvite, error)
	// ExpireSchoolInvites transitions pending invites whose expires_at has passed
	// to 'expired' status. Returns the IDs of expired invites.
	ExpireSchoolInvites(ctx context.Context) ([]uuid.UUID, error)
	// ResendSchoolInvite regenerates the token, resets expires_at, and sets
	// status to 'pending' for a pending or expired invite. Returns the updated
	// invite. Only pending or expired invites can be re-sent.
	ResendSchoolInvite(ctx context.Context, inviteID uuid.UUID, token string, expiresAt time.Time) (storegen.SchoolInvite, error)

	// Account recovery (ADR-0026)

	// UpdateUserEmail updates a user's email and normalized_email during
	// account recovery. The normalized_email must be pre-computed by the
	// caller (lowercased, trimmed).
	UpdateUserEmail(ctx context.Context, userID uuid.UUID, email, normalizedEmail string) error

	// RevokeAllSessionsForUser revokes all active sessions for a user,
	// used during account recovery to invalidate existing access.
	RevokeAllSessionsForUser(ctx context.Context, userID uuid.UUID, reason string) error

	// CreateAccountRecoveryAuditLog records an account recovery event.
	// The new email is intentionally NOT logged (PII protection per ADR-0026).
	CreateAccountRecoveryAuditLog(ctx context.Context, userID, adminID uuid.UUID, action, reason string) error
}
