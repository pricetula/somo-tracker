package store

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	storegen "somotracker/internal/schools/store/gen"
)

// Store wraps sqlc-generated queries for the schools domain.
type Store struct {
	q *storegen.Queries
}

// New creates a schools store.
func New(q *storegen.Queries) *Store {
	return &Store{q: q}
}

// ListSchoolsByUser returns a page of active schools for a user.
func (s *Store) ListSchoolsByUser(ctx context.Context, userID uuid.UUID, limit, offset int32) ([]storegen.ListSchoolsByUserRow, error) {
	return s.q.ListSchoolsByUser(ctx, storegen.ListSchoolsByUserParams{
		UserID: userID,
		Limit:  limit,
		Offset: offset,
	})
}

// GetUserSchoolByID returns the user's membership on a school, used for authorization checks.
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

// GetSchoolByID returns a single school by ID.
func (s *Store) GetSchoolByID(ctx context.Context, schoolID uuid.UUID) (*storegen.GetSchoolByIDRow, error) {
	row, err := s.q.GetSchoolByID(ctx, schoolID)
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// UpdateSchool updates basic school info.
func (s *Store) UpdateSchool(ctx context.Context, schoolID uuid.UUID, name, schoolType, languageOfInstruction string) error {
	return s.q.UpdateSchool(ctx, storegen.UpdateSchoolParams{
		ID:                    schoolID,
		Name:                  name,
		SchoolType:            sql.NullString{String: schoolType, Valid: schoolType != ""},
		LanguageOfInstruction: sql.NullString{String: languageOfInstruction, Valid: languageOfInstruction != ""},
	})
}

// GetSchoolGradingScale returns the active grading scale for a school.
func (s *Store) GetSchoolGradingScale(ctx context.Context, schoolID uuid.UUID) (*storegen.SchoolGradingScale, error) {
	scale, err := s.q.GetSchoolGradingScale(ctx, schoolID)
	if err != nil {
		return nil, err
	}
	return &scale, nil
}

// ListSchoolGradingBands returns all grading bands for a school's active scale.
func (s *Store) ListSchoolGradingBands(ctx context.Context, schoolID uuid.UUID) ([]storegen.SchoolGradingBand, error) {
	return s.q.ListSchoolGradingBands(ctx, schoolID)
}

// UpsertSchoolGradingScale creates or updates a school grading scale.
func (s *Store) UpsertSchoolGradingScale(ctx context.Context, schoolID, educationSystemID uuid.UUID, name string, isDefault, isActive bool) (*storegen.SchoolGradingScale, error) {
	scale, err := s.q.UpsertSchoolGradingScale(ctx, storegen.UpsertSchoolGradingScaleParams{
		SchoolID:          schoolID,
		EducationSystemID: educationSystemID,
		Name:              name,
		IsDefault:         isDefault,
		IsActive:          isActive,
	})
	if err != nil {
		return nil, err
	}
	return &scale, nil
}

// UpsertSchoolGradingBand creates or updates a school grading band.
func (s *Store) UpsertSchoolGradingBand(ctx context.Context, scaleID uuid.UUID, grade, scaleType string, rubricLevel sql.NullString, minScore, maxScore string, sortOrder int32) (*storegen.SchoolGradingBand, error) {
	band, err := s.q.UpsertSchoolGradingBand(ctx, storegen.UpsertSchoolGradingBandParams{
		SchoolGradingScaleID: scaleID,
		Grade:                grade,
		ScaleType:            scaleType,
		RubricLevel:          rubricLevel,
		MinScore:             minScore,
		MaxScore:             maxScore,
		SortOrder:            sortOrder,
	})
	if err != nil {
		return nil, err
	}
	return &band, nil
}

// ListSchoolSubjects returns a page of active subjects for a school.
func (s *Store) ListSchoolSubjects(ctx context.Context, schoolID uuid.UUID, limit, offset int32) ([]storegen.SchoolSubject, error) {
	return s.q.ListSchoolSubjects(ctx, storegen.ListSchoolSubjectsParams{
		SchoolID: schoolID,
		Limit:    limit,
		Offset:   offset,
	})
}

// UpsertSchoolSubject creates or updates a school subject.
func (s *Store) UpsertSchoolSubject(ctx context.Context, schoolID, educationLevelID uuid.UUID, code, name string, isCompulsory, isActive bool) (*storegen.SchoolSubject, error) {
	subject, err := s.q.UpsertSchoolSubject(ctx, storegen.UpsertSchoolSubjectParams{
		SchoolID:         schoolID,
		EducationLevelID: educationLevelID,
		Code:             code,
		Name:             name,
		IsCompulsory:     isCompulsory,
		IsActive:         isActive,
	})
	if err != nil {
		return nil, err
	}
	return &subject, nil
}
