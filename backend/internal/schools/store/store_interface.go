package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	storegen "somotracker/internal/schools/store/gen"
)

// StoreInterface defines the methods the schools service needs from the store.
type StoreInterface interface {
	ListSchoolsByUser(ctx context.Context, userID uuid.UUID, limit, offset int32) ([]storegen.ListSchoolsByUserRow, error)
	GetUserSchoolByID(ctx context.Context, userID, schoolID uuid.UUID) (*storegen.UserSchool, error)
	GetSchoolByID(ctx context.Context, schoolID uuid.UUID) (*storegen.GetSchoolByIDRow, error)
	CreateSchool(ctx context.Context, orgID uuid.UUID, name string, countryID, educationSystemID uuid.NullUUID) (*storegen.School, error)
	UpdateSchool(ctx context.Context, schoolID uuid.UUID, name, schoolType, languageOfInstruction string) error
	DeleteSchool(ctx context.Context, schoolID uuid.UUID) error
	GetSchoolGradingScale(ctx context.Context, schoolID uuid.UUID) (*storegen.SchoolGradingScale, error)
	ListSchoolGradingBands(ctx context.Context, schoolID uuid.UUID) ([]storegen.SchoolGradingBand, error)
	GetSchoolGradingBandByID(ctx context.Context, id, schoolID uuid.UUID) (*storegen.SchoolGradingBand, error)
	UpsertSchoolGradingScale(ctx context.Context, schoolID, educationSystemID uuid.UUID, name string, isDefault, isActive bool) (*storegen.SchoolGradingScale, error)
	UpsertSchoolGradingBand(ctx context.Context, scaleID uuid.UUID, grade, scaleType string, rubricLevel sql.NullString, minScore, maxScore string, sortOrder int32) (*storegen.SchoolGradingBand, error)
	UpdateSchoolGradingBand(ctx context.Context, id, grade, scaleType string, rubricLevel sql.NullString, minScore, maxScore string, sortOrder int32, schoolID uuid.UUID) error
	ListSchoolSubjects(ctx context.Context, schoolID uuid.UUID, limit, offset int32) ([]storegen.SchoolSubject, error)
	ListSchoolSubjectsWithLevel(ctx context.Context, schoolID uuid.UUID, educationLevelID uuid.NullUUID, limit, offset int32, search string, isCompulsory, isActive string, sortBy, sortOrder string) ([]storegen.ListSchoolSubjectsWithLevelRow, error)
	GetSchoolSubjectByID(ctx context.Context, id, schoolID uuid.UUID) (*storegen.SchoolSubject, error)
	UpsertSchoolSubject(ctx context.Context, schoolID, educationLevelID uuid.UUID, code, name string, isCompulsory, isActive bool) (*storegen.SchoolSubject, error)
	UpdateSchoolSubjectFlags(ctx context.Context, id, schoolID uuid.UUID, isCompulsory, isActive bool) error
	UpsertGradeYear(ctx context.Context, schoolID, educationLevelID uuid.UUID, gradeName string, gradeNumber int32, isActive bool) (uuid.UUID, error)
	UpsertStream(ctx context.Context, schoolID uuid.UUID, name string, sortOrder int32, isActive bool) (*storegen.Stream, error)
	UpsertClass(ctx context.Context, schoolID, gradeYearID, streamID uuid.UUID, className string, isActive bool) (*storegen.Class, error)

	// School seeding outbox
	CreateSchoolSeedingOutbox(ctx context.Context, schoolID uuid.UUID, educationSystemID uuid.NullUUID) (*storegen.SchoolSeedingOutbox, error)
	ClaimNextPendingSchoolSeedingOutbox(ctx context.Context) (*storegen.SchoolSeedingOutbox, error)
	MarkSchoolSeedingOutboxSent(ctx context.Context, id uuid.UUID) error
	MarkSchoolSeedingOutboxFailed(ctx context.Context, id uuid.UUID, status string, attempts int32, nextAttemptAt time.Time) error

	// Transaction support
	WithTx(tx *sql.Tx) StoreInterface
	BeginTx(ctx context.Context) (*sql.Tx, error)
}

// Compile-time check that *Store satisfies StoreInterface.
var _ StoreInterface = (*Store)(nil)
