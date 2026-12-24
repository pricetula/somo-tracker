package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	storegen "somotracker/internal/auth/store/gen"
	"somotracker/internal/platform/db"
)

// Store wraps sqlc-generated queries.
type Store struct {
	q    *storegen.Queries
	pool *db.Pool
}

// AbandonedOrgInfo describes an organization created during JIT provisioning
// that was never completed via onboarding.
type AbandonedOrgInfo struct {
	OrgID      uuid.UUID
	OrgName    string
	UserID     uuid.UUID
	UserEmail  string
	SchoolID   uuid.UUID
	SchoolName string
	SessionID  uuid.UUID
}

// New creates a store.
func New(q *storegen.Queries, pool *db.Pool) *Store {
	return &Store{q: q, pool: pool}
}

// WithTx returns a Store bound to the given transaction, so that multiple
// store operations run atomically within the transaction.
func (s *Store) WithTx(tx *sql.Tx) StoreInterface {
	return &Store{q: s.q.WithTx(tx), pool: s.pool}
}

// BeginTx starts a new transaction on the store's connection pool.
func (s *Store) BeginTx(ctx context.Context) (*sql.Tx, error) {
	return s.pool.StdlibDB.BeginTx(ctx, nil)
}

// GetUserByNormalizedEmail retrieves a user by normalized email.
func (s *Store) GetUserByNormalizedEmail(ctx context.Context, email string) (storegen.User, error) {
	row, err := s.q.GetUserByNormalizedEmail(ctx, email)
	if err != nil {
		return storegen.User{}, err
	}
	return storegen.User{
		ID:              row.ID,
		OrganizationID:  row.OrganizationID,
		Email:           row.Email,
		NormalizedEmail: row.NormalizedEmail,
		Name:            row.Name,
		Status:          row.Status,
		EmailVerifiedAt: row.EmailVerifiedAt,
		CreatedAt:       row.CreatedAt,
		UpdatedAt:       row.UpdatedAt,
		DeletedAt:       row.DeletedAt,
	}, nil
}

// CreateOrganization creates a new organization.
func (s *Store) CreateOrganization(ctx context.Context, name string) (storegen.Organization, error) {
	return s.q.CreateOrganization(ctx, name)
}

// CreateUser creates a new user with email_verified_at set (OTP-verified email).
func (s *Store) CreateUser(ctx context.Context, orgID uuid.UUID, email, normalizedEmail, name string) (storegen.User, error) {
	row, err := s.q.CreateUser(ctx, storegen.CreateUserParams{
		OrganizationID:  orgID,
		Email:           email,
		NormalizedEmail: normalizedEmail,
		Name:            sql.NullString{String: name, Valid: true},
	})
	if err != nil {
		return storegen.User{}, err
	}
	return storegen.User{
		ID:              row.ID,
		OrganizationID:  row.OrganizationID,
		Email:           row.Email,
		NormalizedEmail: row.NormalizedEmail,
		Name:            row.Name,
		Status:          row.Status,
		EmailVerifiedAt: row.EmailVerifiedAt,
		CreatedAt:       row.CreatedAt,
		UpdatedAt:       row.UpdatedAt,
		DeletedAt:       row.DeletedAt,
	}, nil
}

// CreateUserSchool links a user to a school within their organization with the given role.
func (s *Store) CreateUserSchool(ctx context.Context, orgID, userID, schoolID uuid.UUID, role string) (storegen.UserSchool, error) {
	return s.q.CreateUserSchool(ctx, storegen.CreateUserSchoolParams{
		OrganizationID: orgID,
		UserID:         userID,
		SchoolID:       schoolID,
		Role:           role,
	})
}

// UpdateOrganization updates an organization's name and marks onboarding completed.
func (s *Store) UpdateOrganization(ctx context.Context, orgID uuid.UUID, name string) error {
	return s.q.UpdateOrganization(ctx, storegen.UpdateOrganizationParams{
		Name: name,
		ID:   orgID,
	})
}

// UpdateUser updates a user's display name.
func (s *Store) UpdateUser(ctx context.Context, userID uuid.UUID, name string) error {
	return s.q.UpdateUser(ctx, storegen.UpdateUserParams{
		Name: sql.NullString{String: name, Valid: true},
		ID:   userID,
	})
}

// UpdateUserEmail updates a user's email and normalized_email during account
// recovery. The normalized_email is derived from the email by the caller.
func (s *Store) UpdateUserEmail(ctx context.Context, userID uuid.UUID, email, normalizedEmail string) error {
	_, err := s.pool.StdlibDB.ExecContext(ctx,
		`UPDATE users SET email = $1, normalized_email = $2, updated_at = NOW() WHERE id = $3`,
		email, normalizedEmail, userID,
	)
	return err
}

// RevokeAllSessionsForUser revokes all sessions for a user, used during
// account recovery to invalidate any existing access.
func (s *Store) RevokeAllSessionsForUser(ctx context.Context, userID uuid.UUID, reason string) error {
	_, err := s.pool.StdlibDB.ExecContext(ctx,
		`UPDATE sessions SET revoked_at = NOW(), revocation_reason = $2 WHERE user_id = $1 AND revoked_at IS NULL`,
		userID, reason,
	)
	return err
}

// CreateAccountRecoveryAuditLog records an account recovery event. The new
// email is intentionally NOT logged (PII protection per ADR-0026).
func (s *Store) CreateAccountRecoveryAuditLog(ctx context.Context, userID, adminID uuid.UUID, action, reason string) error {
	_, err := s.pool.StdlibDB.ExecContext(ctx,
		`INSERT INTO account_recovery_audit_log (user_id, admin_id, action, reason)
		 VALUES ($1, $2, $3, $4)`,
		userID, adminID, action, reason,
	)
	return err
}

// UpdateSessionType upgrades all temporary sessions for a user to full.
func (s *Store) UpdateSessionType(ctx context.Context, userID uuid.UUID) error {
	return s.q.UpdateSessionType(ctx, userID)
}

// UpdateSession updates all temporary sessions for a user: active school,
// session type, and expiry.
func (s *Store) UpdateSession(ctx context.Context, activeSchoolID uuid.NullUUID, sessionType string, expiresAt time.Time, userID uuid.UUID) error {
	return s.q.UpdateSession(ctx, storegen.UpdateSessionParams{
		ActiveSchoolID: activeSchoolID,
		SessionType:    sessionType,
		ExpiresAt:      expiresAt,
		UserID:         userID,
	})
}

// RevokeSession marks a session as revoked by token hash.
func (s *Store) RevokeSession(ctx context.Context, tokenHash []byte, reason string) error {
	return s.q.RevokeSession(ctx, storegen.RevokeSessionParams{
		RevocationReason: sql.NullString{String: reason, Valid: true},
		TokenHash:        tokenHash,
	})
}

// GetSessionByTokenHash retrieves a session by its token hash.
func (s *Store) GetSessionByTokenHash(ctx context.Context, tokenHash []byte) (storegen.Session, error) {
	row, err := s.q.GetSessionByTokenHash(ctx, tokenHash)
	if err != nil {
		return storegen.Session{}, err
	}
	return storegen.Session{
		ID:               row.ID,
		TokenHash:        row.TokenHash,
		UserID:           row.UserID,
		OrganizationID:   row.OrganizationID,
		ActiveSchoolID:   row.ActiveSchoolID,
		SessionType:      row.SessionType,
		CreatedAt:        row.CreatedAt,
		LastSeenAt:       row.LastSeenAt,
		ExpiresAt:        row.ExpiresAt,
		RevokedAt:        row.RevokedAt,
		RevocationReason: row.RevocationReason,
	}, nil
}

// CreateLoginChallenge creates a new login challenge.
func (s *Store) CreateLoginChallenge(ctx context.Context, challengeID uuid.UUID, emailNormalized string, codeMac []byte, expiresAt time.Time) (storegen.LoginChallenge, error) {
	return s.q.CreateLoginChallenge(ctx, storegen.CreateLoginChallengeParams{
		ID:              challengeID,
		EmailNormalized: emailNormalized,
		CodeMac:         codeMac,
		ExpiresAt:       expiresAt,
	})
}

// GetLoginChallengeByID retrieves a challenge by ID.
func (s *Store) GetLoginChallengeByID(ctx context.Context, id uuid.UUID) (storegen.LoginChallenge, error) {
	return s.q.GetLoginChallengeByID(ctx, id)
}

// MarkChallengeUsed marks a challenge as used.
func (s *Store) MarkChallengeUsed(ctx context.Context, id uuid.UUID) (sql.Result, error) {
	return s.q.MarkChallengeUsed(ctx, id)
}

// IncrementChallengeAttempt atomically increments the attempt counter.
func (s *Store) IncrementChallengeAttempt(ctx context.Context, id uuid.UUID) error {
	return s.q.IncrementChallengeAttempt(ctx, id)
}

// CreateEmailOutbox creates an email outbox record.
func (s *Store) CreateEmailOutbox(ctx context.Context, challengeID uuid.UUID, encryptedPayload []byte) (storegen.EmailOutbox, error) {
	return s.q.CreateEmailOutbox(ctx, storegen.CreateEmailOutboxParams{
		ChallengeID:      challengeID,
		EncryptedPayload: encryptedPayload,
	})
}

// ClaimNextPendingOutbox claims the next due pending outbox row with FOR UPDATE SKIP LOCKED.
func (s *Store) ClaimNextPendingOutbox(ctx context.Context) (storegen.EmailOutbox, error) {
	return s.q.ClaimNextPendingOutbox(ctx)
}

// MarkOutboxSent marks an outbox row as sent, storing the provider message id.
func (s *Store) MarkOutboxSent(ctx context.Context, id uuid.UUID, providerMessageID string) error {
	return s.q.MarkOutboxSent(ctx, storegen.MarkOutboxSentParams{
		ID:                id,
		ProviderMessageID: sql.NullString{String: providerMessageID, Valid: true},
	})
}

// MarkOutboxFailed increments attempts, sets the next attempt time, and transitions
// to 'failed' when the attempt budget is exhausted.
func (s *Store) MarkOutboxFailed(ctx context.Context, id uuid.UUID, nextAttemptAt time.Time, status string) error {
	return s.q.MarkOutboxFailed(ctx, storegen.MarkOutboxFailedParams{
		ID:            id,
		NextAttemptAt: sql.NullTime{Time: nextAttemptAt, Valid: true},
		Status:        status,
	})
}

// GetActiveSession retrieves an active session by token hash.
func (s *Store) GetActiveSession(ctx context.Context, tokenHash []byte) (storegen.Session, error) {
	row, err := s.q.GetActiveSession(ctx, tokenHash)
	if err != nil {
		return storegen.Session{}, err
	}
	return storegen.Session{
		ID:               row.ID,
		TokenHash:        row.TokenHash,
		UserID:           row.UserID,
		OrganizationID:   row.OrganizationID,
		ActiveSchoolID:   row.ActiveSchoolID,
		CreatedAt:        row.CreatedAt,
		LastSeenAt:       row.LastSeenAt,
		ExpiresAt:        row.ExpiresAt,
		RevokedAt:        row.RevokedAt,
		RevocationReason: row.RevocationReason,
	}, nil
}

// CreateSession creates a new session.
func (s *Store) CreateSession(ctx context.Context, tokenHash []byte, userID, orgID uuid.UUID, activeSchoolID uuid.NullUUID, sessionType string, expiresAt time.Time) (storegen.Session, error) {
	row, err := s.q.CreateSession(ctx, storegen.CreateSessionParams{
		TokenHash:      tokenHash,
		UserID:         userID,
		OrganizationID: orgID,
		ActiveSchoolID: activeSchoolID,
		SessionType:    sessionType,
		ExpiresAt:      expiresAt,
	})
	if err != nil {
		return storegen.Session{}, err
	}
	return storegen.Session{
		ID:               row.ID,
		TokenHash:        row.TokenHash,
		UserID:           row.UserID,
		OrganizationID:   row.OrganizationID,
		ActiveSchoolID:   row.ActiveSchoolID,
		SessionType:      row.SessionType,
		CreatedAt:        row.CreatedAt,
		LastSeenAt:       row.LastSeenAt,
		ExpiresAt:        row.ExpiresAt,
		RevokedAt:        row.RevokedAt,
		RevocationReason: row.RevocationReason,
	}, nil
}

// GetSchoolsByUser lists schools a user has access to.
func (s *Store) GetSchoolsByUser(ctx context.Context, userID uuid.UUID) ([]storegen.School, error) {
	rows, err := s.q.GetSchoolsByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	schools := make([]storegen.School, len(rows))
	for i, row := range rows {
		schools[i] = storegen.School{
			ID:             row.ID,
			OrganizationID: row.OrganizationID,
			Name:           row.Name,
			Status:         row.Status,
			CreatedAt:      row.CreatedAt,
			UpdatedAt:      row.UpdatedAt,
			DeletedAt:      row.DeletedAt,
		}
	}
	return schools, nil
}

// GetUserSchoolByID retrieves a user-school membership by IDs (for session revalidation).
func (s *Store) GetUserSchoolByID(ctx context.Context, userID, schoolID uuid.UUID) (*storegen.UserSchool, error) {
	us, err := s.q.GetUserSchoolByID(ctx, storegen.GetUserSchoolByIDParams{
		UserID:   userID,
		SchoolID: schoolID,
	})
	if err != nil {
		return nil, err
	}
	return &us, nil
}

// InvalidateChallengesByEmail marks all unused challenges for an email as used.
func (s *Store) InvalidateChallengesByEmail(ctx context.Context, emailNormalized string) error {
	return s.q.InvalidateChallengesByEmail(ctx, emailNormalized)
}

// GetUserByID retrieves a user by ID (for session revalidation).
func (s *Store) GetUserByID(ctx context.Context, id uuid.UUID) (storegen.User, error) {
	row := s.pool.StdlibDB.QueryRowContext(ctx,
		`SELECT id, organization_id, email, normalized_email, name, status, created_at, updated_at, deleted_at
		 FROM users WHERE id = $1`,
		id,
	)
	var u storegen.User
	var deletedAt sql.NullTime
	err := row.Scan(&u.ID, &u.OrganizationID, &u.Email, &u.NormalizedEmail, &u.Name, &u.Status, &u.CreatedAt, &u.UpdatedAt, &deletedAt)
	u.DeletedAt = deletedAt
	if err != nil {
		return storegen.User{}, err
	}
	return u, nil
}

// GetOrganizationByID retrieves an organization by ID (for session revalidation).
func (s *Store) GetOrganizationByID(ctx context.Context, id uuid.UUID) (storegen.Organization, error) {
	row := s.pool.StdlibDB.QueryRowContext(ctx,
		`SELECT id, name, status, created_at, updated_at, deleted_at
		 FROM organizations WHERE id = $1`,
		id,
	)
	var org storegen.Organization
	var deletedAt sql.NullTime
	err := row.Scan(&org.ID, &org.Name, &org.Status, &org.CreatedAt, &org.UpdatedAt, &deletedAt)
	org.DeletedAt = deletedAt
	if err != nil {
		return storegen.Organization{}, err
	}
	return org, nil
}

// FindExpiredTempSessions returns organizations that were JIT-provisioned
// (name like 'org-%') with an expired temporary session and no completed
// onboarding (no user_school membership).
func (s *Store) FindExpiredTempSessions(ctx context.Context) ([]AbandonedOrgInfo, error) {
	rows, err := s.pool.StdlibDB.QueryContext(ctx, `
		SELECT s.id, o.id, o.name, u.id, u.email, sc.id, sc.name
		FROM sessions s
		JOIN organizations o ON o.id = s.organization_id
		JOIN users u ON u.id = s.user_id
		LEFT JOIN schools sc ON sc.id = s.active_school_id
		WHERE s.session_type = 'temporary'
		  AND s.expires_at < NOW()
		  AND o.name LIKE 'org-%'
		  AND NOT EXISTS (
		    SELECT 1 FROM user_schools us WHERE us.user_id = u.id
		  )
		ORDER BY s.expires_at ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("find expired temp sessions: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var items []AbandonedOrgInfo
	for rows.Next() {
		var i AbandonedOrgInfo
		var schoolID, schoolName sql.NullString
		if err := rows.Scan(
			&i.SessionID, &i.OrgID, &i.OrgName, &i.UserID, &i.UserEmail,
			&schoolID, &schoolName,
		); err != nil {
			return nil, fmt.Errorf("scan abandoned org info: %w", err)
		}
		if schoolID.Valid {
			i.SchoolID = uuid.MustParse(schoolID.String)
			i.SchoolName = schoolName.String
		}
		items = append(items, i)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate abandoned org info: %w", err)
	}
	return items, nil
}

// CleanupAbandonedOrg deletes all data associated with an abandoned
// organization: sessions, challenges, outbox rows, user-school memberships,
// schools, users, and the organization itself. Operations run in a single
// transaction ordered to respect foreign key constraints.
func (s *Store) CleanupAbandonedOrg(ctx context.Context, orgID uuid.UUID) error {
	tx, err := s.pool.StdlibDB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// 1. Delete sessions for this org
	if _, err := tx.ExecContext(ctx, `DELETE FROM sessions WHERE organization_id = $1`, orgID); err != nil {
		return fmt.Errorf("delete sessions: %w", err)
	}

	// 2. Delete email_outbox rows linked to challenges for emails of users in this org
	if _, err := tx.ExecContext(ctx, `
		DELETE FROM email_outbox eo
		USING login_challenges lc, users u
		WHERE eo.challenge_id = lc.id
		  AND lc.email_normalized = u.normalized_email
		  AND u.organization_id = $1
	`, orgID); err != nil {
		return fmt.Errorf("delete email_outbox: %w", err)
	}

	// 3. Delete login_challenges for emails of users in this org
	if _, err := tx.ExecContext(ctx, `
		DELETE FROM login_challenges lc
		USING users u
		WHERE lc.email_normalized = u.normalized_email
		  AND u.organization_id = $1
	`, orgID); err != nil {
		return fmt.Errorf("delete login_challenges: %w", err)
	}

	// 4. Delete user-school memberships for this org
	if _, err := tx.ExecContext(ctx, `DELETE FROM user_schools WHERE organization_id = $1`, orgID); err != nil {
		return fmt.Errorf("delete user_schools: %w", err)
	}

	// 5. Delete schools for this org
	if _, err := tx.ExecContext(ctx, `DELETE FROM schools WHERE organization_id = $1`, orgID); err != nil {
		return fmt.Errorf("delete schools: %w", err)
	}

	// 6. Delete users for this org
	if _, err := tx.ExecContext(ctx, `DELETE FROM users WHERE organization_id = $1`, orgID); err != nil {
		return fmt.Errorf("delete users: %w", err)
	}

	// 7. Delete the organization
	if _, err := tx.ExecContext(ctx, `DELETE FROM organizations WHERE id = $1`, orgID); err != nil {
		return fmt.Errorf("delete organization: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}

// CreateSchoolInvite creates a pending school invite, optionally storing the
// invitee's name details so they can be applied to the users table on accept.
func (s *Store) CreateSchoolInvite(ctx context.Context, orgID, schoolID, invitedBy uuid.UUID, email, firstName, lastName, role, token string, expiresAt time.Time) (storegen.SchoolInvite, error) {
	row, err := s.q.CreateSchoolInvite(ctx, storegen.CreateSchoolInviteParams{
		OrganizationID: orgID,
		SchoolID:       schoolID,
		Email:          email,
		FirstName:      sql.NullString{String: firstName, Valid: firstName != ""},
		LastName:       sql.NullString{String: lastName, Valid: lastName != ""},
		InvitedBy:      invitedBy,
		Role:           role,
		Token:          token,
		ExpiresAt:      expiresAt,
	})
	if err != nil {
		return storegen.SchoolInvite{}, err
	}
	return storegen.SchoolInvite{
		ID:             row.ID,
		OrganizationID: row.OrganizationID,
		SchoolID:       row.SchoolID,
		Email:          row.Email,
		FirstName:      row.FirstName,
		LastName:       row.LastName,
		InvitedBy:      row.InvitedBy,
		Role:           row.Role,
		Token:          row.Token,
		Status:         row.Status,
		ExpiresAt:      row.ExpiresAt,
		AcceptedAt:     row.AcceptedAt,
		CreatedAt:      row.CreatedAt,
	}, nil
}

// GetSchoolInviteByToken retrieves a pending invite by its token.
func (s *Store) GetSchoolInviteByToken(ctx context.Context, token string) (storegen.SchoolInvite, error) {
	row, err := s.q.GetSchoolInviteByToken(ctx, token)
	if err != nil {
		return storegen.SchoolInvite{}, err
	}
	return storegen.SchoolInvite{
		ID:             row.ID,
		OrganizationID: row.OrganizationID,
		SchoolID:       row.SchoolID,
		Email:          row.Email,
		FirstName:      row.FirstName,
		LastName:       row.LastName,
		InvitedBy:      row.InvitedBy,
		Role:           row.Role,
		Token:          row.Token,
		Status:         row.Status,
		ExpiresAt:      row.ExpiresAt,
		AcceptedAt:     row.AcceptedAt,
		CreatedAt:      row.CreatedAt,
	}, nil
}

// GetPendingSchoolInviteByEmail retrieves a pending school invite by email address.
func (s *Store) GetPendingSchoolInviteByEmail(ctx context.Context, email string) (storegen.SchoolInvite, error) {
	row := s.pool.StdlibDB.QueryRowContext(ctx, `
		SELECT id, organization_id, school_id, email, first_name, last_name, invited_by, role, token, status, expires_at, accepted_at, created_at
		FROM school_invites
		WHERE email = $1 AND status = 'pending'
		LIMIT 1
	`, email)
	var i storegen.SchoolInvite
	err := row.Scan(
		&i.ID,
		&i.OrganizationID,
		&i.SchoolID,
		&i.Email,
		&i.FirstName,
		&i.LastName,
		&i.InvitedBy,
		&i.Role,
		&i.Token,
		&i.Status,
		&i.ExpiresAt,
		&i.AcceptedAt,
		&i.CreatedAt,
	)
	return i, err
}

// GetSchoolInviteByID retrieves an invite by its ID.
func (s *Store) GetSchoolInviteByID(ctx context.Context, id uuid.UUID) (storegen.SchoolInvite, error) {
	row, err := s.q.GetSchoolInviteByID(ctx, id)
	if err != nil {
		return storegen.SchoolInvite{}, err
	}
	return storegen.SchoolInvite{
		ID:             row.ID,
		OrganizationID: row.OrganizationID,
		SchoolID:       row.SchoolID,
		Email:          row.Email,
		FirstName:      row.FirstName,
		LastName:       row.LastName,
		InvitedBy:      row.InvitedBy,
		Role:           row.Role,
		Token:          row.Token,
		Status:         row.Status,
		ExpiresAt:      row.ExpiresAt,
		AcceptedAt:     row.AcceptedAt,
		CreatedAt:      row.CreatedAt,
	}, nil
}

// RescindSchoolInvite marks a pending invite as rescinded.
func (s *Store) RescindSchoolInvite(ctx context.Context, id uuid.UUID) error {
	return s.q.RescindSchoolInvite(ctx, id)
}

// AcceptSchoolInvite marks a pending invite as accepted.
// Returns sql.Result so callers can check RowsAffected() for concurrency safety.
func (s *Store) AcceptSchoolInvite(ctx context.Context, id uuid.UUID) (sql.Result, error) {
	return s.q.AcceptSchoolInvite(ctx, id)
}

// ListSchoolInvites returns a page of invites for a school with cursor-based
// pagination. The caller fetches limit+1 rows to detect has_more.
func (s *Store) ListSchoolInvites(ctx context.Context, schoolID uuid.UUID, status, search string, cursorCreatedAt time.Time, cursorID uuid.UUID, limit int32) ([]storegen.SchoolInvite, error) {
	rows, err := s.q.ListSchoolInvites(ctx, storegen.ListSchoolInvitesParams{
		SchoolID:         schoolID,
		Column2:          status,
		Column3:          search,
		Column4:          cursorCreatedAt,
		Column5:          cursorID,
		Limit:            limit,
	})
	if err != nil {
		return nil, err
	}
	invites := make([]storegen.SchoolInvite, len(rows))
	for i, row := range rows {
		invites[i] = storegen.SchoolInvite{
			ID:             row.ID,
			OrganizationID: row.OrganizationID,
			SchoolID:       row.SchoolID,
			Email:          row.Email,
			FirstName:      row.FirstName,
			LastName:       row.LastName,
			InvitedBy:      row.InvitedBy,
			Role:           row.Role,
			Token:          row.Token,
			Status:         row.Status,
			ExpiresAt:      row.ExpiresAt,
			AcceptedAt:     row.AcceptedAt,
			CreatedAt:      row.CreatedAt,
		}
	}
	return invites, nil
}

// ExpireSchoolInvites transitions pending invites whose expires_at has passed
// to 'expired' status. Returns the IDs of expired invites.
func (s *Store) ExpireSchoolInvites(ctx context.Context) ([]uuid.UUID, error) {
	return s.q.ExpireSchoolInvites(ctx)
}

// ResendSchoolInvite regenerates the token, resets expires_at, and sets
// status to 'pending' for a pending or expired invite. Returns the updated invite.
func (s *Store) ResendSchoolInvite(ctx context.Context, inviteID uuid.UUID, token string, expiresAt time.Time) (storegen.SchoolInvite, error) {
	row, err := s.q.ResendSchoolInvite(ctx, storegen.ResendSchoolInviteParams{
		ID:         inviteID,
		Token:      token,
		ExpiresAt:  expiresAt,
	})
	if err != nil {
		return storegen.SchoolInvite{}, err
	}
	return storegen.SchoolInvite{
		ID:             row.ID,
		OrganizationID: row.OrganizationID,
		SchoolID:       row.SchoolID,
		Email:          row.Email,
		FirstName:      row.FirstName,
		LastName:       row.LastName,
		InvitedBy:      row.InvitedBy,
		Role:           row.Role,
		Token:          row.Token,
		Status:         row.Status,
		ExpiresAt:      row.ExpiresAt,
		AcceptedAt:     row.AcceptedAt,
		CreatedAt:      row.CreatedAt,
	}, nil
}
