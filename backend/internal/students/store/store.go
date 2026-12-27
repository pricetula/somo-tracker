package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"somotracker/internal/platform/db"
	storegen "somotracker/internal/students/store/gen"
)

// Store wraps sqlc-generated queries for the students domain.
type Store struct {
	q    *storegen.Queries
	pool *db.Pool
}

// New creates a students store.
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

// ListStudents returns a page of students for a school, with optional search,
// status filter, and sort parameters. Uses offset-based pagination.
func (s *Store) ListStudents(ctx context.Context, schoolID uuid.UUID, limit, offset int32, search, statuses, sortBy, sortOrder string) ([]storegen.Student, error) {
	return s.q.ListStudents(ctx, storegen.ListStudentsParams{
		SchoolID: schoolID,
		Column2:  search,
		Column3:  statuses,
		Column4:  sortBy,
		Column5:  sortOrder,
		Limit:    limit,
		Offset:   offset,
	})
}

// ListStudentsCursor returns a page of students using keyset (cursor-based)
// pagination. The cursor encodes the last seen created_at and id from the
// previous page. Only supports the default sort (created_at DESC, id DESC).
func (s *Store) ListStudentsCursor(ctx context.Context, schoolID uuid.UUID, limit int32, search, statuses string, cursorCreatedAt time.Time, cursorID uuid.UUID) ([]storegen.Student, error) {
	return s.q.ListStudentsCursor(ctx, storegen.ListStudentsCursorParams{
		SchoolID:   schoolID,
		Column2:    search,
		Column3:    statuses,
		Column4:    cursorCreatedAt,
		Column5:    cursorID,
		Limit:      limit,
	})
}

// GetStudentByID returns a single student by ID within a school.
func (s *Store) GetStudentByID(ctx context.Context, studentID, schoolID uuid.UUID) (*storegen.Student, error) {
	row, err := s.q.GetStudentByID(ctx, storegen.GetStudentByIDParams{
		ID:       studentID,
		SchoolID: schoolID,
	})
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// GetStudentByAdmissionNumber checks if an admission number already exists for a school.
// Returns uuid.Nil and sql.ErrNoRows if not found.
func (s *Store) GetStudentByAdmissionNumber(ctx context.Context, schoolID uuid.UUID, admissionNumber string) (uuid.UUID, error) {
	return s.q.GetStudentByAdmissionNumber(ctx, storegen.GetStudentByAdmissionNumberParams{
		SchoolID:        schoolID,
		AdmissionNumber: admissionNumber,
	})
}

// CreateStudent creates a new student within a school.
func (s *Store) CreateStudent(ctx context.Context, schoolID uuid.UUID, admissionNumber, fullName string, dateOfBirth sql.NullTime) (*storegen.Student, error) {
	row, err := s.q.CreateStudent(ctx, storegen.CreateStudentParams{
		SchoolID:        schoolID,
		AdmissionNumber: admissionNumber,
		FullName:        fullName,
		DateOfBirth:     dateOfBirth,
	})
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// UpdateStudent updates a student's name and date of birth.
func (s *Store) UpdateStudent(ctx context.Context, studentID, schoolID uuid.UUID, fullName string, dateOfBirth sql.NullTime) error {
	return s.q.UpdateStudent(ctx, storegen.UpdateStudentParams{
		ID:          studentID,
		SchoolID:    schoolID,
		FullName:    fullName,
		DateOfBirth: dateOfBirth,
	})
}

// SoftDeleteStudent soft-deletes a student by setting deleted_at.
func (s *Store) SoftDeleteStudent(ctx context.Context, studentID, schoolID uuid.UUID) error {
	return s.q.SoftDeleteStudent(ctx, storegen.SoftDeleteStudentParams{
		ID:       studentID,
		SchoolID: schoolID,
	})
}

// GetActiveEnrollment returns the active enrollment for a student in an academic year.
func (s *Store) GetActiveEnrollment(ctx context.Context, studentID, academicYearID uuid.UUID) (*storegen.GetActiveEnrollmentRow, error) {
	row, err := s.q.GetActiveEnrollment(ctx, storegen.GetActiveEnrollmentParams{
		StudentID:      studentID,
		AcademicYearID: academicYearID,
	})
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// CreateEnrollment creates a new enrollment linking a student to a class for an academic year.
func (s *Store) CreateEnrollment(ctx context.Context, schoolID, studentID, classID, academicYearID uuid.UUID) (*storegen.Enrollment, error) {
	row, err := s.q.CreateEnrollment(ctx, storegen.CreateEnrollmentParams{
		SchoolID:       schoolID,
		StudentID:      studentID,
		ClassID:        classID,
		AcademicYearID: academicYearID,
	})
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// WithdrawEnrollment marks a student's active enrollment in an academic year as withdrawn.
func (s *Store) WithdrawEnrollment(ctx context.Context, studentID, academicYearID uuid.UUID) error {
	return s.q.WithdrawEnrollment(ctx, storegen.WithdrawEnrollmentParams{
		StudentID:      studentID,
		AcademicYearID: academicYearID,
	})
}

// WithdrawAllEnrollmentsForStudent withdraws all active enrollments for a student.
func (s *Store) WithdrawAllEnrollmentsForStudent(ctx context.Context, studentID uuid.UUID) error {
	return s.q.WithdrawAllEnrollmentsForStudent(ctx, studentID)
}

// GetClassByID returns a class by ID, verifying it belongs to the given school.
func (s *Store) GetClassByID(ctx context.Context, classID, schoolID uuid.UUID) (*storegen.GetClassByIDRow, error) {
	row, err := s.q.GetClassByID(ctx, storegen.GetClassByIDParams{
		ID:       classID,
		SchoolID: schoolID,
	})
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// GetAcademicYearByID returns an academic year by ID, verifying it belongs to the given school.
func (s *Store) GetAcademicYearByID(ctx context.Context, academicYearID, schoolID uuid.UUID) (*storegen.GetAcademicYearByIDRow, error) {
	row, err := s.q.GetAcademicYearByID(ctx, storegen.GetAcademicYearByIDParams{
		ID:       academicYearID,
		SchoolID: schoolID,
	})
	if err != nil {
		return nil, err
	}
	return &row, nil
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
