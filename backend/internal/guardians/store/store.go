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
// search and sort parameters.
func (s *Store) ListGuardians(ctx context.Context, schoolID uuid.UUID, limit, offset int32, search, sortBy, sortOrder string) ([]storegen.Guardian, error) {
	return s.q.ListGuardians(ctx, storegen.ListGuardiansParams{
		SchoolID: schoolID,
		Column2:  search,
		Column3:  sortBy,
		Column4:  sortOrder,
		Limit:    limit,
		Offset:   offset,
	})
}

// ListGuardiansCursor returns a page of active guardians using keyset
// pagination. Only supports the default sort (created_at DESC, id DESC).
func (s *Store) ListGuardiansCursor(ctx context.Context, schoolID uuid.UUID, limit int32, search string, cursorCreatedAt time.Time, cursorID uuid.UUID) ([]storegen.Guardian, error) {
	return s.q.ListGuardiansCursor(ctx, storegen.ListGuardiansCursorParams{
		SchoolID:   schoolID,
		Column2:    search,
		Column3:    cursorCreatedAt,
		Column4:    cursorID,
		Limit:      limit,
	})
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
