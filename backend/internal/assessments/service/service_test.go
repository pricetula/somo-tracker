package service

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"somotracker/internal/platform/apperr"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/logger"
	"somotracker/internal/assessments/store"
	storegen "somotracker/internal/assessments/store/gen"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// mockStore implements store.StoreInterface for testing.
type mockStore struct {
	mock.Mock
}

func (m *mockStore) ListAssessmentTypes(ctx context.Context) ([]storegen.AssessmentType, error) {
	args := m.Called(ctx)
	return args.Get(0).([]storegen.AssessmentType), args.Error(1)
}

func (m *mockStore) GetAssessmentTypeByID(ctx context.Context, id uuid.UUID) (*storegen.AssessmentType, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*storegen.AssessmentType), args.Error(1)
}

func (m *mockStore) ListAssessments(ctx context.Context, schoolID uuid.UUID, classID, subjectID, assessmentTypeID, academicTermID *uuid.UUID, limit, offset int32) ([]storegen.Assessment, error) {
	args := m.Called(ctx, schoolID, classID, subjectID, assessmentTypeID, academicTermID, limit, offset)
	return args.Get(0).([]storegen.Assessment), args.Error(1)
}

func (m *mockStore) GetAssessmentByID(ctx context.Context, id, schoolID uuid.UUID) (*storegen.Assessment, error) {
	args := m.Called(ctx, id, schoolID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*storegen.Assessment), args.Error(1)
}

func (m *mockStore) CreateAssessment(ctx context.Context, schoolID, classID, subjectID, assessmentTypeID, academicTermID, createdByTeacherID uuid.UUID, title string, maxScore string, dateAssessed time.Time) (*storegen.Assessment, error) {
	args := m.Called(ctx, schoolID, classID, subjectID, assessmentTypeID, academicTermID, createdByTeacherID, title, maxScore, dateAssessed)
	return args.Get(0).(*storegen.Assessment), args.Error(1)
}

func (m *mockStore) UpdateAssessment(ctx context.Context, id, schoolID uuid.UUID, title, maxScore string, dateAssessed time.Time) error {
	args := m.Called(ctx, id, schoolID, title, maxScore, dateAssessed)
	return args.Error(0)
}

func (m *mockStore) DeleteAssessment(ctx context.Context, id, schoolID uuid.UUID) error {
	args := m.Called(ctx, id, schoolID)
	return args.Error(0)
}

func (m *mockStore) HasAssessmentResults(ctx context.Context, assessmentID, schoolID uuid.UUID) (bool, error) {
	args := m.Called(ctx, assessmentID, schoolID)
	return args.Bool(0), args.Error(1)
}

func (m *mockStore) ListAssessmentResults(ctx context.Context, schoolID uuid.UUID, assessmentID, studentID *uuid.UUID, limit, offset int32) ([]storegen.AssessmentResult, error) {
	args := m.Called(ctx, schoolID, assessmentID, studentID, limit, offset)
	return args.Get(0).([]storegen.AssessmentResult), args.Error(1)
}

func (m *mockStore) GetAssessmentResultByID(ctx context.Context, id, schoolID uuid.UUID) (*storegen.AssessmentResult, error) {
	args := m.Called(ctx, id, schoolID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*storegen.AssessmentResult), args.Error(1)
}

func (m *mockStore) UpsertAssessmentResult(ctx context.Context, schoolID, assessmentID, studentID, enteredByTeacherID uuid.UUID, score string, grade sql.NullString) (*storegen.AssessmentResult, error) {
	args := m.Called(ctx, schoolID, assessmentID, studentID, enteredByTeacherID, score, grade)
	return args.Get(0).(*storegen.AssessmentResult), args.Error(1)
}

func (m *mockStore) GetActiveGradingScale(ctx context.Context, schoolID uuid.UUID) (*storegen.SchoolGradingScale, error) {
	args := m.Called(ctx, schoolID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*storegen.SchoolGradingScale), args.Error(1)
}

func (m *mockStore) GetGradingBands(ctx context.Context, schoolID uuid.UUID) ([]storegen.SchoolGradingBand, error) {
	args := m.Called(ctx, schoolID)
	return args.Get(0).([]storegen.SchoolGradingBand), args.Error(1)
}

func (m *mockStore) CheckTeacherQualified(ctx context.Context, teacherID, subjectID, classID uuid.UUID) (bool, error) {
	args := m.Called(ctx, teacherID, subjectID, classID)
	return args.Bool(0), args.Error(1)
}

func (m *mockStore) GetUserSchoolByID(ctx context.Context, userID, schoolID uuid.UUID) (*storegen.UserSchool, error) {
	args := m.Called(ctx, userID, schoolID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*storegen.UserSchool), args.Error(1)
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
	testSchoolID      = uuid.MustParse("11111111-1111-1111-1111-111111111111")
	testClassID       = uuid.MustParse("22222222-2222-2222-2222-222222222222")
	testSubjectID     = uuid.MustParse("33333333-3333-3333-3333-333333333333")
	testTypeID        = uuid.MustParse("44444444-4444-4444-4444-444444444444")
	testTermID        = uuid.MustParse("55555555-5555-5555-5555-555555555555")
	testTeacherID     = uuid.MustParse("66666666-6666-6666-6666-666666666666")
	testStudentID     = uuid.MustParse("77777777-7777-7777-7777-777777777777")
	testAssessmentID  = uuid.MustParse("88888888-8888-8888-8888-888888888888")
)

func TestCreateAssessment(t *testing.T) {
	t.Run("creates assessment when teacher is qualified", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		ms.On("CheckTeacherQualified", mock.Anything, testTeacherID, testSubjectID, testClassID).Return(true, nil)
		ms.On("CreateAssessment", mock.Anything, testSchoolID, testClassID, testSubjectID, testTypeID, testTermID, testTeacherID, "Mid-Term Math", "100", mock.Anything).Return(&storegen.Assessment{
			ID:                 testAssessmentID,
			SchoolID:           testSchoolID,
			ClassID:            testClassID,
			SubjectID:          testSubjectID,
			AssessmentTypeID:   testTypeID,
			AcademicTermID:     testTermID,
			Title:              "Mid-Term Math",
			MaxScore:           "100",
			DateAssessed:       time.Now(),
			CreatedByTeacherID: testTeacherID,
			CreatedAt:          time.Now(),
			UpdatedAt:          time.Now(),
		}, nil)

		resp, err := svc.CreateAssessment(ctx, testSchoolID, testClassID, testSubjectID, testTypeID, testTermID, testTeacherID, "Mid-Term Math", "100", "2024-01-15")

		require.NoError(t, err)
		assert.Equal(t, "Mid-Term Math", resp.Title)
		assert.Equal(t, "100", resp.MaxScore)
	})

	t.Run("rejects when teacher is not qualified for subject", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		ms.On("CheckTeacherQualified", mock.Anything, testTeacherID, testSubjectID, testClassID).Return(false, nil)

		_, err := svc.CreateAssessment(ctx, testSchoolID, testClassID, testSubjectID, testTypeID, testTermID, testTeacherID, "Mid-Term Math", "100", "2024-01-15")

		require.Error(t, err)
		assert.True(t, apperr.IsCode(err, apperr.FORBIDDEN))
		assert.Contains(t, err.Error(), "not qualified")
	})

	t.Run("rejects when max_score is not positive", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		_, err := svc.CreateAssessment(ctx, testSchoolID, testClassID, testSubjectID, testTypeID, testTermID, testTeacherID, "Math", "0", "2024-01-15")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "positive number")

		_, err = svc.CreateAssessment(ctx, testSchoolID, testClassID, testSubjectID, testTypeID, testTermID, testTeacherID, "Math", "-5", "2024-01-15")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "positive number")

		_, err = svc.CreateAssessment(ctx, testSchoolID, testClassID, testSubjectID, testTypeID, testTermID, testTeacherID, "Math", "abc", "2024-01-15")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "positive number")
	})

	t.Run("rejects invalid date_assessed format", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		_, err := svc.CreateAssessment(ctx, testSchoolID, testClassID, testSubjectID, testTypeID, testTermID, testTeacherID, "Math", "100", "not-a-date")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "date_assessed")
	})

	t.Run("returns internal error when qualification check fails", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		ms.On("CheckTeacherQualified", mock.Anything, testTeacherID, testSubjectID, testClassID).Return(false, errors.New("db down"))

		_, err := svc.CreateAssessment(ctx, testSchoolID, testClassID, testSubjectID, testTypeID, testTermID, testTeacherID, "Math", "100", "2024-01-15")
		require.Error(t, err)
		assert.True(t, apperr.IsCode(err, apperr.INTERNAL_ERROR))
	})
}

func TestEnterResult(t *testing.T) {
	t.Run("enters result with derived grade", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		ms.On("GetAssessmentByID", mock.Anything, testAssessmentID, testSchoolID).Return(&storegen.Assessment{
			ID:       testAssessmentID,
			SchoolID: testSchoolID,
			MaxScore: "100",
		}, nil)
		ms.On("GetGradingBands", mock.Anything, testSchoolID).Return([]storegen.SchoolGradingBand{
			{Grade: "A", MinScore: "90", MaxScore: "100"},
			{Grade: "B", MinScore: "80", MaxScore: "89.99"},
		}, nil)
		ms.On("UpsertAssessmentResult", mock.Anything, testSchoolID, testAssessmentID, testStudentID, testTeacherID, "85", mock.Anything).Return(&storegen.AssessmentResult{
			ID:                 uuid.New(),
			SchoolID:           testSchoolID,
			AssessmentID:       testAssessmentID,
			StudentID:          testStudentID,
			Score:              "85",
			Grade:              sql.NullString{String: "B", Valid: true},
			EnteredByTeacherID: testTeacherID,
			EnteredAt:          time.Now(),
			UpdatedAt:          time.Now(),
		}, nil)

		resp, err := svc.EnterResult(ctx, testSchoolID, testAssessmentID, testStudentID, testTeacherID, "85")

		require.NoError(t, err)
		assert.Equal(t, "85", resp.Score)
		require.NotNil(t, resp.Grade)
		assert.Equal(t, "B", *resp.Grade)
	})

	t.Run("rejects score above max_score", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		ms.On("GetAssessmentByID", mock.Anything, testAssessmentID, testSchoolID).Return(&storegen.Assessment{
			ID:       testAssessmentID,
			SchoolID: testSchoolID,
			MaxScore: "100",
		}, nil)

		_, err := svc.EnterResult(ctx, testSchoolID, testAssessmentID, testStudentID, testTeacherID, "150")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "exceeds max_score")
	})

	t.Run("rejects negative score", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		ms.On("GetAssessmentByID", mock.Anything, testAssessmentID, testSchoolID).Return(&storegen.Assessment{
			ID:       testAssessmentID,
			SchoolID: testSchoolID,
			MaxScore: "100",
		}, nil)

		_, err := svc.EnterResult(ctx, testSchoolID, testAssessmentID, testStudentID, testTeacherID, "-10")
		require.Error(t, err)
		assert.Contains(t, err.Error(), ">= 0")
	})

	t.Run("rejects non-numeric score", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		ms.On("GetAssessmentByID", mock.Anything, testAssessmentID, testSchoolID).Return(&storegen.Assessment{
			ID:       testAssessmentID,
			SchoolID: testSchoolID,
			MaxScore: "100",
		}, nil)

		_, err := svc.EnterResult(ctx, testSchoolID, testAssessmentID, testStudentID, testTeacherID, "ninety")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "valid number")
	})

	t.Run("returns not found when assessment does not exist", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		ms.On("GetAssessmentByID", mock.Anything, testAssessmentID, testSchoolID).Return(nil, sql.ErrNoRows)

		_, err := svc.EnterResult(ctx, testSchoolID, testAssessmentID, testStudentID, testTeacherID, "85")
		require.Error(t, err)
		assert.True(t, apperr.IsCode(err, apperr.NOT_FOUND))
	})

	t.Run("derives A grade for score at 95%", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		ms.On("GetAssessmentByID", mock.Anything, testAssessmentID, testSchoolID).Return(&storegen.Assessment{
			ID:       testAssessmentID,
			SchoolID: testSchoolID,
			MaxScore: "100",
		}, nil)
		ms.On("GetGradingBands", mock.Anything, testSchoolID).Return([]storegen.SchoolGradingBand{
			{Grade: "A", MinScore: "90", MaxScore: "100"},
			{Grade: "B", MinScore: "80", MaxScore: "89.99"},
		}, nil)
		ms.On("UpsertAssessmentResult", mock.Anything, testSchoolID, testAssessmentID, testStudentID, testTeacherID, "95", mock.Anything).Return(&storegen.AssessmentResult{
			ID:      uuid.New(),
			Score:   "95",
			Grade:   sql.NullString{String: "A", Valid: true},
		}, nil)

		resp, err := svc.EnterResult(ctx, testSchoolID, testAssessmentID, testStudentID, testTeacherID, "95")
		require.NoError(t, err)
		require.NotNil(t, resp.Grade)
		assert.Equal(t, "A", *resp.Grade)
	})

	t.Run("derives F grade for score at 0%", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		ms.On("GetAssessmentByID", mock.Anything, testAssessmentID, testSchoolID).Return(&storegen.Assessment{
			ID:       testAssessmentID,
			SchoolID: testSchoolID,
			MaxScore: "100",
		}, nil)
		ms.On("GetGradingBands", mock.Anything, testSchoolID).Return([]storegen.SchoolGradingBand{
			{Grade: "A", MinScore: "90", MaxScore: "100"},
			{Grade: "F", MinScore: "0", MaxScore: "59.99"},
		}, nil)
		ms.On("UpsertAssessmentResult", mock.Anything, testSchoolID, testAssessmentID, testStudentID, testTeacherID, "0", mock.Anything).Return(&storegen.AssessmentResult{
			ID:      uuid.New(),
			Score:   "0",
			Grade:   sql.NullString{String: "F", Valid: true},
		}, nil)

		resp, err := svc.EnterResult(ctx, testSchoolID, testAssessmentID, testStudentID, testTeacherID, "0")
		require.NoError(t, err)
		require.NotNil(t, resp.Grade)
		assert.Equal(t, "F", *resp.Grade)
	})

	t.Run("returns nil grade when no band matches", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		ms.On("GetAssessmentByID", mock.Anything, testAssessmentID, testSchoolID).Return(&storegen.Assessment{
			ID:       testAssessmentID,
			SchoolID: testSchoolID,
			MaxScore: "100",
		}, nil)
		ms.On("GetGradingBands", mock.Anything, testSchoolID).Return([]storegen.SchoolGradingBand{
			{Grade: "A", MinScore: "90", MaxScore: "100"},
		}, nil)
		ms.On("UpsertAssessmentResult", mock.Anything, testSchoolID, testAssessmentID, testStudentID, testTeacherID, "50", mock.Anything).Return(&storegen.AssessmentResult{
			ID:     uuid.New(),
			Score:  "50",
			Grade:  sql.NullString{},
		}, nil)

		resp, err := svc.EnterResult(ctx, testSchoolID, testAssessmentID, testStudentID, testTeacherID, "50")
		require.NoError(t, err)
		assert.Nil(t, resp.Grade)
	})

	t.Run("upserts result on duplicate (same student + assessment)", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		ms.On("GetAssessmentByID", mock.Anything, testAssessmentID, testSchoolID).Return(&storegen.Assessment{
			ID:       testAssessmentID,
			SchoolID: testSchoolID,
			MaxScore: "100",
		}, nil)
		ms.On("GetGradingBands", mock.Anything, testSchoolID).Return([]storegen.SchoolGradingBand{
			{Grade: "B", MinScore: "80", MaxScore: "89.99"},
		}, nil)
		ms.On("UpsertAssessmentResult", mock.Anything, testSchoolID, testAssessmentID, testStudentID, testTeacherID, "80", mock.Anything).Return(&storegen.AssessmentResult{
			ID:      uuid.New(),
			Score:   "80",
			Grade:   sql.NullString{String: "B", Valid: true},
		}, nil)
		ms.On("UpsertAssessmentResult", mock.Anything, testSchoolID, testAssessmentID, testStudentID, testTeacherID, "88", mock.Anything).Return(&storegen.AssessmentResult{
			ID:      uuid.New(),
			Score:   "88",
			Grade:   sql.NullString{String: "B", Valid: true},
		}, nil)

		// First entry
		_, err := svc.EnterResult(ctx, testSchoolID, testAssessmentID, testStudentID, testTeacherID, "80")
		require.NoError(t, err)

		// Re-submission updates the existing result (upsert behavior at DB level)
		resp, err := svc.EnterResult(ctx, testSchoolID, testAssessmentID, testStudentID, testTeacherID, "88")
		require.NoError(t, err)
		assert.Equal(t, "88", resp.Score)
	})
}

func TestUpdateAssessment(t *testing.T) {
	t.Run("allows creating teacher to update before results", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		newTitle := "New Title"
		maxScore := "100"

		ms.On("GetAssessmentByID", mock.Anything, testAssessmentID, testSchoolID).Return(&storegen.Assessment{
			ID:                 testAssessmentID,
			SchoolID:           testSchoolID,
			Title:              "Old Title",
			MaxScore:           "100",
			CreatedByTeacherID: testTeacherID,
			DateAssessed:       time.Now(),
		}, nil).Once()
		ms.On("HasAssessmentResults", mock.Anything, testAssessmentID, testSchoolID).Return(false, nil)
		ms.On("UpdateAssessment", mock.Anything, testAssessmentID, testSchoolID, "New Title", "100", mock.Anything).Return(nil)
		ms.On("GetAssessmentByID", mock.Anything, testAssessmentID, testSchoolID).Return(&storegen.Assessment{
			ID:                 testAssessmentID,
			SchoolID:           testSchoolID,
			Title:              "New Title",
			MaxScore:           "100",
			CreatedByTeacherID: testTeacherID,
			DateAssessed:       time.Now(),
		}, nil)

		resp, err := svc.UpdateAssessment(ctx, testAssessmentID, testSchoolID, testTeacherID, &newTitle, &maxScore, nil)
		require.NoError(t, err)
		assert.Equal(t, "New Title", resp.Title)
	})

	t.Run("forbids non-creating teacher from updating", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()
		otherTeacher := uuid.MustParse("99999999-9999-9999-9999-999999999999")

		ms.On("GetAssessmentByID", mock.Anything, testAssessmentID, testSchoolID).Return(&storegen.Assessment{
			ID:                 testAssessmentID,
			SchoolID:           testSchoolID,
			CreatedByTeacherID: testTeacherID,
		}, nil)

		_, err := svc.UpdateAssessment(ctx, testAssessmentID, testSchoolID, otherTeacher, nil, nil, nil)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "only the creating teacher")
	})

	t.Run("forbids changing title after results entered", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		ms.On("GetAssessmentByID", mock.Anything, testAssessmentID, testSchoolID).Return(&storegen.Assessment{
			ID:                 testAssessmentID,
			SchoolID:           testSchoolID,
			Title:              "Old Title",
			MaxScore:           "100",
			CreatedByTeacherID: testTeacherID,
		}, nil)
		ms.On("HasAssessmentResults", mock.Anything, testAssessmentID, testSchoolID).Return(true, nil)

		title := "New Title"
		_, err := svc.UpdateAssessment(ctx, testAssessmentID, testSchoolID, testTeacherID, &title, nil, nil)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "cannot change title")
	})

	t.Run("forbids changing max_score after results entered", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		ms.On("GetAssessmentByID", mock.Anything, testAssessmentID, testSchoolID).Return(&storegen.Assessment{
			ID:                 testAssessmentID,
			SchoolID:           testSchoolID,
			Title:              "Old Title",
			MaxScore:           "100",
			CreatedByTeacherID: testTeacherID,
		}, nil)
		ms.On("HasAssessmentResults", mock.Anything, testAssessmentID, testSchoolID).Return(true, nil)

		maxScore := "200"
		_, err := svc.UpdateAssessment(ctx, testAssessmentID, testSchoolID, testTeacherID, nil, &maxScore, nil)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "cannot change max_score")
	})

	t.Run("returns not found when assessment does not exist", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		ms.On("GetAssessmentByID", mock.Anything, testAssessmentID, testSchoolID).Return(nil, sql.ErrNoRows)

		_, err := svc.UpdateAssessment(ctx, testAssessmentID, testSchoolID, testTeacherID, nil, nil, nil)
		require.Error(t, err)
		assert.True(t, apperr.IsCode(err, apperr.NOT_FOUND))
	})
}

func TestDeleteAssessment(t *testing.T) {
	t.Run("allows creating teacher to delete when no results", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		ms.On("GetAssessmentByID", mock.Anything, testAssessmentID, testSchoolID).Return(&storegen.Assessment{
			ID:                 testAssessmentID,
			SchoolID:           testSchoolID,
			CreatedByTeacherID: testTeacherID,
		}, nil)
		ms.On("HasAssessmentResults", mock.Anything, testAssessmentID, testSchoolID).Return(false, nil)
		ms.On("DeleteAssessment", mock.Anything, testAssessmentID, testSchoolID).Return(nil)

		err := svc.DeleteAssessment(ctx, testAssessmentID, testSchoolID, testTeacherID)
		require.NoError(t, err)
	})

	t.Run("forbids non-creating teacher from deleting", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()
		otherTeacher := uuid.MustParse("99999999-9999-9999-9999-999999999999")

		ms.On("GetAssessmentByID", mock.Anything, testAssessmentID, testSchoolID).Return(&storegen.Assessment{
			ID:                 testAssessmentID,
			SchoolID:           testSchoolID,
			CreatedByTeacherID: testTeacherID,
		}, nil)

		err := svc.DeleteAssessment(ctx, testAssessmentID, testSchoolID, otherTeacher)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "only the creating teacher")
	})

	t.Run("forbids deleting when results have been entered", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		ms.On("GetAssessmentByID", mock.Anything, testAssessmentID, testSchoolID).Return(&storegen.Assessment{
			ID:                 testAssessmentID,
			SchoolID:           testSchoolID,
			CreatedByTeacherID: testTeacherID,
		}, nil)
		ms.On("HasAssessmentResults", mock.Anything, testAssessmentID, testSchoolID).Return(true, nil)

		err := svc.DeleteAssessment(ctx, testAssessmentID, testSchoolID, testTeacherID)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "cannot delete")
	})

	t.Run("returns not found when assessment does not exist", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		ms.On("GetAssessmentByID", mock.Anything, testAssessmentID, testSchoolID).Return(nil, sql.ErrNoRows)

		err := svc.DeleteAssessment(ctx, testAssessmentID, testSchoolID, testTeacherID)
		require.Error(t, err)
		assert.True(t, apperr.IsCode(err, apperr.NOT_FOUND))
	})
}

func TestGetAssessment(t *testing.T) {
	t.Run("returns assessment when it exists", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		ms.On("GetAssessmentByID", mock.Anything, testAssessmentID, testSchoolID).Return(&storegen.Assessment{
			ID:           testAssessmentID,
			SchoolID:     testSchoolID,
			Title:        "Math Quiz",
			MaxScore:     "50",
		}, nil)

		resp, err := svc.GetAssessment(ctx, testAssessmentID, testSchoolID)
		require.NoError(t, err)
		assert.Equal(t, "Math Quiz", resp.Title)
		assert.Equal(t, "50", resp.MaxScore)
	})

	t.Run("returns not found when assessment does not exist", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		ms.On("GetAssessmentByID", mock.Anything, testAssessmentID, testSchoolID).Return(nil, sql.ErrNoRows)

		_, err := svc.GetAssessment(ctx, testAssessmentID, testSchoolID)
		require.Error(t, err)
		assert.True(t, apperr.IsCode(err, apperr.NOT_FOUND))
	})
}

func TestListAssessments(t *testing.T) {
	t.Run("returns paginated assessments", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		ms.On("ListAssessments", mock.Anything, testSchoolID, mock.Anything, mock.Anything, mock.Anything, mock.Anything, int32(10), int32(0)).Return([]storegen.Assessment{
			{ID: testAssessmentID, SchoolID: testSchoolID, Title: "Quiz 1"},
		}, nil)

		resp, err := svc.ListAssessments(ctx, testSchoolID, nil, nil, nil, nil, 10, 0)
		require.NoError(t, err)
		assert.Len(t, resp.Assessments, 1)
		assert.Equal(t, "Quiz 1", resp.Assessments[0].Title)
	})
}

func TestListAssessmentResults(t *testing.T) {
	t.Run("returns paginated results", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		ms.On("ListAssessmentResults", mock.Anything, testSchoolID, mock.Anything, mock.Anything, int32(10), int32(0)).Return([]storegen.AssessmentResult{
			{ID: uuid.New(), AssessmentID: testAssessmentID, StudentID: testStudentID, Score: "85"},
		}, nil)

		resp, err := svc.ListAssessmentResults(ctx, testSchoolID, nil, nil, 10, 0)
		require.NoError(t, err)
		assert.Len(t, resp.Results, 1)
		assert.Equal(t, "85", resp.Results[0].Score)
	})
}
