package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"somotracker/internal/platform/db"
)

// Store wraps raw SQL queries for the admins domain (users with admin role).
type Store struct {
	pool *db.Pool
	tx   *sql.Tx
}

// New creates an admins store.
func New(pool *db.Pool) *Store {
	return &Store{pool: pool}
}

// WithTx returns a Store bound to the given transaction.
func (s *Store) WithTx(tx *sql.Tx) StoreInterface {
	return &Store{tx: tx}
}

// BeginTx starts a new transaction on the store's connection pool.
func (s *Store) BeginTx(ctx context.Context) (*sql.Tx, error) {
	return s.pool.StdlibDB.BeginTx(ctx, nil)
}

// db returns the underlying DB executor (pool or transaction).
func (s *Store) db() queryer {
	if s.tx != nil {
		return s.tx
	}
	return s.pool.StdlibDB
}

type queryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// ListAdmins returns a page of users with the admin role for a school,
// with optional search, sort, and status filter parameters.
func (s *Store) ListAdmins(ctx context.Context, schoolID uuid.UUID, limit, offset int32, search, sortBy, sortOrder, statuses string) ([]Admin, error) {
	query := `
		SELECT u.id, u.email, u.name, u.status, u.email_verified_at, u.created_at, u.updated_at,
		       us.role, us.status AS membership_status
		FROM users u
		JOIN user_schools us ON us.user_id = u.id
		WHERE u.deleted_at IS NULL
		  AND us.school_id = $1
		  AND us.role = 'admin'
		  AND us.status = 'ACTIVE'
		  AND us.revoked_at IS NULL
		  AND ($2::text = '' OR u.name ILIKE '%' || $2 || '%' OR u.email ILIKE '%' || $2 || '%')
		  AND ($5::text = '' OR u.status = ANY(string_to_array($5, ',')::user_status[]))
		ORDER BY u.created_at DESC, u.id DESC
		LIMIT $3 OFFSET $4
	`
	rows, err := s.db().QueryContext(ctx, query, schoolID, search, limit, offset, statuses)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var admins []Admin
	for rows.Next() {
		var a Admin
		var emailVerifiedAt sql.NullTime
		if err := rows.Scan(
			&a.ID, &a.Email, &a.Name, &a.Status, &emailVerifiedAt, &a.CreatedAt, &a.UpdatedAt,
			&a.Role, &a.MembershipStatus,
		); err != nil {
			return nil, err
		}
		a.EmailVerifiedAt = emailVerifiedAt
		admins = append(admins, a)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return admins, nil
}

// ListAdminsCursor returns a page of admins using keyset pagination.
// Only supports the default sort (created_at DESC, id DESC).
func (s *Store) ListAdminsCursor(ctx context.Context, schoolID uuid.UUID, limit int32, search, statuses string, cursorCreatedAt time.Time, cursorID uuid.UUID) ([]Admin, error) {
	query := `
		SELECT u.id, u.email, u.name, u.status, u.email_verified_at, u.created_at, u.updated_at,
		       us.role, us.status AS membership_status
		FROM users u
		JOIN user_schools us ON us.user_id = u.id
		WHERE u.deleted_at IS NULL
		  AND us.school_id = $1
		  AND us.role = 'admin'
		  AND us.status = 'ACTIVE'
		  AND us.revoked_at IS NULL
		  AND ($2::text = '' OR u.name ILIKE '%' || $2 || '%' OR u.email ILIKE '%' || $2 || '%')
		  AND ($3::text = '' OR u.status = ANY(string_to_array($3, ',')::user_status[]))
		  AND (u.created_at, u.id) > ($4::timestamptz, $5::uuid)
		ORDER BY u.created_at DESC, u.id DESC
		LIMIT $6
	`
	rows, err := s.db().QueryContext(ctx, query, schoolID, search, statuses, cursorCreatedAt, cursorID, limit)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var admins []Admin
	for rows.Next() {
		var a Admin
		var emailVerifiedAt sql.NullTime
		if err := rows.Scan(
			&a.ID, &a.Email, &a.Name, &a.Status, &emailVerifiedAt, &a.CreatedAt, &a.UpdatedAt,
			&a.Role, &a.MembershipStatus,
		); err != nil {
			return nil, err
		}
		a.EmailVerifiedAt = emailVerifiedAt
		admins = append(admins, a)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return admins, nil
}

// GetAdminByID returns a single admin by ID within a school.
func (s *Store) GetAdminByID(ctx context.Context, adminID, schoolID uuid.UUID) (*Admin, error) {
	query := `
		SELECT u.id, u.email, u.name, u.status, u.email_verified_at, u.created_at, u.updated_at,
		       us.role, us.status AS membership_status
		FROM users u
		JOIN user_schools us ON us.user_id = u.id
		WHERE u.deleted_at IS NULL
		  AND u.id = $1
		  AND us.school_id = $2
		  AND us.role = 'admin'
		  AND us.status = 'ACTIVE'
		  AND us.revoked_at IS NULL
	`
	row := s.db().QueryRowContext(ctx, query, adminID, schoolID)
	var a Admin
	var emailVerifiedAt sql.NullTime
	if err := row.Scan(
		&a.ID, &a.Email, &a.Name, &a.Status, &emailVerifiedAt, &a.CreatedAt, &a.UpdatedAt,
		&a.Role, &a.MembershipStatus,
	); err != nil {
		return nil, err
	}
	a.EmailVerifiedAt = emailVerifiedAt
	return &a, nil
}

// GetUserSchoolByID returns the user's membership on a school, used for RBAC checks.
func (s *Store) GetUserSchoolByID(ctx context.Context, userID, schoolID uuid.UUID) (*UserSchool, error) {
	query := `
		SELECT role, status
		FROM user_schools
		WHERE user_id = $1 AND school_id = $2 AND status = 'ACTIVE' AND revoked_at IS NULL
	`
	row := s.db().QueryRowContext(ctx, query, userID, schoolID)
	var us UserSchool
	if err := row.Scan(&us.Role, &us.Status); err != nil {
		return nil, err
	}
	return &us, nil
}

// Admin represents a user with the admin role.
type Admin struct {
	ID               string      `json:"id"`
	Email            string      `json:"email"`
	Name             string      `json:"name,omitempty"`
	Status           string      `json:"status"`
	EmailVerifiedAt  sql.NullTime `json:"email_verified_at"`
	CreatedAt        string      `json:"created_at"`
	UpdatedAt        string      `json:"updated_at"`
	Role             string      `json:"role"`
	MembershipStatus string      `json:"membership_status"`
}

// UserSchool represents a user's membership in a school.
type UserSchool struct {
	Role   string
	Status string
}
