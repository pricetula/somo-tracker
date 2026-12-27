package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	storegen "somotracker/internal/students/store/gen"
)

// StoreInterface defines the methods the students service needs from the store.
type StoreInterface interface {
	ListStudents(ctx context.Context, schoolID uuid.UUID, limit, offset int32, search, statuses, sortBy, sortOrder string) ([]storegen.Student, error)
	ListStudentsCursor(ctx context.Context, schoolID uuid.UUID, limit int32, search, statuses string, cursorCreatedAt time.Time, cursorID uuid.UUID) ([]storegen.Student, error)
	GetStudentByID(ctx context.Context, studentID, schoolID uuid.UUID) (*storegen.Student, error)
	GetStudentByAdmissionNumber(ctx context.Context, schoolID uuid.UUID, admissionNumber string) (uuid.UUID, error)
	CreateStudent(ctx context.Context, schoolID uuid.UUID, admissionNumber, fullName string, dateOfBirth sql.NullTime) (*storegen.Student, error)
	UpdateStudent(ctx context.Context, studentID, schoolID uuid.UUID, fullName string, dateOfBirth sql.NullTime) error
	SoftDeleteStudent(ctx context.Context, studentID, schoolID uuid.UUID) error
	GetActiveEnrollment(ctx context.Context, studentID, academicYearID uuid.UUID) (*storegen.GetActiveEnrollmentRow, error)
	CreateEnrollment(ctx context.Context, schoolID, studentID, classID, academicYearID uuid.UUID) (*storegen.Enrollment, error)
	WithdrawEnrollment(ctx context.Context, studentID, academicYearID uuid.UUID) error
	WithdrawAllEnrollmentsForStudent(ctx context.Context, studentID uuid.UUID) error
	GetClassByID(ctx context.Context, classID, schoolID uuid.UUID) (*storegen.GetClassByIDRow, error)
	GetAcademicYearByID(ctx context.Context, academicYearID, schoolID uuid.UUID) (*storegen.GetAcademicYearByIDRow, error)
	GetUserSchoolByID(ctx context.Context, userID, schoolID uuid.UUID) (*storegen.UserSchool, error)

	// Transaction support
	WithTx(tx *sql.Tx) StoreInterface
	BeginTx(ctx context.Context) (*sql.Tx, error)
}

// Compile-time check that *Store satisfies StoreInterface.
var _ StoreInterface = (*Store)(nil)
