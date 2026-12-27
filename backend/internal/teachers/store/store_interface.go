package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	storegen "somotracker/internal/teachers/store/gen"
)

// StoreInterface defines the methods the teachers service needs from the store.
type StoreInterface interface {
	ListTeachers(ctx context.Context, schoolID uuid.UUID, limit, offset int32, search, sortBy, sortOrder string) ([]storegen.Teacher, error)
	ListTeachersCursor(ctx context.Context, schoolID uuid.UUID, limit int32, search string, cursorCreatedAt time.Time, cursorID uuid.UUID) ([]storegen.Teacher, error)
	GetTeacherByID(ctx context.Context, teacherID, schoolID uuid.UUID) (*storegen.Teacher, error)
	GetTeacherByEmployeeNumber(ctx context.Context, schoolID uuid.UUID, employeeNumber string) (uuid.UUID, error)
	CreateTeacher(ctx context.Context, schoolID uuid.UUID, employeeNumber, fullName string) (*storegen.Teacher, error)
	UpdateTeacher(ctx context.Context, teacherID, schoolID uuid.UUID, employeeNumber, fullName string) error
	SoftDeleteTeacher(ctx context.Context, teacherID, schoolID uuid.UUID) error
	GetUserSchoolByID(ctx context.Context, userID, schoolID uuid.UUID) (*storegen.UserSchool, error)

	// Transaction support
	WithTx(tx *sql.Tx) StoreInterface
	BeginTx(ctx context.Context) (*sql.Tx, error)
}

// Compile-time check that *Store satisfies StoreInterface.
var _ StoreInterface = (*Store)(nil)
