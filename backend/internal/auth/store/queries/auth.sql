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

-- name: CreateUserSchool :one
INSERT INTO user_schools (organization_id, user_id, school_id, role, status)
VALUES ($1, $2, $3, $4, 'ACTIVE')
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

-- name: GetUserSchoolByID :one
SELECT us.id, us.organization_id, us.user_id, us.school_id, us.role, us.status, us.created_at, us.revoked_at
FROM user_schools us
WHERE us.user_id = $1 AND us.school_id = $2 AND us.status = 'ACTIVE' AND us.revoked_at IS NULL;

-- name: ListUsers :many
SELECT u.id, u.organization_id, u.email, u.normalized_email, u.name, u.status,
       u.email_verified_at, u.created_at, u.updated_at, u.deleted_at
FROM users u
WHERE u.deleted_at IS NULL
  AND ($1::text = '' OR u.email ILIKE '%' || $1::text || '%')
  AND ($2::text = '' OR u.name ILIKE '%' || $2::text || '%')
  AND ($3::user_status = ''::user_status OR u.status = $3::user_status)
  AND ($4::text = '' OR EXISTS (
    SELECT 1 FROM user_schools us
    WHERE us.user_id = u.id AND us.status = 'ACTIVE' AND us.role = $4::text
  ))
  AND ($5::timestamptz = '0001-01-01T00:00:00Z' OR (u.created_at, u.id) < ($5::timestamptz, $6::uuid))
ORDER BY u.created_at DESC, u.id DESC
LIMIT $7;
