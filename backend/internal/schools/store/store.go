package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"somotracker/internal/platform/db"
	storegen "somotracker/internal/schools/store/gen"
)

// Store wraps sqlc-generated queries for the schools domain.
type Store struct {
	q    *storegen.Queries
	pool *db.Pool
}

// New creates a schools store.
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

// CreateSchool creates a new school within an organization.
func (s *Store) CreateSchool(ctx context.Context, orgID uuid.UUID, name string, countryID, educationSystemID uuid.NullUUID) (*storegen.School, error) {
	row, err := s.q.CreateSchool(ctx, storegen.CreateSchoolParams{
		OrganizationID:    orgID,
		Name:              name,
		CountryID:         countryID,
		EducationSystemID: educationSystemID,
	})
	if err != nil {
		return nil, err
	}
	return &storegen.School{
		ID:                row.ID,
		OrganizationID:    row.OrganizationID,
		Name:              row.Name,
		CountryID:         row.CountryID,
		EducationSystemID: row.EducationSystemID,
		Status:            row.Status,
		CreatedAt:         row.CreatedAt,
		UpdatedAt:         row.UpdatedAt,
		DeletedAt:         row.DeletedAt,
	}, nil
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

// DeleteSchool soft-deletes a school by setting deleted_at.
func (s *Store) DeleteSchool(ctx context.Context, schoolID uuid.UUID) error {
	return s.q.DeleteSchool(ctx, schoolID)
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

// GetSchoolGradingBandByID returns a single grading band by ID, verifying it belongs to the school's active scale.
func (s *Store) GetSchoolGradingBandByID(ctx context.Context, id, schoolID uuid.UUID) (*storegen.SchoolGradingBand, error) {
	row, err := s.q.GetSchoolGradingBandByID(ctx, storegen.GetSchoolGradingBandByIDParams{
		ID:       id,
		SchoolID: schoolID,
	})
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// UpdateSchoolGradingBand updates a grading band by ID, verifying it belongs to the school's active scale.
func (s *Store) UpdateSchoolGradingBand(ctx context.Context, id, grade, scaleType string, rubricLevel sql.NullString, minScore, maxScore string, sortOrder int32, schoolID uuid.UUID) error {
	bandID, err := uuid.Parse(id)
	if err != nil {
		return err
	}
	return s.q.UpdateSchoolGradingBand(ctx, storegen.UpdateSchoolGradingBandParams{
		ID:           bandID,
		Grade:        grade,
		ScaleType:    scaleType,
		RubricLevel:  rubricLevel,
		MinScore:     minScore,
		MaxScore:     maxScore,
		SortOrder:    sortOrder,
		SchoolID:     schoolID,
	})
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

// UpdateSchoolSubjectFlags updates only the compulsory/active flags of a subject.
func (s *Store) UpdateSchoolSubjectFlags(ctx context.Context, id, schoolID uuid.UUID, isCompulsory, isActive bool) error {
	return s.q.UpdateSchoolSubjectFlags(ctx, storegen.UpdateSchoolSubjectFlagsParams{
		ID:           id,
		IsCompulsory: isCompulsory,
		IsActive:     isActive,
		SchoolID:     schoolID,
	})
}

// UpsertGradeYear creates or updates a grade year for a school and education level.
func (s *Store) UpsertGradeYear(ctx context.Context, schoolID, educationLevelID uuid.UUID, gradeName string, gradeNumber int32, isActive bool) (uuid.UUID, error) {
	return s.q.UpsertGradeYear(ctx, storegen.UpsertGradeYearParams{
		SchoolID:         schoolID,
		EducationLevelID: educationLevelID,
		GradeName:        gradeName,
		GradeNumber:      gradeNumber,
		IsActive:         isActive,
	})
}

// UpsertStream creates or updates a stream for a school.
func (s *Store) UpsertStream(ctx context.Context, schoolID uuid.UUID, name string, sortOrder int32, isActive bool) (*storegen.Stream, error) {
	stream, err := s.q.UpsertStream(ctx, storegen.UpsertStreamParams{
		SchoolID:  schoolID,
		Name:      name,
		SortOrder: sortOrder,
		IsActive:  isActive,
	})
	if err != nil {
		return nil, err
	}
	return &stream, nil
}

// UpsertClass creates or updates a class for a grade year and stream.
func (s *Store) UpsertClass(ctx context.Context, schoolID, gradeYearID, streamID uuid.UUID, className string, isActive bool) (*storegen.Class, error) {
	class, err := s.q.UpsertClass(ctx, storegen.UpsertClassParams{
		SchoolID:    schoolID,
		GradeYearID: gradeYearID,
		StreamID:    streamID,
		ClassName:   className,
		IsActive:    isActive,
	})
	if err != nil {
		return nil, err
	}
	return &class, nil
}

// CreateSchoolSeedingOutbox inserts a pending seeding job for a new school.
func (s *Store) CreateSchoolSeedingOutbox(ctx context.Context, schoolID uuid.UUID, educationSystemID uuid.NullUUID) (*storegen.SchoolSeedingOutbox, error) {
	row, err := s.q.CreateSchoolSeedingOutbox(ctx, storegen.CreateSchoolSeedingOutboxParams{
		SchoolID:          schoolID,
		EducationSystemID: educationSystemID,
	})
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// ClaimNextPendingSchoolSeedingOutbox claims the next pending seeding job due for processing.
func (s *Store) ClaimNextPendingSchoolSeedingOutbox(ctx context.Context) (*storegen.SchoolSeedingOutbox, error) {
	row, err := s.q.ClaimNextPendingSchoolSeedingOutbox(ctx)
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// MarkSchoolSeedingOutboxSent marks a seeding job as sent.
func (s *Store) MarkSchoolSeedingOutboxSent(ctx context.Context, id uuid.UUID) error {
	return s.q.MarkSchoolSeedingOutboxSent(ctx, id)
}

// MarkSchoolSeedingOutboxFailed marks a seeding job as failed (or pending with backoff).
func (s *Store) MarkSchoolSeedingOutboxFailed(ctx context.Context, id uuid.UUID, status string, attempts int32, nextAttemptAt time.Time) error {
	return s.q.MarkSchoolSeedingOutboxFailed(ctx, storegen.MarkSchoolSeedingOutboxFailedParams{
		ID:             id,
		Status:         status,
		Attempts:       attempts,
		NextAttemptAt:  nextAttemptAt,
	})
}

// ListSchoolSubjectsWithLevel returns a page of subjects for a school with
// education level info, supporting search, is_compulsory, is_active filters
// and dynamic sorting.
func (s *Store) ListSchoolSubjectsWithLevel(ctx context.Context, schoolID uuid.UUID, educationLevelID uuid.NullUUID, limit, offset int32, search string, isCompulsory, isActive string, sortBy, sortOrder string) ([]storegen.ListSchoolSubjectsWithLevelRow, error) {
	var levelID uuid.UUID
	if educationLevelID.Valid {
		levelID = educationLevelID.UUID
	}
	return s.q.ListSchoolSubjectsWithLevel(ctx, storegen.ListSchoolSubjectsWithLevelParams{
		SchoolID: schoolID,
		Column2:  levelID,
		Column3:  search,
		Column4:  isCompulsory,
		Column5:  isActive,
		Column6:  sortBy,
		Column7:  sortOrder,
		Limit:    limit,
		Offset:   offset,
	})
}

// GetSchoolSubjectByID returns a single school subject by ID.
func (s *Store) GetSchoolSubjectByID(ctx context.Context, id, schoolID uuid.UUID) (*storegen.SchoolSubject, error) {
	subject, err := s.q.GetSchoolSubjectByID(ctx, storegen.GetSchoolSubjectByIDParams{
		ID:       id,
		SchoolID: schoolID,
	})
	if err != nil {
		return nil, err
	}
	return &subject, nil
}
