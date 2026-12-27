package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"somotracker/internal/platform/db"
	storegen "somotracker/internal/teachers/store/gen"
)

// Store wraps sqlc-generated queries for the teachers domain.
type Store struct {
	q    *storegen.Queries
	pool *db.Pool
}

// New creates a teachers store.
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

// ListTeachers returns a page of active teachers for a school, with optional
// search and sort parameters.
func (s *Store) ListTeachers(ctx context.Context, schoolID uuid.UUID, limit, offset int32, search, sortBy, sortOrder string) ([]storegen.Teacher, error) {
	return s.q.ListTeachers(ctx, storegen.ListTeachersParams{
		SchoolID: schoolID,
		Column2:  search,
		Column3:  sortBy,
		Column4:  sortOrder,
		Limit:    limit,
		Offset:   offset,
	})
}

// ListTeachersCursor returns a page of active teachers using keyset
// pagination. Only supports the default sort (created_at DESC, id DESC).
func (s *Store) ListTeachersCursor(ctx context.Context, schoolID uuid.UUID, limit int32, search string, cursorCreatedAt time.Time, cursorID uuid.UUID) ([]storegen.Teacher, error) {
	return s.q.ListTeachersCursor(ctx, storegen.ListTeachersCursorParams{
		SchoolID:   schoolID,
		Column2:    search,
		Column3:    cursorCreatedAt,
		Column4:    cursorID,
		Limit:      limit,
	})
}

// GetTeacherByID returns a single teacher by ID within a school.
func (s *Store) GetTeacherByID(ctx context.Context, teacherID, schoolID uuid.UUID) (*storegen.Teacher, error) {
	row, err := s.q.GetTeacherByID(ctx, storegen.GetTeacherByIDParams{
		ID:       teacherID,
		SchoolID: schoolID,
	})
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// GetTeacherByEmployeeNumber checks if an employee number already exists for a school.
// Returns uuid.Nil and sql.ErrNoRows if not found.
func (s *Store) GetTeacherByEmployeeNumber(ctx context.Context, schoolID uuid.UUID, employeeNumber string) (uuid.UUID, error) {
	return s.q.GetTeacherByEmployeeNumber(ctx, storegen.GetTeacherByEmployeeNumberParams{
		SchoolID:       schoolID,
		EmployeeNumber: employeeNumber,
	})
}

// CreateTeacher creates a new teacher within a school.
func (s *Store) CreateTeacher(ctx context.Context, schoolID uuid.UUID, employeeNumber, fullName string) (*storegen.Teacher, error) {
	row, err := s.q.CreateTeacher(ctx, storegen.CreateTeacherParams{
		SchoolID:       schoolID,
		EmployeeNumber: employeeNumber,
		FullName:       fullName,
	})
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// UpdateTeacher updates a teacher's employee number and full name.
func (s *Store) UpdateTeacher(ctx context.Context, teacherID, schoolID uuid.UUID, employeeNumber, fullName string) error {
	return s.q.UpdateTeacher(ctx, storegen.UpdateTeacherParams{
		ID:             teacherID,
		SchoolID:       schoolID,
		EmployeeNumber: employeeNumber,
		FullName:       fullName,
	})
}

// SoftDeleteTeacher soft-deletes a teacher by setting deleted_at.
func (s *Store) SoftDeleteTeacher(ctx context.Context, teacherID, schoolID uuid.UUID) error {
	return s.q.SoftDeleteTeacher(ctx, storegen.SoftDeleteTeacherParams{
		ID:       teacherID,
		SchoolID: schoolID,
	})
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
