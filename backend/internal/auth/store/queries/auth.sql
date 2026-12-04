-- name: GetOrCreateUser :one
INSERT INTO users (organization_id, email, normalized_email, status, email_verified_at)
VALUES ($1, $2, $3, 'ACTIVE', NULL)
ON CONFLICT (normalized_email) DO NOTHING
RETURNING id, organization_id, email, normalized_email, status, email_verified_at, created_at, updated_at, deleted_at;

-- name: GetUserByNormalizedEmail :one
SELECT id, organization_id, email, normalized_email, name, status, email_verified_at, created_at, updated_at, deleted_at
FROM users
WHERE normalized_email = $1 AND deleted_at IS NULL;

-- name: CreateOrganization :one
INSERT INTO organizations (name, status)
VALUES ($1, 'ACTIVE')
RETURNING id, name, status, created_at, updated_at, deleted_at, onboarding_completed_at;

-- name: CreateUser :one
INSERT INTO users (organization_id, email, normalized_email, name, status, email_verified_at)
VALUES ($1, $2, $3, $4, 'ACTIVE', NOW())
RETURNING id, organization_id, email, normalized_email, name, status, email_verified_at, created_at, updated_at, deleted_at;

-- name: CreateSchool :one
INSERT INTO schools (organization_id, name, country_id, education_system_id, status)
VALUES ($1, $2, $3, $4, 'ACTIVE')
RETURNING id, organization_id, name, country_id, education_system_id, status, created_at, updated_at, deleted_at;

-- name: CreateUserSchool :one
INSERT INTO user_schools (organization_id, user_id, school_id, role, status)
VALUES ($1, $2, $3, 'owner', 'ACTIVE')
RETURNING id, organization_id, user_id, school_id, role, status, created_at, revoked_at;

-- name: UpdateOrganization :exec
UPDATE organizations
SET name = $1, onboarding_completed_at = NOW(), updated_at = NOW()
WHERE id = $2;

-- name: UpdateUser :exec
UPDATE users
SET name = $1, updated_at = NOW()
WHERE id = $2;

-- name: UpdateSessionType :exec
UPDATE sessions
SET session_type = 'full'
WHERE user_id = $1 AND session_type = 'temporary';

-- name: UpdateSession :exec
UPDATE sessions
SET active_school_id = $1,
    session_type = $2,
    expires_at = $3
WHERE user_id = $4 AND session_type = 'temporary';

-- name: RevokeSession :exec
UPDATE sessions
SET revoked_at = NOW(), revocation_reason = $1
WHERE token_hash = $2 AND revoked_at IS NULL;

-- name: GetSessionByTokenHash :one
SELECT id, token_hash, user_id, organization_id, active_school_id, session_type, created_at, last_seen_at, expires_at, revoked_at, revocation_reason
FROM sessions
WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > NOW();

-- name: CreateLoginChallenge :one
INSERT INTO login_challenges (id, email_normalized, purpose, code_mac, expires_at, attempt_count, max_attempts)
VALUES ($1, $2, 'login', $3, $4, 0, 5)
RETURNING id, email_normalized, purpose, code_mac, expires_at, attempt_count, max_attempts, used_at, invalidated_at, created_at;

-- name: GetLoginChallengeByID :one
SELECT id, email_normalized, purpose, code_mac, expires_at, attempt_count, max_attempts, used_at, invalidated_at, created_at
FROM login_challenges
WHERE id = $1;

-- name: MarkChallengeUsed :execresult
UPDATE login_challenges
SET used_at = NOW()
WHERE id = $1
  AND used_at IS NULL
  AND invalidated_at IS NULL
  AND expires_at > NOW()
  AND attempt_count < max_attempts;

-- name: IncrementChallengeAttempt :exec
UPDATE login_challenges
SET attempt_count = attempt_count + 1
WHERE id = $1
  AND used_at IS NULL
  AND invalidated_at IS NULL
  AND expires_at > NOW()
  AND attempt_count < max_attempts;

-- name: InvalidateChallengesByEmail :exec
UPDATE login_challenges
SET invalidated_at = NOW()
WHERE email_normalized = $1 AND used_at IS NULL AND invalidated_at IS NULL;

-- name: CreateEmailOutbox :one
INSERT INTO email_outbox (challenge_id, message_type, status, encrypted_payload)
VALUES ($1, 'otp', 'pending', $2)
RETURNING id, challenge_id, message_type, status, attempts, next_attempt_at, provider_message_id, encrypted_payload, created_at, sent_at;

-- name: ClaimNextPendingOutbox :one
SELECT id, challenge_id, message_type, status, attempts, next_attempt_at, provider_message_id, encrypted_payload, created_at, sent_at
FROM email_outbox
WHERE status = 'pending'
  AND (next_attempt_at IS NULL OR next_attempt_at <= NOW())
ORDER BY next_attempt_at NULLS FIRST, created_at ASC
LIMIT 1
FOR UPDATE SKIP LOCKED;

-- name: MarkOutboxSent :exec
UPDATE email_outbox
SET status = 'sent', sent_at = NOW(), provider_message_id = $2
WHERE id = $1 AND status = 'pending';

-- name: MarkOutboxFailed :exec
UPDATE email_outbox
SET attempts = attempts + 1,
    next_attempt_at = $2,
    status = $3
WHERE id = $1 AND status = 'pending';

-- name: GetActiveSession :one
SELECT id, token_hash, user_id, organization_id, active_school_id, created_at, last_seen_at, expires_at, revoked_at, revocation_reason
FROM sessions
WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > NOW();

-- name: CreateSession :one
INSERT INTO sessions (token_hash, user_id, organization_id, active_school_id, session_type, expires_at)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id, token_hash, user_id, organization_id, active_school_id, session_type, created_at, last_seen_at, expires_at, revoked_at, revocation_reason;

-- name: GetSchoolsByUser :many
-- Bounded to two rows: callers only need to distinguish zero, one, or many schools.
SELECT s.id, s.organization_id, s.name, s.status, s.created_at, s.updated_at, s.deleted_at
FROM schools s
JOIN user_schools us ON us.school_id = s.id AND us.organization_id = s.organization_id
WHERE us.user_id = $1 AND us.status = 'ACTIVE' AND s.deleted_at IS NULL
ORDER BY s.name
LIMIT 2;

-- name: ListSchoolsByUser :many
SELECT s.id, s.organization_id, s.name, s.status, s.created_at, s.updated_at, s.deleted_at
FROM schools s
JOIN user_schools us ON us.school_id = s.id AND us.organization_id = s.organization_id
WHERE us.user_id = $1 AND us.status = 'ACTIVE' AND s.deleted_at IS NULL
ORDER BY s.name
LIMIT $2 OFFSET $3;

-- name: GetUserSchoolByID :one
SELECT us.id, us.organization_id, us.user_id, us.school_id, us.role, us.status, us.created_at, us.revoked_at
FROM user_schools us
WHERE us.user_id = $1 AND us.school_id = $2 AND us.status = 'ACTIVE' AND us.revoked_at IS NULL;

-- name: GetSchoolByID :one
SELECT s.id, s.organization_id, s.name, s.country_id, s.education_system_id,
       s.school_type, s.language_of_instruction, s.registration_number,
       s.status, s.created_at, s.updated_at, s.deleted_at
FROM schools s
WHERE s.id = $1 AND s.deleted_at IS NULL;

-- name: UpdateSchool :exec
UPDATE schools
SET name = $2,
    school_type = $3,
    language_of_instruction = $4,
    updated_at = NOW()
WHERE id = $1 AND deleted_at IS NULL;

-- name: GetSchoolGradingScale :one
SELECT sgs.id, sgs.school_id, sgs.education_system_id, sgs.name,
       sgs.is_default, sgs.is_active, sgs.created_at, sgs.updated_at
FROM school_grading_scales sgs
WHERE sgs.school_id = $1 AND sgs.is_active = TRUE
LIMIT 1;

-- name: ListSchoolGradingBands :many
SELECT sgb.id, sgb.school_grading_scale_id, sgb.grade, sgb.scale_type,
       sgb.rubric_level, sgb.min_score, sgb.max_score, sgb.sort_order,
       sgb.created_at, sgb.updated_at
FROM school_grading_bands sgb
JOIN school_grading_scales sgs ON sgs.id = sgb.school_grading_scale_id
WHERE sgs.school_id = $1 AND sgs.is_active = TRUE
ORDER BY sgb.sort_order;

-- name: UpsertSchoolGradingScale :one
INSERT INTO school_grading_scales (school_id, education_system_id, name, is_default, is_active)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (school_id, name) DO UPDATE SET
  is_default = EXCLUDED.is_default,
  is_active = EXCLUDED.is_active,
  updated_at = NOW()
RETURNING id, school_id, education_system_id, name, is_default, is_active, created_at, updated_at;

-- name: UpsertSchoolGradingBand :one
INSERT INTO school_grading_bands (school_grading_scale_id, grade, scale_type, rubric_level, min_score, max_score, sort_order)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (school_grading_scale_id, grade) DO UPDATE SET
  scale_type = EXCLUDED.scale_type,
  rubric_level = EXCLUDED.rubric_level,
  min_score = EXCLUDED.min_score,
  max_score = EXCLUDED.max_score,
  sort_order = EXCLUDED.sort_order,
  updated_at = NOW()
RETURNING id, school_grading_scale_id, grade, scale_type, rubric_level, min_score, max_score, sort_order, created_at, updated_at;

-- name: ListSchoolSubjects :many
SELECT ss.id, ss.school_id, ss.education_level_id, ss.code, ss.name,
       ss.is_compulsory, ss.is_active, ss.created_at
FROM school_subjects ss
WHERE ss.school_id = $1 AND ss.is_active = TRUE
ORDER BY ss.code
LIMIT $2 OFFSET $3;

-- name: UpsertSchoolSubject :one
INSERT INTO school_subjects (school_id, education_level_id, code, name, is_compulsory, is_active)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (school_id, education_level_id, code) DO UPDATE SET
  name = EXCLUDED.name,
  is_compulsory = EXCLUDED.is_compulsory,
  is_active = EXCLUDED.is_active
RETURNING id, school_id, education_level_id, code, name, is_compulsory, is_active, created_at;

-- name: CreateAcademicYear :one
INSERT INTO academic_years (school_id, year_label, start_date, end_date, is_active)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, school_id, year_label, start_date, end_date, is_active, created_at, updated_at;

-- name: ListAcademicYearsPage :many
SELECT ay.id, ay.school_id, ay.year_label, ay.start_date, ay.end_date,
       ay.is_active, ay.created_at, ay.updated_at
FROM academic_years ay
WHERE ay.school_id = $1 AND ay.deleted_at IS NULL
ORDER BY ay.start_date DESC
LIMIT $2 OFFSET $3;

-- name: UpdateAcademicYear :exec
UPDATE academic_years
SET year_label = $3, start_date = $4, end_date = $5, is_active = $6, updated_at = NOW()
WHERE id = $1 AND school_id = $2 AND deleted_at IS NULL;

-- name: GetAcademicYearByID :one
SELECT ay.id, ay.school_id, ay.year_label, ay.start_date, ay.end_date,
       ay.is_active, ay.created_at, ay.updated_at
FROM academic_years ay
WHERE ay.id = $1 AND ay.deleted_at IS NULL;

-- name: CreateAcademicTerm :one
INSERT INTO academic_terms (school_id, academic_year_id, term_name, start_date, end_date, sort_order)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id, school_id, academic_year_id, term_name, start_date, end_date, sort_order, created_at;

-- name: ListAcademicTerms :many
SELECT at.id, at.school_id, at.academic_year_id, at.term_name, at.start_date,
       at.end_date, at.sort_order, at.created_at
FROM academic_terms at
WHERE at.school_id = $1 AND at.academic_year_id = $2
ORDER BY at.sort_order
LIMIT $3 OFFSET $4;

-- name: UpdateAcademicTerm :execresult
UPDATE academic_terms
SET term_name = $4, start_date = $5, end_date = $6, sort_order = $7
WHERE id = $1 AND school_id = $2 AND academic_year_id = $3;
