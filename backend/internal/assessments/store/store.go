package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"somotracker/internal/platform/db"
	storegen "somotracker/internal/assessments/store/gen"
)

// Store wraps sqlc-generated queries for the assessments domain.
type Store struct {
	q    *storegen.Queries
	pool *db.Pool
}

// New creates an assessments store.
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

// ListAssessmentTypes returns all assessment types.
func (s *Store) ListAssessmentTypes(ctx context.Context) ([]storegen.AssessmentType, error) {
	return s.q.ListAssessmentTypes(ctx)
}

// GetAssessmentTypeByID returns a single assessment type by ID.
func (s *Store) GetAssessmentTypeByID(ctx context.Context, id uuid.UUID) (*storegen.AssessmentType, error) {
	row, err := s.q.GetAssessmentTypeByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// ListAssessments returns a page of assessments for a school with optional filters.
func (s *Store) ListAssessments(ctx context.Context, schoolID uuid.UUID, classID, subjectID, assessmentTypeID, academicTermID *uuid.UUID, limit, offset int32) ([]storegen.Assessment, error) {
	return s.q.ListAssessments(ctx, storegen.ListAssessmentsParams{
		SchoolID:         schoolID,
		Column2:          uuidPtr(classID),
		Column3:          uuidPtr(subjectID),
		Column4:          uuidPtr(assessmentTypeID),
		Column5:          uuidPtr(academicTermID),
		Limit:            limit,
		Offset:           offset,
	})
}

// GetAssessmentByID returns a single assessment by ID within a school.
func (s *Store) GetAssessmentByID(ctx context.Context, id, schoolID uuid.UUID) (*storegen.Assessment, error) {
	row, err := s.q.GetAssessmentByID(ctx, storegen.GetAssessmentByIDParams{
		ID:       id,
		SchoolID: schoolID,
	})
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// CreateAssessment creates a new assessment within a school.
func (s *Store) CreateAssessment(ctx context.Context, schoolID, classID, subjectID, assessmentTypeID, academicTermID, createdByTeacherID uuid.UUID, title string, maxScore string, dateAssessed time.Time) (*storegen.Assessment, error) {
	row, err := s.q.CreateAssessment(ctx, storegen.CreateAssessmentParams{
		SchoolID:           schoolID,
		ClassID:            classID,
		SubjectID:          subjectID,
		AssessmentTypeID:   assessmentTypeID,
		AcademicTermID:     academicTermID,
		Title:              title,
		MaxScore:           maxScore,
		DateAssessed:       dateAssessed,
		CreatedByTeacherID: createdByTeacherID,
	})
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// UpdateAssessment updates an assessment's title, max_score, and date_assessed.
func (s *Store) UpdateAssessment(ctx context.Context, id, schoolID uuid.UUID, title, maxScore string, dateAssessed time.Time) error {
	return s.q.UpdateAssessment(ctx, storegen.UpdateAssessmentParams{
		ID:          id,
		Title:       title,
		MaxScore:    maxScore,
		DateAssessed: dateAssessed,
		SchoolID:    schoolID,
	})
}

// DeleteAssessment deletes an assessment within a school.
func (s *Store) DeleteAssessment(ctx context.Context, id, schoolID uuid.UUID) error {
	return s.q.DeleteAssessment(ctx, storegen.DeleteAssessmentParams{
		ID:       id,
		SchoolID: schoolID,
	})
}

// HasAssessmentResults checks if any results exist for an assessment.
func (s *Store) HasAssessmentResults(ctx context.Context, assessmentID, schoolID uuid.UUID) (bool, error) {
	return s.q.HasAssessmentResults(ctx, storegen.HasAssessmentResultsParams{
		AssessmentID: assessmentID,
		SchoolID:     schoolID,
	})
}

// ListAssessmentResults returns a page of assessment results for a school with optional filters.
func (s *Store) ListAssessmentResults(ctx context.Context, schoolID uuid.UUID, assessmentID, studentID *uuid.UUID, limit, offset int32) ([]storegen.AssessmentResult, error) {
	return s.q.ListAssessmentResults(ctx, storegen.ListAssessmentResultsParams{
		SchoolID:  schoolID,
		Column2:   uuidPtr(assessmentID),
		Column3:   uuidPtr(studentID),
		Limit:     limit,
		Offset:    offset,
	})
}

// GetAssessmentResultByID returns a single assessment result by ID within a school.
func (s *Store) GetAssessmentResultByID(ctx context.Context, id, schoolID uuid.UUID) (*storegen.AssessmentResult, error) {
	row, err := s.q.GetAssessmentResultByID(ctx, storegen.GetAssessmentResultByIDParams{
		ID:       id,
		SchoolID: schoolID,
	})
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// UpsertAssessmentResult inserts or updates an assessment result.
// Uses ON CONFLICT (assessment_id, student_id) to enforce one result per student per assessment.
func (s *Store) UpsertAssessmentResult(ctx context.Context, schoolID, assessmentID, studentID, enteredByTeacherID uuid.UUID, score string, grade sql.NullString) (*storegen.AssessmentResult, error) {
	row, err := s.q.UpsertAssessmentResult(ctx, storegen.UpsertAssessmentResultParams{
		SchoolID:           schoolID,
		AssessmentID:       assessmentID,
		StudentID:          studentID,
		Score:              score,
		Grade:              grade,
		EnteredByTeacherID: enteredByTeacherID,
	})
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// GetActiveGradingScale returns the school's active grading scale.
func (s *Store) GetActiveGradingScale(ctx context.Context, schoolID uuid.UUID) (*storegen.SchoolGradingScale, error) {
	row, err := s.q.GetActiveGradingScale(ctx, schoolID)
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// GetGradingBands returns the active grading bands for a school.
func (s *Store) GetGradingBands(ctx context.Context, schoolID uuid.UUID) ([]storegen.SchoolGradingBand, error) {
	return s.q.GetGradingBands(ctx, schoolID)
}

// CheckTeacherQualified checks if a teacher is qualified to teach a subject at a class's level.
func (s *Store) CheckTeacherQualified(ctx context.Context, teacherID, subjectID, classID uuid.UUID) (bool, error) {
	return s.q.CheckTeacherQualified(ctx, storegen.CheckTeacherQualifiedParams{
		TeacherID: teacherID,
		SubjectID: subjectID,
		ID:        classID,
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

// uuidPtr returns a pointer to the UUID if non-nil, otherwise returns nil UUID.
// sqlc generates Column2/Column3 params that use NULL for optional filtering.
func uuidPtr(u *uuid.UUID) uuid.UUID {
	if u != nil {
		return *u
	}
	return uuid.Nil
}
