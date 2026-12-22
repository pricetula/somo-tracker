package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	storegen "somotracker/internal/assessments/store/gen"
)

// StoreInterface defines the methods the assessments service needs from the store.
type StoreInterface interface {
	// Assessment types
	ListAssessmentTypes(ctx context.Context) ([]storegen.AssessmentType, error)
	GetAssessmentTypeByID(ctx context.Context, id uuid.UUID) (*storegen.AssessmentType, error)

	// Assessments
	ListAssessments(ctx context.Context, schoolID uuid.UUID, classID, subjectID, assessmentTypeID, academicTermID *uuid.UUID, limit, offset int32) ([]storegen.Assessment, error)
	GetAssessmentByID(ctx context.Context, id, schoolID uuid.UUID) (*storegen.Assessment, error)
	CreateAssessment(ctx context.Context, schoolID, classID, subjectID, assessmentTypeID, academicTermID, createdByTeacherID uuid.UUID, title string, maxScore string, dateAssessed time.Time) (*storegen.Assessment, error)
	UpdateAssessment(ctx context.Context, id, schoolID uuid.UUID, title, maxScore string, dateAssessed time.Time) error
	DeleteAssessment(ctx context.Context, id, schoolID uuid.UUID) error
	HasAssessmentResults(ctx context.Context, assessmentID, schoolID uuid.UUID) (bool, error)

	// Assessment results
	ListAssessmentResults(ctx context.Context, schoolID uuid.UUID, assessmentID, studentID *uuid.UUID, limit, offset int32) ([]storegen.AssessmentResult, error)
	GetAssessmentResultByID(ctx context.Context, id, schoolID uuid.UUID) (*storegen.AssessmentResult, error)
	UpsertAssessmentResult(ctx context.Context, schoolID, assessmentID, studentID, enteredByTeacherID uuid.UUID, score string, grade sql.NullString) (*storegen.AssessmentResult, error)

	// Grading
	GetActiveGradingScale(ctx context.Context, schoolID uuid.UUID) (*storegen.SchoolGradingScale, error)
	GetGradingBands(ctx context.Context, schoolID uuid.UUID) ([]storegen.SchoolGradingBand, error)

	// Teacher qualification
	CheckTeacherQualified(ctx context.Context, teacherID, subjectID, classID uuid.UUID) (bool, error)

	// GetUserSchoolByID returns the user's membership on a school, used for RBAC checks.
	GetUserSchoolByID(ctx context.Context, userID, schoolID uuid.UUID) (*storegen.UserSchool, error)

	// Transaction support
	WithTx(tx *sql.Tx) StoreInterface
	BeginTx(ctx context.Context) (*sql.Tx, error)
}

// Compile-time check that *Store satisfies StoreInterface.
var _ StoreInterface = (*Store)(nil)
