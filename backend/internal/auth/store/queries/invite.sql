-- name: CreateSchoolInvite :one
INSERT INTO school_invites (organization_id, school_id, email, invited_by, role, token, expires_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id, organization_id, school_id, email, invited_by, role, token, status, expires_at, accepted_at, created_at;

-- name: GetSchoolInviteByToken :one
SELECT id, organization_id, school_id, email, invited_by, role, token, status, expires_at, accepted_at, created_at
FROM school_invites
WHERE token = $1 AND status = 'pending';

-- name: GetSchoolInviteByID :one
SELECT id, organization_id, school_id, email, invited_by, role, token, status, expires_at, accepted_at, created_at
FROM school_invites
WHERE id = $1;

-- name: RescindSchoolInvite :exec
UPDATE school_invites
SET status = 'rescinded'
WHERE id = $1 AND status = 'pending';

-- name: AcceptSchoolInvite :execresult
UPDATE school_invites
SET status = 'accepted', accepted_at = NOW()
WHERE id = $1 AND status = 'pending';

-- name: GetUserByNormalizedEmailForInvite :one
SELECT id, organization_id, email, normalized_email, name, status, email_verified_at, created_at, updated_at, deleted_at
FROM users
WHERE normalized_email = $1 AND deleted_at IS NULL;

-- name: ListSchoolInvites :many
SELECT id, organization_id, school_id, email, invited_by, role, token, status, expires_at, accepted_at, created_at
FROM school_invites
WHERE school_id = $1
  AND ($2::text = '' OR status = $2::invite_status)
  AND ($3::text = '' OR email ILIKE '%' || $3::text || '%')
  AND ($4::timestamptz = '0001-01-01T00:00:00Z' OR (created_at, id) < ($4::timestamptz, $5::uuid))
ORDER BY created_at DESC, id DESC
LIMIT $6;

-- name: CountSchoolInvites :one
SELECT COUNT(*)
FROM school_invites
WHERE school_id = $1
  AND ($2::text = '' OR status = $2::invite_status)
  AND ($3::text = '' OR email ILIKE '%' || $3::text || '%');

-- name: ExpireSchoolInvites :many
UPDATE school_invites
SET status = 'expired'
WHERE expires_at < NOW() AND status = 'pending'
RETURNING id;

-- name: ResendSchoolInvite :one
UPDATE school_invites
SET token = $2, expires_at = $3, status = 'pending'
WHERE id = $1 AND status IN ('pending', 'expired')
RETURNING id, organization_id, school_id, email, invited_by, role, token, status, expires_at, accepted_at, created_at;
