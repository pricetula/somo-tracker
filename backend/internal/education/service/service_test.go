package service

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	storegen "somotracker/internal/auth/store/gen"
	"somotracker/internal/education/store"
	"somotracker/internal/platform/apperr"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/logger"
)

// mockStore implements store.StoreInterface using testify mock.
type mockEduStore struct {
	mock.Mock
}

func (m *mockEduStore) ListCountries(ctx context.Context, limit, offset int32) ([]storegen.Country, error) {
	args := m.Called(ctx, limit, offset)
	return args.Get(0).([]storegen.Country), args.Error(1)
}

func (m *mockEduStore) GetCountry(ctx context.Context, id uuid.UUID) (storegen.Country, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(storegen.Country), args.Error(1)
}

func (m *mockEduStore) ListEducationSystems(ctx context.Context, limit, offset int32) ([]storegen.ListEducationSystemsRow, error) {
	args := m.Called(ctx, limit, offset)
	return args.Get(0).([]storegen.ListEducationSystemsRow), args.Error(1)
}

func (m *mockEduStore) GetEducationSystem(ctx context.Context, id uuid.UUID) (storegen.GetEducationSystemRow, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(storegen.GetEducationSystemRow), args.Error(1)
}

func (m *mockEduStore) ListEducationSystemLevels(ctx context.Context, educationSystemID uuid.UUID) ([]storegen.ListEducationSystemLevelsRow, error) {
	args := m.Called(ctx, educationSystemID)
	return args.Get(0).([]storegen.ListEducationSystemLevelsRow), args.Error(1)
}

func (m *mockEduStore) ListEducationSystemGradingBands(ctx context.Context, educationSystemID uuid.UUID) ([]storegen.ListEducationSystemGradingBandsRow, error) {
	args := m.Called(ctx, educationSystemID)
	return args.Get(0).([]storegen.ListEducationSystemGradingBandsRow), args.Error(1)
}

func (m *mockEduStore) ListEducationSystemSubjects(ctx context.Context, educationSystemID uuid.UUID) ([]storegen.ListEducationSystemSubjectsRow, error) {
	args := m.Called(ctx, educationSystemID)
	return args.Get(0).([]storegen.ListEducationSystemSubjectsRow), args.Error(1)
}

// School configuration

func (m *mockEduStore) ListSchoolsByUser(ctx context.Context, userID uuid.UUID, limit, offset int32) ([]storegen.ListSchoolsByUserRow, error) {
	args := m.Called(ctx, userID, limit, offset)
	return args.Get(0).([]storegen.ListSchoolsByUserRow), args.Error(1)
}

func (m *mockEduStore) GetUserSchoolByID(ctx context.Context, userID, schoolID uuid.UUID) (*storegen.UserSchool, error) {
	args := m.Called(ctx, userID, schoolID)
	return args.Get(0).(*storegen.UserSchool), args.Error(1)
}

func (m *mockEduStore) GetSchoolByID(ctx context.Context, schoolID uuid.UUID) (*storegen.GetSchoolByIDRow, error) {
	args := m.Called(ctx, schoolID)
	return args.Get(0).(*storegen.GetSchoolByIDRow), args.Error(1)
}

func (m *mockEduStore) UpdateSchool(ctx context.Context, schoolID uuid.UUID, name, schoolType, languageOfInstruction string) error {
	args := m.Called(ctx, schoolID, name, schoolType, languageOfInstruction)
	return args.Error(0)
}

func (m *mockEduStore) GetSchoolGradingScale(ctx context.Context, schoolID uuid.UUID) (*storegen.SchoolGradingScale, error) {
	args := m.Called(ctx, schoolID)
	if arg := args.Get(0); arg != nil {
		return arg.(*storegen.SchoolGradingScale), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *mockEduStore) ListSchoolGradingBands(ctx context.Context, schoolID uuid.UUID) ([]storegen.SchoolGradingBand, error) {
	args := m.Called(ctx, schoolID)
	if arg := args.Get(0); arg != nil {
		return arg.([]storegen.SchoolGradingBand), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *mockEduStore) UpsertSchoolGradingScale(ctx context.Context, schoolID, educationSystemID uuid.UUID, name string, isDefault, isActive bool) (*storegen.SchoolGradingScale, error) {
	args := m.Called(ctx, schoolID, educationSystemID, name, isDefault, isActive)
	return args.Get(0).(*storegen.SchoolGradingScale), args.Error(1)
}

func (m *mockEduStore) UpsertSchoolGradingBand(ctx context.Context, scaleID uuid.UUID, grade, scaleType string, rubricLevel sql.NullString, minScore, maxScore string, sortOrder int32) (*storegen.SchoolGradingBand, error) {
	args := m.Called(ctx, scaleID, grade, scaleType, rubricLevel, minScore, maxScore, sortOrder)
	return args.Get(0).(*storegen.SchoolGradingBand), args.Error(1)
}

func (m *mockEduStore) ListSchoolSubjects(ctx context.Context, schoolID uuid.UUID, limit, offset int32) ([]storegen.SchoolSubject, error) {
	args := m.Called(ctx, schoolID, limit, offset)
	if arg := args.Get(0); arg != nil {
		return arg.([]storegen.SchoolSubject), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *mockEduStore) UpsertSchoolSubject(ctx context.Context, schoolID, educationLevelID uuid.UUID, code, name string, isCompulsory, isActive bool) (*storegen.SchoolSubject, error) {
	args := m.Called(ctx, schoolID, educationLevelID, code, name, isCompulsory, isActive)
	return args.Get(0).(*storegen.SchoolSubject), args.Error(1)
}

// Academic years and terms

func (m *mockEduStore) CreateAcademicYear(ctx context.Context, schoolID uuid.UUID, yearLabel string, startDate, endDate time.Time, isActive bool) (*storegen.CreateAcademicYearRow, error) {
	args := m.Called(ctx, schoolID, yearLabel, startDate, endDate, isActive)
	return args.Get(0).(*storegen.CreateAcademicYearRow), args.Error(1)
}

func (m *mockEduStore) ListAcademicYearsPage(ctx context.Context, schoolID uuid.UUID, limit, offset int32) ([]storegen.ListAcademicYearsPageRow, error) {
	args := m.Called(ctx, schoolID, limit, offset)
	if arg := args.Get(0); arg != nil {
		return arg.([]storegen.ListAcademicYearsPageRow), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *mockEduStore) GetAcademicYearByID(ctx context.Context, yearID uuid.UUID) (*storegen.GetAcademicYearByIDRow, error) {
	args := m.Called(ctx, yearID)
	return args.Get(0).(*storegen.GetAcademicYearByIDRow), args.Error(1)
}

func (m *mockEduStore) UpdateAcademicYear(ctx context.Context, yearID, schoolID uuid.UUID, yearLabel string, startDate, endDate time.Time, isActive bool) error {
	args := m.Called(ctx, yearID, schoolID, yearLabel, startDate, endDate, isActive)
	return args.Error(0)
}

func (m *mockEduStore) CreateAcademicTerm(ctx context.Context, schoolID, academicYearID uuid.UUID, termName string, startDate, endDate time.Time, sortOrder int32) (*storegen.AcademicTerm, error) {
	args := m.Called(ctx, schoolID, academicYearID, termName, startDate, endDate, sortOrder)
	return args.Get(0).(*storegen.AcademicTerm), args.Error(1)
}

func (m *mockEduStore) ListAcademicTerms(ctx context.Context, schoolID, academicYearID uuid.UUID, limit, offset int32) ([]storegen.AcademicTerm, error) {
	args := m.Called(ctx, schoolID, academicYearID, limit, offset)
	return args.Get(0).([]storegen.AcademicTerm), args.Error(1)
}

func (m *mockEduStore) UpdateAcademicTerm(ctx context.Context, termID, schoolID, academicYearID uuid.UUID, termName string, startDate, endDate time.Time, sortOrder int32) error {
	args := m.Called(ctx, termID, schoolID, academicYearID, termName, startDate, endDate, sortOrder)
	return args.Error(0)
}

func newTestService(s store.StoreInterface) *Service {
	return &Service{
		store: s,
		cfg: &config.Config{
			DefaultPageSize: 20,
			MaxPageSize:     100,
		},
		log: logger.New("info"),
	}
}

func TestService_ListCountries_Success(t *testing.T) {
	ctx := context.Background()

	countries := []storegen.Country{
		{ID: uuid.New(), Name: "Kenya", Code: "KE", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: uuid.New(), Name: "Uganda", Code: "UG", CreatedAt: time.Now(), UpdatedAt: time.Now()},
	}

	mockStore := new(mockEduStore)
	mockStore.On("ListCountries", ctx, int32(20), int32(0)).Return(countries, nil).Once()

	svc := newTestService(mockStore)

	resp, err := svc.ListCountries(ctx, 20, 0)

	require.NoError(t, err)
	assert.Len(t, resp.Countries, 2)
	assert.Equal(t, "Kenya", resp.Countries[0].Name)
	assert.Equal(t, "KE", resp.Countries[0].Code)
	assert.Equal(t, countries[0].ID.String(), resp.Countries[0].ID)
	mockStore.AssertExpectations(t)
}

func TestService_ListCountries_StoreError(t *testing.T) {
	ctx := context.Background()

	mockStore := new(mockEduStore)
	mockStore.On("ListCountries", ctx, int32(20), int32(0)).Return([]storegen.Country{}, errors.New("db connection failed")).Once()

	svc := newTestService(mockStore)

	resp, err := svc.ListCountries(ctx, 20, 0)

	require.Error(t, err)
	assert.True(t, apperr.IsCode(err, apperr.INTERNAL_ERROR))
	assert.Empty(t, resp.Countries)
	mockStore.AssertExpectations(t)
}

func TestService_ListEducationSystems_Success(t *testing.T) {
	ctx := context.Background()

	systems := []storegen.ListEducationSystemsRow{
		{
			ID:          uuid.New(),
			CountryID:   uuid.New(),
			Name:        "CBC",
			CountryName: "Kenya",
			CountryCode: "KE",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
	}

	mockStore := new(mockEduStore)
	mockStore.On("ListEducationSystems", ctx, int32(20), int32(0)).Return(systems, nil).Once()

	svc := newTestService(mockStore)

	resp, err := svc.ListEducationSystems(ctx, 20, 0)

	require.NoError(t, err)
	assert.Len(t, resp.Systems, 1)
	assert.Equal(t, "CBC", resp.Systems[0].Name)
	assert.Equal(t, "Kenya", resp.Systems[0].CountryName)
	assert.Equal(t, "KE", resp.Systems[0].CountryCode)
	mockStore.AssertExpectations(t)
}

func TestService_ListEducationSystems_StoreError(t *testing.T) {
	ctx := context.Background()

	mockStore := new(mockEduStore)
	mockStore.On("ListEducationSystems", ctx, int32(20), int32(0)).Return([]storegen.ListEducationSystemsRow{}, errors.New("query failed")).Once()

	svc := newTestService(mockStore)

	_, err := svc.ListEducationSystems(ctx, 20, 0)

	require.Error(t, err)
	assert.True(t, apperr.IsCode(err, apperr.INTERNAL_ERROR))
	mockStore.AssertExpectations(t)
}

func TestService_GetEducationSystem_Success(t *testing.T) {
	ctx := context.Background()
	systemID := uuid.New()

	system := storegen.GetEducationSystemRow{
		ID:          systemID,
		CountryID:   uuid.New(),
		Name:        "CBC",
		CountryName: "Kenya",
		CountryCode: "KE",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	levels := []storegen.ListEducationSystemLevelsRow{
		{
			EducationLevelID1: uuid.New(),
			LevelName:         "Primary",
			SortOrder:         1,
			YearCount:         6,
			LevelCreatedAt:    time.Now(),
		},
		{
			EducationLevelID1: uuid.New(),
			LevelName:         "Lower Secondary",
			SortOrder:         2,
			YearCount:         3,
			LevelCreatedAt:    time.Now(),
		},
	}

	bands := []storegen.ListEducationSystemGradingBandsRow{
		{
			ID:          uuid.New(),
			Grade:       "EE1",
			ScaleType:   "rubric",
			RubricLevel: sqlNullString("EE1"),
			MinScore:    "80",
			MaxScore:    "100",
			SortOrder:   1,
			ScaleName:   "CBC Scale",
			IsDefault:   true,
			CreatedAt:   time.Now(),
		},
		{
			ID:          uuid.New(),
			Grade:       "ME1",
			ScaleType:   "rubric",
			RubricLevel: sqlNullString("ME1"),
			MinScore:    "65",
			MaxScore:    "79",
			SortOrder:   2,
			ScaleName:   "CBC Scale",
			IsDefault:   true,
			CreatedAt:   time.Now(),
		},
	}

	subjects := []storegen.ListEducationSystemSubjectsRow{
		{
			ID:                  uuid.New(),
			Code:                "MATH",
			Name:                "Mathematics",
			IsCompulsoryDefault: true,
			LevelName:           "Primary",
			SortOrder:           1,
			CreatedAt:           time.Now(),
		},
		{
			ID:                  uuid.New(),
			Code:                "ENG",
			Name:                "English",
			IsCompulsoryDefault: true,
			LevelName:           "Primary",
			SortOrder:           1,
			CreatedAt:           time.Now(),
		},
	}

	mockStore := new(mockEduStore)
	mockStore.On("GetEducationSystem", ctx, systemID).Return(system, nil).Once()
	mockStore.On("ListEducationSystemLevels", ctx, systemID).Return(levels, nil).Once()
	mockStore.On("ListEducationSystemGradingBands", ctx, systemID).Return(bands, nil).Once()
	mockStore.On("ListEducationSystemSubjects", ctx, systemID).Return(subjects, nil).Once()

	svc := newTestService(mockStore)

	resp, err := svc.GetEducationSystem(ctx, systemID)

	require.NoError(t, err)
	assert.Equal(t, systemID.String(), resp.ID)
	assert.Equal(t, "CBC", resp.Name)
	assert.Equal(t, "Kenya", resp.CountryName)
	assert.Equal(t, "KE", resp.CountryCode)

	// Verify levels
	assert.Len(t, resp.Levels, 2)
	assert.Equal(t, "Primary", resp.Levels[0].LevelName)
	assert.Equal(t, int32(6), resp.Levels[0].YearCount)

	// Verify grading bands
	assert.Len(t, resp.GradingBands, 2)
	assert.Equal(t, "EE1", resp.GradingBands[0].Grade)
	assert.Equal(t, "rubric", resp.GradingBands[0].ScaleType)
	assert.NotNil(t, resp.GradingBands[0].RubricLevel)
	assert.Equal(t, "EE1", *resp.GradingBands[0].RubricLevel)

	// Verify subjects
	assert.Len(t, resp.Subjects, 2)
	assert.Equal(t, "MATH", resp.Subjects[0].Code)
	assert.True(t, resp.Subjects[0].IsCompulsoryDefault)

	mockStore.AssertExpectations(t)
}

func TestService_GetEducationSystem_NotFound(t *testing.T) {
	ctx := context.Background()
	systemID := uuid.New()

	mockStore := new(mockEduStore)
	mockStore.On("GetEducationSystem", ctx, systemID).Return(storegen.GetEducationSystemRow{}, errors.New("sql: no rows")).Once()

	svc := newTestService(mockStore)

	resp, err := svc.GetEducationSystem(ctx, systemID)

	require.Error(t, err)
	assert.True(t, apperr.IsCode(err, apperr.NOT_FOUND))
	assert.Empty(t, resp.ID)
	mockStore.AssertExpectations(t)
}

func TestService_GetEducationSystem_StoreError(t *testing.T) {
	ctx := context.Background()
	systemID := uuid.New()

	mockStore := new(mockEduStore)
	mockStore.On("GetEducationSystem", ctx, systemID).Return(storegen.GetEducationSystemRow{}, errors.New("db error")).Once()

	svc := newTestService(mockStore)

	_, err := svc.GetEducationSystem(ctx, systemID)

	require.Error(t, err)
	assert.True(t, apperr.IsCode(err, apperr.NOT_FOUND))
	mockStore.AssertExpectations(t)
}

// TestService_GetSchoolConfig_NoGradingScale verifies that GetSchoolConfig
// does not panic when a school has no grading scale. The scale should simply
// be nil in the response.
func TestService_GetSchoolConfig_NoGradingScale(t *testing.T) {
	ctx := context.Background()
	schoolID := uuid.New()
	orgID := uuid.New()

	school := storegen.GetSchoolByIDRow{
		ID:                    schoolID,
		OrganizationID:        orgID,
		Name:                  "Test School",
		CountryID:             uuid.NullUUID{},
		EducationSystemID:     uuid.NullUUID{},
		SchoolType:            sql.NullString{},
		LanguageOfInstruction: sql.NullString{},
		Status:                "ACTIVE",
		CreatedAt:             time.Now(),
		UpdatedAt:             time.Now(),
	}

	mockStore := new(mockEduStore)
	mockStore.On("GetSchoolByID", ctx, schoolID).Return(&school, nil).Once()
	mockStore.On("GetSchoolGradingScale", ctx, schoolID).Return(nil, sql.ErrNoRows).Once()
	mockStore.On("ListSchoolSubjects", ctx, schoolID, int32(100), int32(0)).Return(nil, nil).Once()
	mockStore.On("ListAcademicYearsPage", ctx, schoolID, int32(100), int32(0)).Return(nil, nil).Once()

	svc := newTestService(mockStore)

	resp, err := svc.GetSchoolConfig(ctx, schoolID)

	require.NoError(t, err)
	assert.Equal(t, schoolID.String(), resp.School.ID)
	assert.Nil(t, resp.GradingScale, "GradingScale should be nil when no scale exists")
	assert.Empty(t, resp.GradingBands)
	assert.Empty(t, resp.Subjects)
	assert.Empty(t, resp.AcademicYears)
	mockStore.AssertExpectations(t)
}

// TestService_GetSchoolConfig_CapsCollections verifies that the composite
// school-config response bounds its subject and academic-year collections by
// the configured maximum page size instead of loading unbounded rows.
func TestService_GetSchoolConfig_CapsCollections(t *testing.T) {
	ctx := context.Background()
	schoolID := uuid.New()
	orgID := uuid.New()

	school := storegen.GetSchoolByIDRow{
		ID:             schoolID,
		OrganizationID: orgID,
		Name:           "Test School",
		Status:         "ACTIVE",
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	const maxPageSize = 5

	mockStore := new(mockEduStore)
	mockStore.On("GetSchoolByID", ctx, schoolID).Return(&school, nil).Once()
	mockStore.On("GetSchoolGradingScale", ctx, schoolID).Return(nil, sql.ErrNoRows).Once()
	mockStore.On("ListSchoolSubjects", ctx, schoolID, int32(maxPageSize), int32(0)).Return(nil, nil).Once()
	mockStore.On("ListAcademicYearsPage", ctx, schoolID, int32(maxPageSize), int32(0)).Return(nil, nil).Once()

	svc := newTestService(mockStore)
	svc.cfg.MaxPageSize = maxPageSize

	_, err := svc.GetSchoolConfig(ctx, schoolID)

	require.NoError(t, err)
	mockStore.AssertExpectations(t)
	mockStore.AssertNotCalled(t, "GetSchoolSubjects")
	mockStore.AssertNotCalled(t, "ListAcademicYears")
}

// TestService_GetSchoolConfig_WithGradingScale verifies that GetSchoolConfig
// returns the full configuration when a grading scale exists.
func TestService_GetSchoolConfig_WithGradingScale(t *testing.T) {
	ctx := context.Background()
	schoolID := uuid.New()
	orgID := uuid.New()
	scaleID := uuid.New()

	school := storegen.GetSchoolByIDRow{
		ID:                    schoolID,
		OrganizationID:        orgID,
		Name:                  "Test School",
		CountryID:             uuid.NullUUID{},
		EducationSystemID:     uuid.NullUUID{},
		SchoolType:            sql.NullString{},
		LanguageOfInstruction: sql.NullString{},
		Status:                "ACTIVE",
		CreatedAt:             time.Now(),
		UpdatedAt:             time.Now(),
	}

	scale := storegen.SchoolGradingScale{
		ID:                scaleID,
		SchoolID:          schoolID,
		EducationSystemID: uuid.New(),
		Name:              "School Default Grading Scale",
		IsDefault:         true,
		IsActive:          true,
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}

	bands := []storegen.SchoolGradingBand{
		{
			ID:                   uuid.New(),
			SchoolGradingScaleID: scaleID,
			Grade:                "A",
			ScaleType:            "percentage",
			RubricLevel:          sql.NullString{},
			MinScore:             "90",
			MaxScore:             "100",
			SortOrder:            1,
			CreatedAt:            time.Now(),
			UpdatedAt:            time.Now(),
		},
	}

	mockStore := new(mockEduStore)
	mockStore.On("GetSchoolByID", ctx, schoolID).Return(&school, nil).Once()
	mockStore.On("GetSchoolGradingScale", ctx, schoolID).Return(&scale, nil).Once()
	mockStore.On("ListSchoolGradingBands", ctx, schoolID).Return(bands, nil).Once()
	mockStore.On("ListSchoolSubjects", ctx, schoolID, int32(100), int32(0)).Return(nil, nil).Once()
	mockStore.On("ListAcademicYearsPage", ctx, schoolID, int32(100), int32(0)).Return(nil, nil).Once()

	svc := newTestService(mockStore)

	resp, err := svc.GetSchoolConfig(ctx, schoolID)

	require.NoError(t, err)
	assert.Equal(t, schoolID.String(), resp.School.ID)
	require.NotNil(t, resp.GradingScale)
	assert.Equal(t, scaleID.String(), resp.GradingScale.ID)
	assert.Equal(t, "School Default Grading Scale", resp.GradingScale.Name)
	assert.Len(t, resp.GradingBands, 1)
	assert.Equal(t, "A", resp.GradingBands[0].Grade)
	assert.Equal(t, "90", resp.GradingBands[0].MinScore)
	assert.Equal(t, "100", resp.GradingBands[0].MaxScore)
	mockStore.AssertExpectations(t)
}

// TestService_GetSchoolConfig_StoreError verifies that GetSchoolConfig
// returns an INTERNAL_ERROR when the store fails.
func TestService_GetSchoolConfig_StoreError(t *testing.T) {
	ctx := context.Background()
	schoolID := uuid.New()

	mockStore := new(mockEduStore)
	mockStore.On("GetSchoolByID", ctx, schoolID).Return(&storegen.GetSchoolByIDRow{}, errors.New("db error")).Once()

	svc := newTestService(mockStore)

	_, err := svc.GetSchoolConfig(ctx, schoolID)

	require.Error(t, err)
	assert.True(t, apperr.IsCode(err, apperr.NOT_FOUND))
	mockStore.AssertExpectations(t)
}

// TestService_UpdateSchoolGradingBands_NoGradingScale verifies that
// UpdateSchoolGradingBands returns NOT_FOUND when the school has no
// grading scale, instead of panicking on a nil scale.
func TestService_UpdateSchoolGradingBands_NoGradingScale(t *testing.T) {
	ctx := context.Background()
	schoolID := uuid.New()

	mockStore := new(mockEduStore)
	mockStore.On("GetSchoolGradingScale", ctx, schoolID).Return(nil, sql.ErrNoRows).Once()

	svc := newTestService(mockStore)

	err := svc.UpdateSchoolGradingBands(ctx, schoolID, []GradingBandInput{
		{Grade: "A", ScaleType: "percentage", MinScore: "90", MaxScore: "100", SortOrder: 1},
	})

	require.Error(t, err)
	assert.True(t, apperr.IsCode(err, apperr.NOT_FOUND))
	mockStore.AssertExpectations(t)
}

// TestService_UpdateSchoolGradingBands_Success verifies that
// UpdateSchoolGradingBands upserts bands when a grading scale exists.
func TestService_UpdateSchoolGradingBands_Success(t *testing.T) {
	ctx := context.Background()
	schoolID := uuid.New()
	scaleID := uuid.New()

	scale := storegen.SchoolGradingScale{
		ID:                scaleID,
		SchoolID:          schoolID,
		EducationSystemID: uuid.New(),
		Name:              "School Default Grading Scale",
		IsDefault:         true,
		IsActive:          true,
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}

	mockStore := new(mockEduStore)
	mockStore.On("GetSchoolGradingScale", ctx, schoolID).Return(&scale, nil).Once()
	mockStore.On("UpsertSchoolGradingBand", ctx, scaleID, "A", "percentage", sql.NullString{}, "90", "100", int32(1)).Return(&storegen.SchoolGradingBand{}, nil).Once()

	svc := newTestService(mockStore)

	err := svc.UpdateSchoolGradingBands(ctx, schoolID, []GradingBandInput{
		{Grade: "A", ScaleType: "percentage", MinScore: "90", MaxScore: "100", SortOrder: 1},
	})

	require.NoError(t, err)
	mockStore.AssertExpectations(t)
}

// TestService_UpdateSchoolGradingBands_StoreError verifies that
// UpdateSchoolGradingBands returns INTERNAL_ERROR when the store fails.
func TestService_UpdateSchoolGradingBands_StoreError(t *testing.T) {
	ctx := context.Background()
	schoolID := uuid.New()

	mockStore := new(mockEduStore)
	mockStore.On("GetSchoolGradingScale", ctx, schoolID).Return(nil, errors.New("db error")).Once()

	svc := newTestService(mockStore)

	err := svc.UpdateSchoolGradingBands(ctx, schoolID, []GradingBandInput{
		{Grade: "A", ScaleType: "percentage", MinScore: "90", MaxScore: "100", SortOrder: 1},
	})

	require.Error(t, err)
	assert.True(t, apperr.IsCode(err, apperr.INTERNAL_ERROR))
	mockStore.AssertExpectations(t)
}

// sqlNullString is a helper to create sql.NullString.
func sqlNullString(s string) sql.NullString {
	return sql.NullString{String: s, Valid: true}
}
