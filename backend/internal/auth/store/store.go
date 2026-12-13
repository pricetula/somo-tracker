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

// CreateSchool creates a new school within an organization.
func (s *Store) CreateSchool(ctx context.Context, orgID uuid.UUID, name string, countryID, educationSystemID uuid.NullUUID) (storegen.School, error) {
	row, err := s.q.CreateSchool(ctx, storegen.CreateSchoolParams{
		OrganizationID:    orgID,
		Name:              name,
		CountryID:         countryID,
		EducationSystemID: educationSystemID,
	})
	if err != nil {
		return storegen.School{}, err
	}
	return storegen.School{
		ID:                row.ID,
		OrganizationID:    row.OrganizationID,
		Name:              row.Name,
		CountryID:         row.CountryID,
		EducationSystemID: row.EducationSystemID,
		Status:            row.Status,
		CreatedAt:         row.CreatedAt,
		UpdatedAt:         row.UpdatedAt,
		DeletedAt:         row.DeletedAt,
	}, nil
}

// SeedSchoolConfig seeds per-school configuration based on the education system.
// It creates its own transaction and commits it. Safe to re-run (idempotent).
// Seeds: grade_years, school_subjects, streams, classes, academic_years,
// academic_terms, school_grading_scales, school_grading_bands.
func (s *Store) SeedSchoolConfig(ctx context.Context, schoolID uuid.UUID, educationSystemID uuid.UUID) error {
	tx, err := s.pool.StdlibDB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	if err := s.SeedSchoolConfigWithTx(ctx, tx, schoolID, educationSystemID); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

// SeedSchoolConfigWithTx seeds per-school configuration within the given
// transaction. The caller is responsible for transaction lifecycle management
// (begin/commit/rollback). This allows seeding to be atomic with the rest of
// the onboarding mutations.
func (s *Store) SeedSchoolConfigWithTx(ctx context.Context, tx *sql.Tx, schoolID uuid.UUID, educationSystemID uuid.UUID) error {
	return s.seedSchoolConfigWithTx(ctx, tx, schoolID, educationSystemID)
}

// seedSchoolConfigWithTx performs the actual seeding work within the given
// transaction. It does not begin or commit the transaction — the caller is
// responsible for transaction lifecycle management. This allows SeedSchoolConfig
// to be called within an existing transaction (e.g. during onboarding) so that
// seeding is atomic with the rest of the onboarding mutations.
func (s *Store) seedSchoolConfigWithTx(ctx context.Context, tx *sql.Tx, schoolID uuid.UUID, educationSystemID uuid.UUID) error {
	// Get education levels for this system
	levels, err := s.q.ListEducationSystemLevels(ctx, educationSystemID)
	if err != nil {
		return fmt.Errorf("list education levels: %w", err)
	}

	// Get subjects for this system
	subjects, err := s.q.ListEducationSystemSubjects(ctx, educationSystemID)
	if err != nil {
		return fmt.Errorf("list education system subjects: %w", err)
	}

	// 1. Insert grade years for each education level
	type gradeYear struct {
		id        uuid.UUID
		gradeName string
	}
	var gradeYears []gradeYear

	for _, level := range levels {
		for i := 1; i <= int(level.YearCount); i++ {
			gradeName := fmt.Sprintf("Grade %d", i)
			if level.LevelName == "Early Years" {
				gradeName = fmt.Sprintf("PP%d", i)
			}
			var id uuid.UUID
			err := tx.QueryRowContext(ctx,
				`INSERT INTO grade_years (school_id, education_level_id, grade_name, grade_number, is_active)
				 VALUES ($1, $2, $3, $4, $5)
				 ON CONFLICT (school_id, education_level_id, grade_number) DO UPDATE SET
					grade_name = EXCLUDED.grade_name,
					is_active = EXCLUDED.is_active
				 RETURNING id`,
				schoolID, level.EducationLevelID, gradeName, i, true,
			).Scan(&id)
			if err != nil {
				return fmt.Errorf("insert grade year %s: %w", gradeName, err)
			}
			gradeYears = append(gradeYears, gradeYear{id: id, gradeName: gradeName})
		}
	}

	// 2. Insert school subjects from global subjects
	for _, subject := range subjects {
		_, err := tx.ExecContext(ctx,
			`INSERT INTO school_subjects (school_id, education_level_id, code, name, is_compulsory, is_active)
			 VALUES ($1, $2, $3, $4, $5, $6)
			 ON CONFLICT (school_id, education_level_id, code) DO UPDATE SET
				name = EXCLUDED.name,
				is_compulsory = EXCLUDED.is_compulsory,
				is_active = EXCLUDED.is_active`,
			schoolID, subject.EducationLevelID, subject.Code, subject.Name, subject.IsCompulsoryDefault, true,
		)
		if err != nil {
			return fmt.Errorf("insert school subject %s: %w", subject.Code, err)
		}
	}

	// 3. Insert default streams
	type stream struct {
		id   uuid.UUID
		name string
	}
	var streams []stream
	for i, name := range []string{"A", "B"} {
		var id uuid.UUID
		err := tx.QueryRowContext(ctx,
			`INSERT INTO streams (school_id, name, sort_order, is_active)
			 VALUES ($1, $2, $3, $4)
			 ON CONFLICT (school_id, name) DO UPDATE SET
				sort_order = EXCLUDED.sort_order,
				is_active = EXCLUDED.is_active
			 RETURNING id`,
			schoolID, name, i+1, true,
		).Scan(&id)
		if err != nil {
			return fmt.Errorf("insert stream %s: %w", name, err)
		}
		streams = append(streams, stream{id: id, name: name})
	}

	// 4. Insert classes (grade_year × stream)
	for _, gy := range gradeYears {
		for _, st := range streams {
			_, err := tx.ExecContext(ctx,
				`INSERT INTO classes (school_id, grade_year_id, stream_id, class_name, is_active)
				 VALUES ($1, $2, $3, $4, $5)
				 ON CONFLICT (grade_year_id, stream_id) DO UPDATE SET
					class_name = EXCLUDED.class_name,
					is_active = EXCLUDED.is_active`,
				schoolID, gy.id, st.id, gy.gradeName+st.name, true,
			)
			if err != nil {
				return fmt.Errorf("insert class %s%s: %w", gy.gradeName, st.name, err)
			}
		}
	}

	// 5. Insert default academic year
	now := time.Now()
	yearLabel := fmt.Sprintf("%d-%d", now.Year(), now.Year()+1)
	var academicYearID uuid.UUID
	err = tx.QueryRowContext(ctx,
		`INSERT INTO academic_years (school_id, year_label, start_date, end_date, is_active)
		 VALUES ($1, $2, $3, $4, $5)
		 ON CONFLICT (school_id, year_label) DO UPDATE SET
			start_date = EXCLUDED.start_date,
			end_date = EXCLUDED.end_date,
			is_active = EXCLUDED.is_active,
			updated_at = NOW()
		 RETURNING id`,
		schoolID, yearLabel,
		time.Date(now.Year(), 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(now.Year()+1, 12, 31, 0, 0, 0, 0, time.UTC),
		true,
	).Scan(&academicYearID)
	if err != nil {
		return fmt.Errorf("insert academic year: %w", err)
	}

	// 6. Insert default academic terms (3 terms)
	terms := []struct {
		name      string
		sortOrder int
		start     time.Month
		end       time.Month
	}{
		{"Term 1", 1, time.January, time.March},
		{"Term 2", 2, time.April, time.June},
		{"Term 3", 3, time.July, time.September},
	}
	for _, term := range terms {
		endDate := time.Date(now.Year(), term.end, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 1, -1)
		_, err := tx.ExecContext(ctx,
			`INSERT INTO academic_terms (school_id, academic_year_id, term_name, start_date, end_date, sort_order)
			 VALUES ($1, $2, $3, $4, $5, $6)
			 ON CONFLICT (school_id, academic_year_id, sort_order) DO UPDATE SET
				term_name = EXCLUDED.term_name,
				start_date = EXCLUDED.start_date,
				end_date = EXCLUDED.end_date`,
			schoolID, academicYearID, term.name,
			time.Date(now.Year(), term.start, 1, 0, 0, 0, 0, time.UTC),
			endDate,
			term.sortOrder,
		)
		if err != nil {
			return fmt.Errorf("insert academic term %s: %w", term.name, err)
		}
	}

	// 7. Seed school grading scale from the education system default
	var systemScaleID uuid.UUID
	err = tx.QueryRowContext(ctx,
		`SELECT id FROM grading_scales
		 WHERE education_system_id = $1 AND school_id IS NULL
		 LIMIT 1`,
		educationSystemID,
	).Scan(&systemScaleID)
	if err != nil && err != sql.ErrNoRows {
		return fmt.Errorf("find system grading scale: %w", err)
	}

	if err == nil {
		var schoolScaleID uuid.UUID
		err := tx.QueryRowContext(ctx,
			`INSERT INTO school_grading_scales (school_id, education_system_id, name, is_default, is_active)
			 VALUES ($1, $2, $3, $4, $5)
			 ON CONFLICT (school_id, name) DO UPDATE SET
				education_system_id = EXCLUDED.education_system_id,
				is_default = EXCLUDED.is_default,
				is_active = EXCLUDED.is_active
			 RETURNING id`,
			schoolID, educationSystemID, "School Default Grading Scale", true, true,
		).Scan(&schoolScaleID)
		if err != nil {
			return fmt.Errorf("insert school grading scale: %w", err)
		}

		// 8. Copy grading bands from system scale to school scale
		var bandID uuid.UUID
		err = tx.QueryRowContext(ctx,
			`SELECT id FROM grading_bands
			 WHERE grading_scale_id = $1
			 ORDER BY sort_order LIMIT 1`,
			systemScaleID,
		).Scan(&bandID)
		if err == nil {
			// Get all bands from the system scale
			type band struct {
				grade       string
				scaleType   string
				rubricLevel *string
				minScore    float64
				maxScore    float64
				sortOrder   int
			}
			var bands []band
			rows, err := tx.QueryContext(ctx,
				`SELECT grade, scale_type, rubric_level, min_score, max_score, sort_order
				 FROM grading_bands
				 WHERE grading_scale_id = $1
				 ORDER BY sort_order`,
				systemScaleID,
			)
			if err != nil {
				return fmt.Errorf("query system grading bands: %w", err)
			}
			defer func() { _ = rows.Close() }()
			for rows.Next() {
				var b band
				var rubricLevel sql.NullString
				if err := rows.Scan(&b.grade, &b.scaleType, &rubricLevel, &b.minScore, &b.maxScore, &b.sortOrder); err != nil {
					return fmt.Errorf("scan grading band: %w", err)
				}
				if rubricLevel.Valid {
					b.rubricLevel = &rubricLevel.String
				}
				bands = append(bands, b)
			}

			for _, b := range bands {
				var rubricLevel interface{}
				if b.rubricLevel != nil {
					rubricLevel = *b.rubricLevel
				}
				_, err := tx.ExecContext(ctx,
					`INSERT INTO school_grading_bands (school_grading_scale_id, grade, scale_type, rubric_level, min_score, max_score, sort_order)
					 VALUES ($1, $2, $3, $4, $5, $6, $7)
					 ON CONFLICT (school_grading_scale_id, grade) DO UPDATE SET
						scale_type = EXCLUDED.scale_type,
						rubric_level = EXCLUDED.rubric_level,
						min_score = EXCLUDED.min_score,
						max_score = EXCLUDED.max_score,
						sort_order = EXCLUDED.sort_order`,
					schoolScaleID, b.grade, b.scaleType, rubricLevel, b.minScore, b.maxScore, b.sortOrder,
				)
				if err != nil {
					return fmt.Errorf("insert school grading band %s: %w", b.grade, err)
				}
			}
		} else if err != sql.ErrNoRows {
			return fmt.Errorf("query system grading bands: %w", err)
		}
	}

	return nil
}

// CreateUserSchool links a user to a school as an owner within their organization.
func (s *Store) CreateUserSchool(ctx context.Context, orgID, userID, schoolID uuid.UUID) (storegen.UserSchool, error) {
	return s.q.CreateUserSchool(ctx, storegen.CreateUserSchoolParams{
		OrganizationID: orgID,
		UserID:         userID,
		SchoolID:       schoolID,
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

// CleanupExpiredSessions deletes sessions that are expired
// (expires_at < NOW()) or revoked (revoked_at IS NOT NULL).
// Returns the number of sessions deleted.
func (s *Store) CleanupExpiredSessions(ctx context.Context) (int64, error) {
	result, err := s.pool.StdlibDB.ExecContext(ctx,
		`DELETE FROM sessions
		 WHERE expires_at < NOW() OR revoked_at IS NOT NULL`,
	)
	if err != nil {
		return 0, fmt.Errorf("cleanup expired sessions: %w", err)
	}
	return result.RowsAffected()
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
		`SELECT id, organization_id, email, email_normalized, name, status, created_at, updated_at, deleted_at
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

// GetSchoolByID retrieves a school by ID (for session revalidation).
func (s *Store) GetSchoolByID(ctx context.Context, id uuid.UUID) (storegen.School, error) {
	row, err := s.q.GetSchoolByID(ctx, id)
	if err != nil {
		return storegen.School{}, err
	}
	return storegen.School{
		ID:             row.ID,
		OrganizationID: row.OrganizationID,
		Name:           row.Name,
		Status:         row.Status,
		CreatedAt:      row.CreatedAt,
		UpdatedAt:      row.UpdatedAt,
		DeletedAt:      row.DeletedAt,
	}, nil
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
