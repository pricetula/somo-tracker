-- name: CreateSchoolInvite :one
INSERT INTO school_invites (organization_id, school_id, email, first_name, last_name, invited_by, role, token, expires_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING id, organization_id, school_id, email, first_name, last_name, invited_by, role, token, status, expires_at, accepted_at, created_at;

-- name: GetSchoolInviteByToken :one
SELECT id, organization_id, school_id, email, first_name, last_name, invited_by, role, token, status, expires_at, accepted_at, created_at
FROM school_invites
WHERE token = $1 AND status = 'pending';

-- name: GetSchoolInviteByID :one
SELECT id, organization_id, school_id, email, first_name, last_name, invited_by, role, token, status, expires_at, accepted_at, created_at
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

-- name: ListSchoolInvites :many
SELECT
    i.id, i.organization_id, i.school_id, i.email, i.first_name, i.last_name,
    i.invited_by, i.role, i.token, i.status, i.expires_at, i.accepted_at, i.created_at,
    u.name AS invited_by_name
FROM school_invites i
LEFT JOIN users u ON u.id = i.invited_by
WHERE i.school_id = $1
  AND ($2::text = '' OR i.status = $2::invite_status)
  AND ($3::text = '' OR i.email ILIKE '%' || $3::text || '%')
  AND ($4::timestamptz = '0001-01-01T00:00:00Z' OR (i.created_at, i.id) < ($4::timestamptz, $5::uuid))
ORDER BY i.created_at DESC, i.id DESC
LIMIT $6;

-- name: ExpireSchoolInvites :many
UPDATE school_invites
SET status = 'expired'
WHERE expires_at < NOW() AND status = 'pending'
RETURNING id;

-- name: ResendSchoolInvite :one
UPDATE school_invites
SET token = $2, expires_at = $3, status = 'pending'
WHERE id = $1 AND status IN ('pending', 'expired')
RETURNING id, organization_id, school_id, email, first_name, last_name, invited_by, role, token, status, expires_at, accepted_at, created_at;
