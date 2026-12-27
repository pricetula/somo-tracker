package service

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"somotracker/internal/platform/apperr"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/logger"
	"somotracker/internal/schools/store"
	storegen "somotracker/internal/schools/store/gen"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// mockStore implements store.StoreInterface for testing.
type mockStore struct {
	mock.Mock
}

func (m *mockStore) ListSchoolsByUser(ctx context.Context, userID uuid.UUID, limit, offset int32) ([]storegen.ListSchoolsByUserRow, error) {
	args := m.Called(ctx, userID, limit, offset)
	return args.Get(0).([]storegen.ListSchoolsByUserRow), args.Error(1)
}

func (m *mockStore) GetUserSchoolByID(ctx context.Context, userID, schoolID uuid.UUID) (*storegen.UserSchool, error) {
	args := m.Called(ctx, userID, schoolID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*storegen.UserSchool), args.Error(1)
}

func (m *mockStore) GetSchoolByID(ctx context.Context, schoolID uuid.UUID) (*storegen.GetSchoolByIDRow, error) {
	args := m.Called(ctx, schoolID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*storegen.GetSchoolByIDRow), args.Error(1)
}

func (m *mockStore) CreateSchool(ctx context.Context, orgID uuid.UUID, name string, countryID, educationSystemID uuid.NullUUID) (*storegen.School, error) {
	args := m.Called(ctx, orgID, name, countryID, educationSystemID)
	return args.Get(0).(*storegen.School), args.Error(1)
}

func (m *mockStore) UpdateSchool(ctx context.Context, schoolID uuid.UUID, name, schoolType, languageOfInstruction string) error {
	args := m.Called(ctx, schoolID, name, schoolType, languageOfInstruction)
	return args.Error(0)
}

func (m *mockStore) DeleteSchool(ctx context.Context, schoolID uuid.UUID) error {
	args := m.Called(ctx, schoolID)
	return args.Error(0)
}

func (m *mockStore) GetSchoolGradingScale(ctx context.Context, schoolID uuid.UUID) (*storegen.SchoolGradingScale, error) {
	args := m.Called(ctx, schoolID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*storegen.SchoolGradingScale), args.Error(1)
}

func (m *mockStore) ListSchoolGradingBands(ctx context.Context, schoolID uuid.UUID) ([]storegen.SchoolGradingBand, error) {
	args := m.Called(ctx, schoolID)
	return args.Get(0).([]storegen.SchoolGradingBand), args.Error(1)
}

func (m *mockStore) GetSchoolGradingBandByID(ctx context.Context, id, schoolID uuid.UUID) (*storegen.SchoolGradingBand, error) {
	args := m.Called(ctx, id, schoolID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*storegen.SchoolGradingBand), args.Error(1)
}

func (m *mockStore) UpsertSchoolGradingScale(ctx context.Context, schoolID, educationSystemID uuid.UUID, name string, isDefault, isActive bool) (*storegen.SchoolGradingScale, error) {
	args := m.Called(ctx, schoolID, educationSystemID, name, isDefault, isActive)
	return args.Get(0).(*storegen.SchoolGradingScale), args.Error(1)
}

func (m *mockStore) UpsertSchoolGradingBand(ctx context.Context, scaleID uuid.UUID, grade, scaleType string, rubricLevel sql.NullString, minScore, maxScore string, sortOrder int32) (*storegen.SchoolGradingBand, error) {
	args := m.Called(ctx, scaleID, grade, scaleType, rubricLevel, minScore, maxScore, sortOrder)
	return args.Get(0).(*storegen.SchoolGradingBand), args.Error(1)
}

func (m *mockStore) UpdateSchoolGradingBand(ctx context.Context, id, grade, scaleType string, rubricLevel sql.NullString, minScore, maxScore string, sortOrder int32, schoolID uuid.UUID) error {
	args := m.Called(ctx, id, grade, scaleType, rubricLevel, minScore, maxScore, sortOrder, schoolID)
	return args.Error(0)
}

func (m *mockStore) ListSchoolSubjects(ctx context.Context, schoolID uuid.UUID, limit, offset int32) ([]storegen.SchoolSubject, error) {
	args := m.Called(ctx, schoolID, limit, offset)
	return args.Get(0).([]storegen.SchoolSubject), args.Error(1)
}

func (m *mockStore) UpsertSchoolSubject(ctx context.Context, schoolID, educationLevelID uuid.UUID, code, name string, isCompulsory, isActive bool) (*storegen.SchoolSubject, error) {
	args := m.Called(ctx, schoolID, educationLevelID, code, name, isCompulsory, isActive)
	return args.Get(0).(*storegen.SchoolSubject), args.Error(1)
}

func (m *mockStore) UpdateSchoolSubjectFlags(ctx context.Context, id, schoolID uuid.UUID, isCompulsory, isActive bool) error {
	args := m.Called(ctx, id, schoolID, isCompulsory, isActive)
	return args.Error(0)
}

func (m *mockStore) ListSchoolSubjectsWithLevel(ctx context.Context, schoolID uuid.UUID, educationLevelID uuid.NullUUID, limit, offset int32, search string, isCompulsory, isActive string, sortBy, sortOrder string) ([]storegen.ListSchoolSubjectsWithLevelRow, error) {
	args := m.Called(ctx, schoolID, educationLevelID, limit, offset, search, isCompulsory, isActive, sortBy, sortOrder)
	return args.Get(0).([]storegen.ListSchoolSubjectsWithLevelRow), args.Error(1)
}
func (m *mockStore) GetSchoolSubjectByID(ctx context.Context, id, schoolID uuid.UUID) (*storegen.SchoolSubject, error) {
	args := m.Called(ctx, id, schoolID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*storegen.SchoolSubject), args.Error(1)
}

func (m *mockStore) UpsertGradeYear(ctx context.Context, schoolID, educationLevelID uuid.UUID, gradeName string, gradeNumber int32, isActive bool) (uuid.UUID, error) {
	args := m.Called(ctx, schoolID, educationLevelID, gradeName, gradeNumber, isActive)
	return args.Get(0).(uuid.UUID), args.Error(1)
}

func (m *mockStore) UpsertStream(ctx context.Context, schoolID uuid.UUID, name string, sortOrder int32, isActive bool) (*storegen.Stream, error) {
	args := m.Called(ctx, schoolID, name, sortOrder, isActive)
	return args.Get(0).(*storegen.Stream), args.Error(1)
}

func (m *mockStore) UpsertClass(ctx context.Context, schoolID, gradeYearID, streamID uuid.UUID, className string, isActive bool) (*storegen.Class, error) {
	args := m.Called(ctx, schoolID, gradeYearID, streamID, className, isActive)
	return args.Get(0).(*storegen.Class), args.Error(1)
}

func (m *mockStore) CreateSchoolSeedingOutbox(ctx context.Context, schoolID uuid.UUID, educationSystemID uuid.NullUUID) (*storegen.SchoolSeedingOutbox, error) {
	args := m.Called(ctx, schoolID, educationSystemID)
	return args.Get(0).(*storegen.SchoolSeedingOutbox), args.Error(1)
}

func (m *mockStore) ClaimNextPendingSchoolSeedingOutbox(ctx context.Context) (*storegen.SchoolSeedingOutbox, error) {
	args := m.Called(ctx)
	return args.Get(0).(*storegen.SchoolSeedingOutbox), args.Error(1)
}

func (m *mockStore) MarkSchoolSeedingOutboxSent(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *mockStore) MarkSchoolSeedingOutboxFailed(ctx context.Context, id uuid.UUID, status string, attempts int32, nextAttemptAt time.Time) error {
	args := m.Called(ctx, id, status, attempts, nextAttemptAt)
	return args.Error(0)
}

func (m *mockStore) WithTx(tx *sql.Tx) store.StoreInterface {
	args := m.Called(tx)
	return args.Get(0).(store.StoreInterface)
}

func (m *mockStore) BeginTx(ctx context.Context) (*sql.Tx, error) {
	args := m.Called(ctx)
	return args.Get(0).(*sql.Tx), args.Error(1)
}

func newTestService(ms *mockStore) *Service {
	return New(ms, &config.Config{}, logger.New("debug"))
}

var (
	testSchoolID   = uuid.MustParse("11111111-1111-1111-1111-111111111111")
	testOrgID      = uuid.MustParse("22222222-2222-2222-2222-222222222222")
	testLevelID    = uuid.MustParse("33333333-3333-3333-3333-333333333333")
	testScaleID    = uuid.MustParse("44444444-4444-4444-4444-444444444444")
	testBandID     = uuid.MustParse("55555555-5555-5555-5555-555555555555")
	testSubjectID  = uuid.MustParse("66666666-6666-6666-6666-666666666666")
)

func TestUpdateSchool(t *testing.T) {
	t.Run("admin updates school settings", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		ms.On("UpdateSchool", mock.Anything, testSchoolID, "Renamed School", "private", "French").Return(nil)

		err := svc.UpdateSchool(ctx, testSchoolID, "Renamed School", "private", "French")
		require.NoError(t, err)
	})

	t.Run("update school not found", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		ms.On("UpdateSchool", mock.Anything, testSchoolID, "Name", "public", "English").Return(sql.ErrNoRows)

		err := svc.UpdateSchool(ctx, testSchoolID, "Name", "public", "English")
		// UpdateSchool doesn't check ErrNoRows, it just passes through
		// The store layer would return ErrNoRows but the service just passes it
		require.Error(t, err)
	})
}

func TestGetSchoolResponse(t *testing.T) {
	t.Run("returns school response when school exists", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		ms.On("GetSchoolByID", mock.Anything, testSchoolID).Return(&storegen.GetSchoolByIDRow{
			ID:                   testSchoolID,
			OrganizationID:       testOrgID,
			Name:                 "Test School",
			CountryID:            uuid.NullUUID{},
			EducationSystemID:    uuid.NullUUID{},
			SchoolType:           sql.NullString{String: "public", Valid: true},
			LanguageOfInstruction: sql.NullString{String: "English", Valid: true},
			Status:               "ACTIVE",
			CreatedAt:            time.Now(),
			UpdatedAt:            time.Now(),
		}, nil)

		resp, err := svc.GetSchoolResponse(ctx, testSchoolID)
		require.NoError(t, err)
		assert.Equal(t, "Test School", resp.Name)
		assert.Equal(t, "public", resp.SchoolType)
		assert.Equal(t, "English", resp.LanguageOfInstruction)
	})

	t.Run("returns not found when school does not exist", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		ms.On("GetSchoolByID", mock.Anything, testSchoolID).Return(nil, sql.ErrNoRows)

		_, err := svc.GetSchoolResponse(ctx, testSchoolID)
		require.Error(t, err)
		assert.True(t, apperr.IsCode(err, apperr.NOT_FOUND))
	})
}

func TestCreateSchoolSubject(t *testing.T) {
	t.Run("admin creates school subject", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		ms.On("UpsertSchoolSubject", mock.Anything, testSchoolID, testLevelID, "MATH", "Mathematics", true, true).Return(&storegen.SchoolSubject{
			ID:               testSubjectID,
			SchoolID:           testSchoolID,
			EducationLevelID:   testLevelID,
			Code:               "MATH",
			Name:               "Mathematics",
			IsCompulsory:       true,
			IsActive:           true,
			CreatedAt:          time.Now(),
		}, nil)

		input := SchoolSubjectInput{
			EducationLevelID: testLevelID.String(),
			Code:             "MATH",
			Name:             "Mathematics",
			IsCompulsory:     true,
			IsActive:         true,
		}
		resp, err := svc.CreateSchoolSubject(ctx, testSchoolID, input)
		require.NoError(t, err)
		assert.Equal(t, "MATH", resp.Code)
		assert.Equal(t, "Mathematics", resp.Name)
		assert.True(t, resp.IsCompulsory)
	})

	t.Run("invalid education level ID", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		input := SchoolSubjectInput{
			EducationLevelID: "not-a-uuid",
			Code:             "MATH",
			Name:             "Mathematics",
		}
		_, err := svc.CreateSchoolSubject(ctx, testSchoolID, input)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "invalid education level ID")
	})
}

func TestUpdateSchoolSubjectFlags(t *testing.T) {
	t.Run("admin updates subject flags", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		ms.On("UpdateSchoolSubjectFlags", mock.Anything, testSubjectID, testSchoolID, false, true).Return(nil)

		err := svc.UpdateSchoolSubjectFlags(ctx, testSubjectID, testSchoolID, false, true)
		require.NoError(t, err)
	})

	t.Run("subject not found", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		ms.On("UpdateSchoolSubjectFlags", mock.Anything, testSubjectID, testSchoolID, false, true).Return(sql.ErrNoRows)

		err := svc.UpdateSchoolSubjectFlags(ctx, testSubjectID, testSchoolID, false, true)
		require.Error(t, err)
		assert.True(t, apperr.IsCode(err, apperr.NOT_FOUND))
	})
}

func TestGetSchoolGradingBands(t *testing.T) {
	t.Run("returns grading scale and bands", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		ms.On("GetSchoolGradingScale", mock.Anything, testSchoolID).Return(&storegen.SchoolGradingScale{
			ID:                testScaleID,
			SchoolID:          testSchoolID,
			EducationSystemID: uuid.Nil,
			Name:              "Default Scale",
			IsDefault:         true,
			IsActive:          true,
			CreatedAt:         time.Now(),
			UpdatedAt:         time.Now(),
		}, nil)
		ms.On("ListSchoolGradingBands", mock.Anything, testSchoolID).Return([]storegen.SchoolGradingBand{
			{
				ID:                   testBandID,
				SchoolGradingScaleID: testScaleID,
				Grade:                "A",
				ScaleType:            "percentage",
				RubricLevel:          sql.NullString{},
				MinScore:             "90",
				MaxScore:             "100",
				SortOrder:            1,
				CreatedAt:            time.Now(),
				UpdatedAt:            time.Now(),
			},
		}, nil)

		scale, bands, err := svc.GetSchoolGradingBands(ctx, testSchoolID)
		require.NoError(t, err)
		assert.Equal(t, "Default Scale", scale.Name)
		assert.Len(t, bands, 1)
		assert.Equal(t, "A", bands[0].Grade)
	})

	t.Run("grading scale not found", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		ms.On("GetSchoolGradingScale", mock.Anything, testSchoolID).Return(nil, sql.ErrNoRows)

		_, _, err := svc.GetSchoolGradingBands(ctx, testSchoolID)
		require.Error(t, err)
		assert.True(t, apperr.IsCode(err, apperr.NOT_FOUND))
	})
}

func TestCreateSchoolGradingBand(t *testing.T) {
	t.Run("admin creates grading band", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		ms.On("GetSchoolGradingScale", mock.Anything, testSchoolID).Return(&storegen.SchoolGradingScale{
			ID:                testScaleID,
			SchoolID:          testSchoolID,
			EducationSystemID: uuid.Nil,
			Name:              "Default Scale",
			IsDefault:         true,
			IsActive:          true,
		}, nil)
		ms.On("UpsertSchoolGradingBand", mock.Anything, testScaleID, "B", "percentage", sql.NullString{}, "80", "89.99", int32(2)).Return(&storegen.SchoolGradingBand{
			ID:                   testBandID,
			SchoolGradingScaleID: testScaleID,
			Grade:                "B",
			ScaleType:            "percentage",
			RubricLevel:          sql.NullString{},
			MinScore:             "80",
			MaxScore:             "89.99",
			SortOrder:            2,
			CreatedAt:            time.Now(),
			UpdatedAt:            time.Now(),
		}, nil)

		input := GradingBandInput{
			Grade:       "B",
			ScaleType:   "percentage",
			MinScore:    "80",
			MaxScore:    "89.99",
			SortOrder:   2,
		}
		resp, err := svc.CreateSchoolGradingBand(ctx, testSchoolID, input)
		require.NoError(t, err)
		assert.Equal(t, "B", resp.Grade)
		assert.Equal(t, "80", resp.MinScore)
		assert.Equal(t, "89.99", resp.MaxScore)
	})

	t.Run("min_score greater than max_score returns 400", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		ms.On("GetSchoolGradingScale", mock.Anything, testSchoolID).Return(&storegen.SchoolGradingScale{
			ID: testScaleID,
			SchoolID: testSchoolID,
		}, nil)

		input := GradingBandInput{
			Grade:       "B",
			ScaleType:   "percentage",
			MinScore:    "100",
			MaxScore:    "80",
			SortOrder:   2,
		}
		_, err := svc.CreateSchoolGradingBand(ctx, testSchoolID, input)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "min_score must be <= max_score")
	})

	t.Run("grading scale not found", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		ms.On("GetSchoolGradingScale", mock.Anything, testSchoolID).Return(nil, sql.ErrNoRows)

		input := GradingBandInput{
			Grade:       "B",
			ScaleType:   "percentage",
			MinScore:    "80",
			MaxScore:    "89.99",
			SortOrder:   2,
		}
		_, err := svc.CreateSchoolGradingBand(ctx, testSchoolID, input)
		require.Error(t, err)
		assert.True(t, apperr.IsCode(err, apperr.NOT_FOUND))
	})
}

func TestUpdateSchoolGradingBand(t *testing.T) {
	t.Run("admin updates grading band", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		ms.On("GetSchoolGradingBandByID", mock.Anything, testBandID, testSchoolID).Return(&storegen.SchoolGradingBand{
			ID:                   testBandID,
			SchoolGradingScaleID: testScaleID,
			Grade:                "B",
			ScaleType:            "percentage",
			RubricLevel:          sql.NullString{},
			MinScore:             "80",
			MaxScore:             "89.99",
			SortOrder:            2,
			CreatedAt:            time.Now(),
			UpdatedAt:            time.Now(),
		}, nil)
		ms.On("UpdateSchoolGradingBand", mock.Anything, testBandID.String(), "B+", "percentage", sql.NullString{}, "85", "94.99", int32(2), testSchoolID).Return(nil)

		input := GradingBandInput{
			Grade:       "B+",
			ScaleType:   "percentage",
			MinScore:    "85",
			MaxScore:    "94.99",
			SortOrder:   2,
		}
		resp, err := svc.UpdateSchoolGradingBand(ctx, testBandID, testSchoolID, input)
		require.NoError(t, err)
		assert.Equal(t, "B+", resp.Grade)
	})

	t.Run("band not found", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		ms.On("GetSchoolGradingBandByID", mock.Anything, testBandID, testSchoolID).Return(nil, sql.ErrNoRows)

		input := GradingBandInput{
			Grade:       "B+",
			ScaleType:   "percentage",
			MinScore:    "85",
			MaxScore:    "94.99",
			SortOrder:   2,
		}
		_, err := svc.UpdateSchoolGradingBand(ctx, testBandID, testSchoolID, input)
		require.Error(t, err)
		assert.True(t, apperr.IsCode(err, apperr.NOT_FOUND))
	})

	t.Run("min_score greater than max_score returns 400", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		ms.On("GetSchoolGradingBandByID", mock.Anything, testBandID, testSchoolID).Return(&storegen.SchoolGradingBand{
			ID: testBandID,
			SchoolGradingScaleID: testScaleID,
		}, nil)

		input := GradingBandInput{
			Grade:       "B+",
			ScaleType:   "percentage",
			MinScore:    "100",
			MaxScore:    "80",
			SortOrder:   2,
		}
		_, err := svc.UpdateSchoolGradingBand(ctx, testBandID, testSchoolID, input)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "min_score must be <= max_score")
	})
}
