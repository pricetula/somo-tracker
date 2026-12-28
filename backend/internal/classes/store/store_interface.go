package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	storegen "somotracker/internal/classes/store/gen"
)

// StoreInterface defines the methods the classes service needs from the store.
type StoreInterface interface {
	ListGradeYears(ctx context.Context, schoolID uuid.UUID, limit, offset int32) ([]storegen.GradeYear, error)
	GetGradeYearByID(ctx context.Context, gradeYearID, schoolID uuid.UUID) (*storegen.GradeYear, error)
	CreateGradeYear(ctx context.Context, schoolID, educationLevelID uuid.UUID, gradeName string, gradeNumber int32) (*storegen.GradeYear, error)
	UpdateGradeYear(ctx context.Context, gradeYearID, schoolID uuid.UUID, educationLevelID uuid.UUID, gradeName string, gradeNumber int32, isActive bool) error

	ListStreams(ctx context.Context, schoolID uuid.UUID, limit, offset int32) ([]storegen.Stream, error)
	GetStreamByID(ctx context.Context, streamID, schoolID uuid.UUID) (*storegen.Stream, error)
	CreateStream(ctx context.Context, schoolID uuid.UUID, name string, sortOrder int32) (*storegen.Stream, error)
	UpdateStream(ctx context.Context, streamID, schoolID uuid.UUID, name string, sortOrder int32, isActive bool) error

	ListClasses(ctx context.Context, schoolID uuid.UUID, limit, offset int32, search, sortBy, sortOrder, isActive string) ([]storegen.Class, error)
	ListClassesCursor(ctx context.Context, schoolID uuid.UUID, limit int32, search, isActive string, cursorCreatedAt time.Time, cursorID uuid.UUID) ([]storegen.Class, error)
	GetClassByID(ctx context.Context, classID, schoolID uuid.UUID) (*storegen.Class, error)
	CreateClass(ctx context.Context, schoolID, gradeYearID, streamID uuid.UUID, className string) (*storegen.Class, error)
	UpdateClass(ctx context.Context, classID, schoolID uuid.UUID, gradeYearID, streamID uuid.UUID, className string, isActive bool) error

	GetUserSchoolByID(ctx context.Context, userID, schoolID uuid.UUID) (*storegen.UserSchool, error)

	// Transaction support
	WithTx(tx *sql.Tx) StoreInterface
	BeginTx(ctx context.Context) (*sql.Tx, error)
}

// Compile-time check that *Store satisfies StoreInterface.
var _ StoreInterface = (*Store)(nil)
