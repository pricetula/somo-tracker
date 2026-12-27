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
	"somotracker/internal/students/store"
	storegen "somotracker/internal/students/store/gen"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// mockStore implements store.StoreInterface for testing.
type mockStore struct {
	mock.Mock
}

func (m *mockStore) ListStudents(ctx context.Context, schoolID uuid.UUID, limit, offset int32, search, statuses, sortBy, sortOrder string) ([]storegen.Student, error) {
	args := m.Called(ctx, schoolID, limit, offset, search, statuses, sortBy, sortOrder)
	return args.Get(0).([]storegen.Student), args.Error(1)
}

func (m *mockStore) ListStudentsCursor(ctx context.Context, schoolID uuid.UUID, limit int32, search, statuses string, cursorCreatedAt time.Time, cursorID uuid.UUID) ([]storegen.Student, error) {
	args := m.Called(ctx, schoolID, limit, search, statuses, cursorCreatedAt, cursorID)
	return args.Get(0).([]storegen.Student), args.Error(1)
}

func (m *mockStore) GetStudentByID(ctx context.Context, studentID, schoolID uuid.UUID) (*storegen.Student, error) {
	args := m.Called(ctx, studentID, schoolID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*storegen.Student), args.Error(1)
}

func (m *mockStore) GetStudentByAdmissionNumber(ctx context.Context, schoolID uuid.UUID, admissionNumber string) (uuid.UUID, error) {
	args := m.Called(ctx, schoolID, admissionNumber)
	return args.Get(0).(uuid.UUID), args.Error(1)
}

func (m *mockStore) CreateStudent(ctx context.Context, schoolID uuid.UUID, admissionNumber, fullName string, dateOfBirth sql.NullTime) (*storegen.Student, error) {
	args := m.Called(ctx, schoolID, admissionNumber, fullName, dateOfBirth)
	return args.Get(0).(*storegen.Student), args.Error(1)
}

func (m *mockStore) UpdateStudent(ctx context.Context, studentID, schoolID uuid.UUID, fullName string, dateOfBirth sql.NullTime) error {
	args := m.Called(ctx, studentID, schoolID, fullName, dateOfBirth)
	return args.Error(0)
}

func (m *mockStore) SoftDeleteStudent(ctx context.Context, studentID, schoolID uuid.UUID) error {
	args := m.Called(ctx, studentID, schoolID)
	return args.Error(0)
}

func (m *mockStore) GetActiveEnrollment(ctx context.Context, studentID, academicYearID uuid.UUID) (*storegen.GetActiveEnrollmentRow, error) {
	args := m.Called(ctx, studentID, academicYearID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*storegen.GetActiveEnrollmentRow), args.Error(1)
}

func (m *mockStore) CreateEnrollment(ctx context.Context, schoolID, studentID, classID, academicYearID uuid.UUID) (*storegen.Enrollment, error) {
	args := m.Called(ctx, schoolID, studentID, classID, academicYearID)
	return args.Get(0).(*storegen.Enrollment), args.Error(1)
}

func (m *mockStore) WithdrawEnrollment(ctx context.Context, studentID, academicYearID uuid.UUID) error {
	args := m.Called(ctx, studentID, academicYearID)
	return args.Error(0)
}

func (m *mockStore) WithdrawAllEnrollmentsForStudent(ctx context.Context, studentID uuid.UUID) error {
	args := m.Called(ctx, studentID)
	return args.Error(0)
}

func (m *mockStore) GetClassByID(ctx context.Context, classID, schoolID uuid.UUID) (*storegen.GetClassByIDRow, error) {
	args := m.Called(ctx, classID, schoolID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*storegen.GetClassByIDRow), args.Error(1)
}

func (m *mockStore) GetAcademicYearByID(ctx context.Context, academicYearID, schoolID uuid.UUID) (*storegen.GetAcademicYearByIDRow, error) {
	args := m.Called(ctx, academicYearID, schoolID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*storegen.GetAcademicYearByIDRow), args.Error(1)
}

func (m *mockStore) GetUserSchoolByID(ctx context.Context, userID, schoolID uuid.UUID) (*storegen.UserSchool, error) {
	args := m.Called(ctx, userID, schoolID)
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

func TestCreateStudent(t *testing.T) {
	t.Run("creates student successfully", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		schoolID := uuid.New()
		ctx := context.Background()

		ms.On("GetStudentByAdmissionNumber", mock.Anything, schoolID, "ADM-001").Return(uuid.Nil, sql.ErrNoRows)
		ms.On("CreateStudent", mock.Anything, schoolID, "ADM-001", "Jane Doe", mock.Anything).Return(&storegen.Student{
			ID:              uuid.New(),
			SchoolID:        schoolID,
			AdmissionNumber: "ADM-001",
			FullName:        "Jane Doe",
			CreatedAt:       time.Now(),
			UpdatedAt:       time.Now(),
		}, nil)

		resp, err := svc.CreateStudent(ctx, schoolID, "ADM-001", "Jane Doe", sql.NullTime{})

		require.NoError(t, err)
		assert.Equal(t, "ADM-001", resp.AdmissionNumber)
		assert.Equal(t, "Jane Doe", resp.FullName)
		ms.AssertExpectations(t)
	})

	t.Run("rejects duplicate admission number", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		schoolID := uuid.New()
		ctx := context.Background()

		ms.On("GetStudentByAdmissionNumber", mock.Anything, schoolID, "ADM-001").Return(uuid.New(), nil)

		_, err := svc.CreateStudent(ctx, schoolID, "ADM-001", "Jane Doe", sql.NullTime{})

		require.Error(t, err)
		assert.Equal(t, apperr.INVALID_REQUEST, err.(*apperr.Error).Code)
		ms.AssertExpectations(t)
	})

	t.Run("returns internal error on store failure", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		schoolID := uuid.New()
		ctx := context.Background()

		ms.On("GetStudentByAdmissionNumber", mock.Anything, schoolID, "ADM-001").Return(uuid.Nil, errors.New("db error"))

		_, err := svc.CreateStudent(ctx, schoolID, "ADM-001", "Jane Doe", sql.NullTime{})

		require.Error(t, err)
		assert.Equal(t, apperr.INTERNAL_ERROR, err.(*apperr.Error).Code)
		ms.AssertExpectations(t)
	})
}

func TestGetStudent(t *testing.T) {
	t.Run("returns student successfully", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		studentID := uuid.New()
		schoolID := uuid.New()
		ctx := context.Background()

		ms.On("GetStudentByID", mock.Anything, studentID, schoolID).Return(&storegen.Student{
			ID:              studentID,
			SchoolID:        schoolID,
			AdmissionNumber: "ADM-001",
			FullName:        "Jane Doe",
			CreatedAt:       time.Now(),
			UpdatedAt:       time.Now(),
		}, nil)

		resp, err := svc.GetStudent(ctx, studentID, schoolID)

		require.NoError(t, err)
		assert.Equal(t, studentID.String(), resp.ID)
		assert.Equal(t, "ADM-001", resp.AdmissionNumber)
		ms.AssertExpectations(t)
	})

	t.Run("returns not found when student does not exist", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		studentID := uuid.New()
		schoolID := uuid.New()
		ctx := context.Background()

		ms.On("GetStudentByID", mock.Anything, studentID, schoolID).Return(nil, sql.ErrNoRows)

		_, err := svc.GetStudent(ctx, studentID, schoolID)

		require.Error(t, err)
		assert.Equal(t, apperr.NOT_FOUND, err.(*apperr.Error).Code)
		ms.AssertExpectations(t)
	})
}

func TestListStudents(t *testing.T) {
	t.Run("returns paginated students", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		schoolID := uuid.New()
		ctx := context.Background()

		ms.On("ListStudents", mock.Anything, schoolID, int32(21), int32(0), "", "", "created_at", "desc").Return([]storegen.Student{
			{
				ID:              uuid.New(),
				SchoolID:        schoolID,
				AdmissionNumber: "ADM-001",
				FullName:        "Jane Doe",
				CreatedAt:       time.Now(),
				UpdatedAt:       time.Now(),
			},
		}, nil)

		resp, err := svc.ListStudents(ctx, schoolID, 20, 0, "", "", "created_at", "desc", time.Time{}, uuid.Nil)

		require.NoError(t, err)
		assert.Len(t, resp.Students, 1)
		assert.Equal(t, "ADM-001", resp.Students[0].AdmissionNumber)
		assert.False(t, resp.HasMore)
		assert.Equal(t, "", resp.NextCursor)
		ms.AssertExpectations(t)
	})
}

func TestUpdateStudent(t *testing.T) {
	t.Run("updates student successfully", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		studentID := uuid.New()
		schoolID := uuid.New()
		ctx := context.Background()

		ms.On("GetStudentByID", mock.Anything, studentID, schoolID).Return(&storegen.Student{
			ID:              studentID,
			SchoolID:        schoolID,
			AdmissionNumber: "ADM-001",
			FullName:        "Jane Doe",
			CreatedAt:       time.Now(),
			UpdatedAt:       time.Now(),
		}, nil)
		ms.On("UpdateStudent", mock.Anything, studentID, schoolID, "Jane Smith", mock.Anything).Return(nil)

		err := svc.UpdateStudent(ctx, studentID, schoolID, "Jane Smith", sql.NullTime{})

		require.NoError(t, err)
		ms.AssertExpectations(t)
	})

	t.Run("returns not found when student does not exist", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		studentID := uuid.New()
		schoolID := uuid.New()
		ctx := context.Background()

		ms.On("GetStudentByID", mock.Anything, studentID, schoolID).Return(nil, sql.ErrNoRows)

		err := svc.UpdateStudent(ctx, studentID, schoolID, "Jane Smith", sql.NullTime{})

		require.Error(t, err)
		assert.Equal(t, apperr.NOT_FOUND, err.(*apperr.Error).Code)
		ms.AssertExpectations(t)
	})
}

func TestDeleteStudent(t *testing.T) {
	t.Run("deletes student successfully", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		studentID := uuid.New()
		schoolID := uuid.New()
		ctx := context.Background()

		ms.On("GetStudentByID", mock.Anything, studentID, schoolID).Return(&storegen.Student{
			ID:              studentID,
			SchoolID:        schoolID,
			AdmissionNumber: "ADM-001",
			FullName:        "Jane Doe",
			CreatedAt:       time.Now(),
			UpdatedAt:       time.Now(),
		}, nil)
		ms.On("WithdrawAllEnrollmentsForStudent", mock.Anything, studentID).Return(nil)
		ms.On("SoftDeleteStudent", mock.Anything, studentID, schoolID).Return(nil)

		err := svc.DeleteStudent(ctx, studentID, schoolID)

		require.NoError(t, err)
		ms.AssertExpectations(t)
	})

	t.Run("returns not found when student does not exist", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		studentID := uuid.New()
		schoolID := uuid.New()
		ctx := context.Background()

		ms.On("GetStudentByID", mock.Anything, studentID, schoolID).Return(nil, sql.ErrNoRows)

		err := svc.DeleteStudent(ctx, studentID, schoolID)

		require.Error(t, err)
		assert.Equal(t, apperr.NOT_FOUND, err.(*apperr.Error).Code)
		ms.AssertExpectations(t)
	})
}

func TestBulkDeleteStudents(t *testing.T) {
	t.Run("deletes multiple students with partial failure", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		schoolID := uuid.New()
		studentID1 := uuid.New()
		studentID2 := uuid.New()
		ctx := context.Background()

		// Student 1: exists, deleted successfully
		ms.On("GetStudentByID", mock.Anything, studentID1, schoolID).Return(&storegen.Student{
			ID:              studentID1,
			SchoolID:        schoolID,
			AdmissionNumber: "ADM-001",
			FullName:        "Jane Doe",
			CreatedAt:       time.Now(),
			UpdatedAt:       time.Now(),
		}, nil)
		ms.On("WithdrawAllEnrollmentsForStudent", mock.Anything, studentID1).Return(nil)
		ms.On("SoftDeleteStudent", mock.Anything, studentID1, schoolID).Return(nil)

		// Student 2: not found
		ms.On("GetStudentByID", mock.Anything, studentID2, schoolID).Return(nil, sql.ErrNoRows)

		resp, err := svc.BulkDeleteStudents(ctx, []uuid.UUID{studentID1, studentID2}, schoolID)

		require.NoError(t, err)
		assert.Contains(t, resp.DeletedIDs, studentID1.String())
		assert.NotContains(t, resp.DeletedIDs, studentID2.String())
		assert.Len(t, resp.Failed, 1)
		assert.Equal(t, studentID2.String(), resp.Failed[0].ID)
		assert.Equal(t, "NOT_FOUND", resp.Failed[0].Code)
		ms.AssertExpectations(t)
	})
}

func TestBulkEnrollStudents(t *testing.T) {
	t.Run("enrolls multiple students successfully", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		schoolID := uuid.New()
		classID := uuid.New()
		academicYearID := uuid.New()
		studentID1 := uuid.New()
		studentID2 := uuid.New()
		ctx := context.Background()

		ms.On("GetClassByID", mock.Anything, classID, schoolID).Return(&storegen.GetClassByIDRow{
			ID:        classID,
			SchoolID:  schoolID,
			ClassName: "Grade 4A",
		}, nil)
		ms.On("GetAcademicYearByID", mock.Anything, academicYearID, schoolID).Return(&storegen.GetAcademicYearByIDRow{
			ID:       academicYearID,
			SchoolID: schoolID,
			Name:     "2024-2025",
		}, nil)

		// Student 1: no active enrollment, enrolled successfully
		ms.On("GetStudentByID", mock.Anything, studentID1, schoolID).Return(&storegen.Student{
			ID:              studentID1,
			SchoolID:        schoolID,
			AdmissionNumber: "ADM-001",
			FullName:        "Jane Doe",
			CreatedAt:       time.Now(),
			UpdatedAt:       time.Now(),
		}, nil)
		ms.On("GetActiveEnrollment", mock.Anything, studentID1, academicYearID).Return(nil, sql.ErrNoRows)
		ms.On("CreateEnrollment", mock.Anything, schoolID, studentID1, classID, academicYearID).Return(&storegen.Enrollment{
			ID:             uuid.New(),
			SchoolID:       schoolID,
			StudentID:      studentID1,
			ClassID:        classID,
			AcademicYearID: academicYearID,
			Status:         "active",
		}, nil)

		// Student 2: already has active enrollment
		ms.On("GetStudentByID", mock.Anything, studentID2, schoolID).Return(&storegen.Student{
			ID:              studentID2,
			SchoolID:        schoolID,
			AdmissionNumber: "ADM-002",
			FullName:        "John Smith",
			CreatedAt:       time.Now(),
			UpdatedAt:       time.Now(),
		}, nil)
		ms.On("GetActiveEnrollment", mock.Anything, studentID2, academicYearID).Return(&storegen.GetActiveEnrollmentRow{
			ID:             uuid.New(),
			StudentID:      studentID2,
			ClassID:        classID,
			AcademicYearID: academicYearID,
			Status:         "active",
		}, nil)

		resp, err := svc.BulkEnrollStudents(ctx, schoolID, []uuid.UUID{studentID1, studentID2}, classID, academicYearID)

		require.NoError(t, err)
		assert.Contains(t, resp.EnrolledIDs, studentID1.String())
		assert.NotContains(t, resp.EnrolledIDs, studentID2.String())
		assert.Len(t, resp.Failed, 1)
		assert.Equal(t, studentID2.String(), resp.Failed[0].ID)
		assert.Equal(t, "ACTIVE_ENROLLMENT_EXISTS", resp.Failed[0].Code)
		ms.AssertExpectations(t)
	})

	t.Run("rejects when class not found", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		schoolID := uuid.New()
		classID := uuid.New()
		academicYearID := uuid.New()
		ctx := context.Background()

		ms.On("GetClassByID", mock.Anything, classID, schoolID).Return(nil, sql.ErrNoRows)

		_, err := svc.BulkEnrollStudents(ctx, schoolID, []uuid.UUID{uuid.New()}, classID, academicYearID)

		require.Error(t, err)
		assert.Equal(t, apperr.INVALID_REQUEST, err.(*apperr.Error).Code)
		ms.AssertExpectations(t)
	})

	t.Run("rejects when academic year not found", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		schoolID := uuid.New()
		classID := uuid.New()
		academicYearID := uuid.New()
		ctx := context.Background()

		ms.On("GetClassByID", mock.Anything, classID, schoolID).Return(&storegen.GetClassByIDRow{
			ID:        classID,
			SchoolID:  schoolID,
			ClassName: "Grade 4A",
		}, nil)
		ms.On("GetAcademicYearByID", mock.Anything, academicYearID, schoolID).Return(nil, sql.ErrNoRows)

		_, err := svc.BulkEnrollStudents(ctx, schoolID, []uuid.UUID{uuid.New()}, classID, academicYearID)

		require.Error(t, err)
		assert.Equal(t, apperr.INVALID_REQUEST, err.(*apperr.Error).Code)
		ms.AssertExpectations(t)
	})
}
