package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	storegen "somotracker/internal/auth/store/gen"
)

// StoreInterface defines the methods the education service needs from the store.
// *Store satisfies this interface automatically.
type StoreInterface interface {
	ListCountries(ctx context.Context, limit, offset int32) ([]storegen.Country, error)
	GetCountry(ctx context.Context, id uuid.UUID) (storegen.Country, error)
	ListEducationSystems(ctx context.Context, limit, offset int32) ([]storegen.ListEducationSystemsRow, error)
	GetEducationSystem(ctx context.Context, id uuid.UUID) (storegen.GetEducationSystemRow, error)
	ListEducationSystemLevels(ctx context.Context, educationSystemID uuid.UUID) ([]storegen.ListEducationSystemLevelsRow, error)
	ListEducationSystemGradingBands(ctx context.Context, educationSystemID uuid.UUID) ([]storegen.ListEducationSystemGradingBandsRow, error)
	ListEducationSystemSubjects(ctx context.Context, educationSystemID uuid.UUID) ([]storegen.ListEducationSystemSubjectsRow, error)

	// School configuration
	ListSchoolsByUser(ctx context.Context, userID uuid.UUID, limit, offset int32) ([]storegen.ListSchoolsByUserRow, error)
	GetUserSchoolByID(ctx context.Context, userID, schoolID uuid.UUID) (*storegen.UserSchool, error)
	GetSchoolByID(ctx context.Context, schoolID uuid.UUID) (*storegen.GetSchoolByIDRow, error)
	UpdateSchool(ctx context.Context, schoolID uuid.UUID, name, schoolType, languageOfInstruction string) error
	GetSchoolGradingScale(ctx context.Context, schoolID uuid.UUID) (*storegen.SchoolGradingScale, error)
	ListSchoolGradingBands(ctx context.Context, schoolID uuid.UUID) ([]storegen.SchoolGradingBand, error)
	UpsertSchoolGradingScale(ctx context.Context, schoolID, educationSystemID uuid.UUID, name string, isDefault, isActive bool) (*storegen.SchoolGradingScale, error)
	UpsertSchoolGradingBand(ctx context.Context, scaleID uuid.UUID, grade, scaleType string, rubricLevel sql.NullString, minScore, maxScore string, sortOrder int32) (*storegen.SchoolGradingBand, error)
	ListSchoolSubjects(ctx context.Context, schoolID uuid.UUID, limit, offset int32) ([]storegen.SchoolSubject, error)
	UpsertSchoolSubject(ctx context.Context, schoolID, educationLevelID uuid.UUID, code, name string, isCompulsory, isActive bool) (*storegen.SchoolSubject, error)
	CreateAcademicYear(ctx context.Context, schoolID uuid.UUID, yearLabel string, startDate, endDate time.Time, isActive bool) (*storegen.CreateAcademicYearRow, error)
	ListAcademicYearsPage(ctx context.Context, schoolID uuid.UUID, limit, offset int32) ([]storegen.ListAcademicYearsPageRow, error)
	GetAcademicYearByID(ctx context.Context, yearID uuid.UUID) (*storegen.GetAcademicYearByIDRow, error)
	UpdateAcademicYear(ctx context.Context, yearID, schoolID uuid.UUID, yearLabel string, startDate, endDate time.Time, isActive bool) error
	CreateAcademicTerm(ctx context.Context, schoolID, academicYearID uuid.UUID, termName string, startDate, endDate time.Time, sortOrder int32) (*storegen.AcademicTerm, error)
	ListAcademicTerms(ctx context.Context, schoolID, academicYearID uuid.UUID, limit, offset int32) ([]storegen.AcademicTerm, error)
	UpdateAcademicTerm(ctx context.Context, termID, schoolID, academicYearID uuid.UUID, termName string, startDate, endDate time.Time, sortOrder int32) error
}
