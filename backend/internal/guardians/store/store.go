package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	storegen "somotracker/internal/guardians/store/gen"
	"somotracker/internal/platform/db"
)

// Store wraps sqlc-generated queries for the guardians domain.
type Store struct {
	q    *storegen.Queries
	pool *db.Pool
}

// New creates a guardians store.
func New(q *storegen.Queries, pool *db.Pool) *Store {
	return &Store{q: q, pool: pool}
}

// WithTx returns a Store bound to the given transaction.
func (s *Store) WithTx(tx *sql.Tx) StoreInterface {
	return &Store{q: s.q.WithTx(tx), pool: s.pool}
}

// BeginTx starts a new transaction on the store's connection pool.
func (s *Store) BeginTx(ctx context.Context) (*sql.Tx, error) {
	return s.pool.StdlibDB.BeginTx(ctx, nil)
}

// ListGuardians returns a page of active guardians for a school, with optional
// search, sort, relationship, and emergency contact filters.
func (s *Store) ListGuardians(ctx context.Context, schoolID uuid.UUID, limit, offset int32, search, sortBy, sortOrder, relationships, isEmergencyContacts string) ([]storegen.Guardian, error) {
	query := `
		SELECT id, school_id, full_name, phone, email, relationship, address,
		       is_emergency_contact, created_at, updated_at, deleted_at
		FROM guardians
		WHERE school_id = $1 AND deleted_at IS NULL
		  AND ($2::text = '' OR full_name ILIKE '%' || $2 || '%' OR phone ILIKE '%' || $2 || '%' OR email ILIKE '%' || $2 || '%')
		  AND ($6::text = '' OR relationship = ANY(string_to_array($6, ',')))
		  AND ($7::text = '' OR is_emergency_contact::text = ANY(string_to_array($7, ',')))
		ORDER BY
		  CASE WHEN $3 = 'full_name' AND $4 = 'asc' THEN full_name END ASC,
		  CASE WHEN $3 = 'full_name' AND $4 = 'desc' THEN full_name END DESC,
		  CASE WHEN $3 = 'created_at' AND $4 = 'asc' THEN created_at END ASC,
		  CASE WHEN $3 = 'created_at' AND $4 = 'desc' THEN created_at END DESC,
		  created_at DESC
		LIMIT $5 OFFSET $8
	`
	rows, err := s.pool.StdlibDB.QueryContext(ctx, query, schoolID, search, sortBy, sortOrder, limit, relationships, isEmergencyContacts, offset)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var guardians []storegen.Guardian
	for rows.Next() {
		var g storegen.Guardian
		if err := rows.Scan(
			&g.ID, &g.SchoolID, &g.FullName, &g.Phone, &g.Email, &g.Relationship,
			&g.Address, &g.IsEmergencyContact, &g.CreatedAt, &g.UpdatedAt, &g.DeletedAt,
		); err != nil {
			return nil, err
		}
		guardians = append(guardians, g)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return guardians, nil
}

// ListGuardiansCursor returns a page of active guardians using keyset
// pagination. Only supports the default sort (created_at DESC, id DESC).
func (s *Store) ListGuardiansCursor(ctx context.Context, schoolID uuid.UUID, limit int32, search, relationships, isEmergencyContacts string, cursorCreatedAt time.Time, cursorID uuid.UUID) ([]storegen.Guardian, error) {
	query := `
		SELECT id, school_id, full_name, phone, email, relationship, address,
		       is_emergency_contact, created_at, updated_at, deleted_at
		FROM guardians
		WHERE school_id = $1 AND deleted_at IS NULL
		  AND ($2::text = '' OR full_name ILIKE '%' || $2 || '%' OR phone ILIKE '%' || $2 || '%' OR email ILIKE '%' || $2 || '%')
		  AND ($3::text = '' OR relationship = ANY(string_to_array($3, ',')))
		  AND ($4::text = '' OR is_emergency_contact::text = ANY(string_to_array($4, ',')))
		  AND (created_at, id) > ($5::timestamptz, $6::uuid)
		ORDER BY created_at DESC, id DESC
		LIMIT $7
	`
	rows, err := s.pool.StdlibDB.QueryContext(ctx, query, schoolID, search, relationships, isEmergencyContacts, cursorCreatedAt, cursorID, limit)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var guardians []storegen.Guardian
	for rows.Next() {
		var g storegen.Guardian
		if err := rows.Scan(
			&g.ID, &g.SchoolID, &g.FullName, &g.Phone, &g.Email, &g.Relationship,
			&g.Address, &g.IsEmergencyContact, &g.CreatedAt, &g.UpdatedAt, &g.DeletedAt,
		); err != nil {
			return nil, err
		}
		guardians = append(guardians, g)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return guardians, nil
}

// GetGuardianByID returns a single guardian by ID within a school.
func (s *Store) GetGuardianByID(ctx context.Context, guardianID, schoolID uuid.UUID) (*storegen.Guardian, error) {
	row, err := s.q.GetGuardianByID(ctx, storegen.GetGuardianByIDParams{
		ID:       guardianID,
		SchoolID: schoolID,
	})
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// GetGuardianByPhone checks if a phone number already exists for a school.
// Returns uuid.Nil and sql.ErrNoRows if not found.
func (s *Store) GetGuardianByPhone(ctx context.Context, schoolID uuid.UUID, phone string) (uuid.UUID, error) {
	return s.q.GetGuardianByPhone(ctx, storegen.GetGuardianByPhoneParams{
		SchoolID: schoolID,
		Phone:    phone,
	})
}

// CreateGuardian creates a new guardian within a school.
func (s *Store) CreateGuardian(ctx context.Context, schoolID uuid.UUID, fullName, phone, email, relationship, address string, isEmergencyContact bool) (*storegen.Guardian, error) {
	row, err := s.q.CreateGuardian(ctx, storegen.CreateGuardianParams{
		SchoolID:           schoolID,
		FullName:           fullName,
		Phone:              phone,
		Email:              sql.NullString{String: email, Valid: email != ""},
		Relationship:       relationship,
		Address:            sql.NullString{String: address, Valid: address != ""},
		IsEmergencyContact: isEmergencyContact,
	})
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// UpdateGuardian updates a guardian's contact information.
func (s *Store) UpdateGuardian(ctx context.Context, guardianID, schoolID uuid.UUID, fullName, phone, email, relationship, address string, isEmergencyContact bool) error {
	return s.q.UpdateGuardian(ctx, storegen.UpdateGuardianParams{
		ID:                 guardianID,
		SchoolID:           schoolID,
		FullName:           fullName,
		Phone:              phone,
		Email:              sql.NullString{String: email, Valid: email != ""},
		Relationship:       relationship,
		Address:            sql.NullString{String: address, Valid: address != ""},
		IsEmergencyContact: isEmergencyContact,
	})
}

// SoftDeleteGuardian soft-deletes a guardian by setting deleted_at.
func (s *Store) SoftDeleteGuardian(ctx context.Context, guardianID, schoolID uuid.UUID) error {
	return s.q.SoftDeleteGuardian(ctx, storegen.SoftDeleteGuardianParams{
		ID:       guardianID,
		SchoolID: schoolID,
	})
}

// ListStudentGuardians returns all student-guardian links for a student.
func (s *Store) ListStudentGuardians(ctx context.Context, studentID uuid.UUID) ([]storegen.ListStudentGuardiansRow, error) {
	return s.q.ListStudentGuardians(ctx, studentID)
}

// CreateStudentGuardian creates a new student-guardian link.
func (s *Store) CreateStudentGuardian(ctx context.Context, studentID, guardianID uuid.UUID, isPrimary bool) (*storegen.CreateStudentGuardianRow, error) {
	row, err := s.q.CreateStudentGuardian(ctx, storegen.CreateStudentGuardianParams{
		StudentID:  studentID,
		GuardianID: guardianID,
		IsPrimary:  isPrimary,
	})
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// GetStudentGuardianLink returns the link between a student and guardian.
func (s *Store) GetStudentGuardianLink(ctx context.Context, studentID, guardianID uuid.UUID) (*storegen.GetStudentGuardianLinkRow, error) {
	row, err := s.q.GetStudentGuardianLink(ctx, storegen.GetStudentGuardianLinkParams{
		StudentID:  studentID,
		GuardianID: guardianID,
	})
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// DeleteStudentGuardian removes a student-guardian link.
func (s *Store) DeleteStudentGuardian(ctx context.Context, linkID uuid.UUID) error {
	return s.q.DeleteStudentGuardian(ctx, linkID)
}

// GetUserSchoolByID returns the user's membership on a school, used for RBAC checks.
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
