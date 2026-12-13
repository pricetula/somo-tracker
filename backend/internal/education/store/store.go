package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	storegen "somotracker/internal/auth/store/gen"
)

// Store wraps sqlc-generated queries for the education domain.
type Store struct {
	q *storegen.Queries
}

// New creates an education store.
func New(q *storegen.Queries) *Store {
	return &Store{q: q}
}

// ListCountries returns a page of countries ordered by name.
func (s *Store) ListCountries(ctx context.Context, limit, offset int32) ([]storegen.Country, error) {
	return s.q.ListCountries(ctx, storegen.ListCountriesParams{
		Limit:  limit,
		Offset: offset,
	})
}

// GetCountry returns a single country by ID.
func (s *Store) GetCountry(ctx context.Context, id uuid.UUID) (storegen.Country, error) {
	return s.q.GetCountry(ctx, id)
}

// ListEducationSystems returns a page of education systems with country info.
func (s *Store) ListEducationSystems(ctx context.Context, limit, offset int32) ([]storegen.ListEducationSystemsRow, error) {
	return s.q.ListEducationSystems(ctx, storegen.ListEducationSystemsParams{
		Limit:  limit,
		Offset: offset,
	})
}

// GetEducationSystem returns a single education system with country info.
func (s *Store) GetEducationSystem(ctx context.Context, id uuid.UUID) (storegen.GetEducationSystemRow, error) {
	return s.q.GetEducationSystem(ctx, id)
}

// ListEducationSystemLevels returns all levels for an education system.
func (s *Store) ListEducationSystemLevels(ctx context.Context, educationSystemID uuid.UUID) ([]storegen.ListEducationSystemLevelsRow, error) {
	return s.q.ListEducationSystemLevels(ctx, educationSystemID)
}

// ListEducationSystemGradingBands returns all grading bands for an education system.
func (s *Store) ListEducationSystemGradingBands(ctx context.Context, educationSystemID uuid.UUID) ([]storegen.ListEducationSystemGradingBandsRow, error) {
	return s.q.ListEducationSystemGradingBands(ctx, educationSystemID)
}

// ListEducationSystemSubjects returns all subjects for an education system.
func (s *Store) ListEducationSystemSubjects(ctx context.Context, educationSystemID uuid.UUID) ([]storegen.ListEducationSystemSubjectsRow, error) {
	return s.q.ListEducationSystemSubjects(ctx, educationSystemID)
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

// CreateAcademicYear creates a new academic year for a school.
func (s *Store) CreateAcademicYear(ctx context.Context, schoolID uuid.UUID, yearLabel string, startDate, endDate time.Time, isActive bool) (*storegen.CreateAcademicYearRow, error) {
	year, err := s.q.CreateAcademicYear(ctx, storegen.CreateAcademicYearParams{
		SchoolID:  schoolID,
		YearLabel: yearLabel,
		StartDate: startDate,
		EndDate:   endDate,
		IsActive:  isActive,
	})
	if err != nil {
		return nil, err
	}
	return &year, nil
}

// ListAcademicYearsPage returns a page of academic years for a school.
func (s *Store) ListAcademicYearsPage(ctx context.Context, schoolID uuid.UUID, limit, offset int32) ([]storegen.ListAcademicYearsPageRow, error) {
	return s.q.ListAcademicYearsPage(ctx, storegen.ListAcademicYearsPageParams{
		SchoolID: schoolID,
		Limit:    limit,
		Offset:   offset,
	})
}

// UpdateAcademicYear updates an academic year, scoped to the given school.
func (s *Store) UpdateAcademicYear(ctx context.Context, yearID, schoolID uuid.UUID, yearLabel string, startDate, endDate time.Time, isActive bool) error {
	// Verify the academic year exists before updating, so we can return
	// sql.ErrNoRows for a non-existent year (the generated UpdateAcademicYear
	// query uses Exec and does not report rows affected).
	if _, err := s.q.GetAcademicYearByID(ctx, yearID); err != nil {
		return err
	}
	return s.q.UpdateAcademicYear(ctx, storegen.UpdateAcademicYearParams{
		ID:        yearID,
		SchoolID:  schoolID,
		YearLabel: yearLabel,
		StartDate: startDate,
		EndDate:   endDate,
		IsActive:  isActive,
	})
}

// GetAcademicYearByID returns an academic year by ID, used for ownership checks.
func (s *Store) GetAcademicYearByID(ctx context.Context, yearID uuid.UUID) (*storegen.GetAcademicYearByIDRow, error) {
	year, err := s.q.GetAcademicYearByID(ctx, yearID)
	if err != nil {
		return nil, err
	}
	return &year, nil
}

// CreateAcademicTerm creates a new academic term for a school.
func (s *Store) CreateAcademicTerm(ctx context.Context, schoolID, academicYearID uuid.UUID, termName string, startDate, endDate time.Time, sortOrder int32) (*storegen.AcademicTerm, error) {
	term, err := s.q.CreateAcademicTerm(ctx, storegen.CreateAcademicTermParams{
		SchoolID:       schoolID,
		AcademicYearID: academicYearID,
		TermName:       termName,
		StartDate:      startDate,
		EndDate:        endDate,
		SortOrder:      sortOrder,
	})
	if err != nil {
		return nil, err
	}
	return &term, nil
}

// ListAcademicTerms returns a page of academic terms for a school and year.
func (s *Store) ListAcademicTerms(ctx context.Context, schoolID, academicYearID uuid.UUID, limit, offset int32) ([]storegen.AcademicTerm, error) {
	return s.q.ListAcademicTerms(ctx, storegen.ListAcademicTermsParams{
		SchoolID:       schoolID,
		AcademicYearID: academicYearID,
		Limit:          limit,
		Offset:         offset,
	})
}

// UpdateAcademicTerm updates an academic term, scoped to the given school and year.
func (s *Store) UpdateAcademicTerm(ctx context.Context, termID, schoolID, academicYearID uuid.UUID, termName string, startDate, endDate time.Time, sortOrder int32) error {
	result, err := s.q.UpdateAcademicTerm(ctx, storegen.UpdateAcademicTermParams{
		ID:             termID,
		SchoolID:       schoolID,
		AcademicYearID: academicYearID,
		TermName:       termName,
		StartDate:      startDate,
		EndDate:        endDate,
		SortOrder:      sortOrder,
	})
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}
