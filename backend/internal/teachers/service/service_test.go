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
	"somotracker/internal/teachers/store"
	storegen "somotracker/internal/teachers/store/gen"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// mockStore implements store.StoreInterface for testing.
type mockStore struct {
	mock.Mock
}

func (m *mockStore) ListTeachers(ctx context.Context, schoolID uuid.UUID, limit, offset int32, search, sortBy, sortOrder string) ([]storegen.Teacher, error) {
	args := m.Called(ctx, schoolID, limit, offset, search, sortBy, sortOrder)
	return args.Get(0).([]storegen.Teacher), args.Error(1)
}

func (m *mockStore) ListTeachersCursor(ctx context.Context, schoolID uuid.UUID, limit int32, search string, cursorCreatedAt time.Time, cursorID uuid.UUID) ([]storegen.Teacher, error) {
	args := m.Called(ctx, schoolID, limit, search, cursorCreatedAt, cursorID)
	return args.Get(0).([]storegen.Teacher), args.Error(1)
}

func (m *mockStore) GetTeacherByID(ctx context.Context, teacherID, schoolID uuid.UUID) (*storegen.Teacher, error) {
	args := m.Called(ctx, teacherID, schoolID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*storegen.Teacher), args.Error(1)
}

func (m *mockStore) GetTeacherByEmployeeNumber(ctx context.Context, schoolID uuid.UUID, employeeNumber string) (uuid.UUID, error) {
	args := m.Called(ctx, schoolID, employeeNumber)
	return args.Get(0).(uuid.UUID), args.Error(1)
}

func (m *mockStore) CreateTeacher(ctx context.Context, schoolID uuid.UUID, employeeNumber, fullName string) (*storegen.Teacher, error) {
	args := m.Called(ctx, schoolID, employeeNumber, fullName)
	return args.Get(0).(*storegen.Teacher), args.Error(1)
}

func (m *mockStore) UpdateTeacher(ctx context.Context, teacherID, schoolID uuid.UUID, employeeNumber, fullName string) error {
	args := m.Called(ctx, teacherID, schoolID, employeeNumber, fullName)
	return args.Error(0)
}

func (m *mockStore) SoftDeleteTeacher(ctx context.Context, teacherID, schoolID uuid.UUID) error {
	args := m.Called(ctx, teacherID, schoolID)
	return args.Error(0)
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

func TestCreateTeacher(t *testing.T) {
	t.Run("creates teacher successfully", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		schoolID := uuid.New()
		ctx := context.Background()

		ms.On("GetTeacherByEmployeeNumber", mock.Anything, schoolID, "TCH-001").Return(uuid.Nil, sql.ErrNoRows)
		ms.On("CreateTeacher", mock.Anything, schoolID, "TCH-001", "Jane Doe").Return(&storegen.Teacher{
			ID:             uuid.New(),
			SchoolID:       schoolID,
			EmployeeNumber: "TCH-001",
			FullName:       "Jane Doe",
			CreatedAt:      time.Now(),
			UpdatedAt:      time.Now(),
		}, nil)

		resp, err := svc.CreateTeacher(ctx, schoolID, "TCH-001", "Jane Doe")

		require.NoError(t, err)
		assert.Equal(t, "TCH-001", resp.EmployeeNumber)
		assert.Equal(t, "Jane Doe", resp.FullName)
		ms.AssertExpectations(t)
	})

	t.Run("rejects duplicate employee number", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		schoolID := uuid.New()
		ctx := context.Background()

		ms.On("GetTeacherByEmployeeNumber", mock.Anything, schoolID, "TCH-001").Return(uuid.New(), nil)

		_, err := svc.CreateTeacher(ctx, schoolID, "TCH-001", "Jane Doe")

		require.Error(t, err)
		assert.Equal(t, apperr.INVALID_REQUEST, err.(*apperr.Error).Code)
		ms.AssertExpectations(t)
	})

	t.Run("returns internal error on store failure", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		schoolID := uuid.New()
		ctx := context.Background()

		ms.On("GetTeacherByEmployeeNumber", mock.Anything, schoolID, "TCH-001").Return(uuid.Nil, errors.New("db error"))

		_, err := svc.CreateTeacher(ctx, schoolID, "TCH-001", "Jane Doe")

		require.Error(t, err)
		assert.Equal(t, apperr.INTERNAL_ERROR, err.(*apperr.Error).Code)
		ms.AssertExpectations(t)
	})
}

func TestGetTeacher(t *testing.T) {
	t.Run("returns teacher successfully", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		teacherID := uuid.New()
		schoolID := uuid.New()
		ctx := context.Background()

		ms.On("GetTeacherByID", mock.Anything, teacherID, schoolID).Return(&storegen.Teacher{
			ID:             teacherID,
			SchoolID:       schoolID,
			EmployeeNumber: "TCH-001",
			FullName:       "Jane Doe",
			CreatedAt:      time.Now(),
			UpdatedAt:      time.Now(),
		}, nil)

		resp, err := svc.GetTeacher(ctx, teacherID, schoolID)

		require.NoError(t, err)
		assert.Equal(t, teacherID.String(), resp.ID)
		assert.Equal(t, "TCH-001", resp.EmployeeNumber)
		ms.AssertExpectations(t)
	})

	t.Run("returns not found when teacher does not exist", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		teacherID := uuid.New()
		schoolID := uuid.New()
		ctx := context.Background()

		ms.On("GetTeacherByID", mock.Anything, teacherID, schoolID).Return(nil, sql.ErrNoRows)

		_, err := svc.GetTeacher(ctx, teacherID, schoolID)

		require.Error(t, err)
		assert.Equal(t, apperr.NOT_FOUND, err.(*apperr.Error).Code)
		ms.AssertExpectations(t)
	})
}

func TestListTeachers(t *testing.T) {
	t.Run("returns paginated teachers", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		schoolID := uuid.New()
		ctx := context.Background()

		ms.On("ListTeachers", ctx, schoolID, int32(21), int32(0), "", "created_at", "desc", mock.Anything, mock.Anything).Return([]storegen.Teacher{
			{
				ID:             uuid.New(),
				SchoolID:       schoolID,
				EmployeeNumber: "TCH-001",
				FullName:       "Jane Doe",
				CreatedAt:      time.Now(),
				UpdatedAt:      time.Now(),
			},
		}, nil)

		resp, err := svc.ListTeachers(ctx, schoolID, int32(20), int32(0), "", "created_at", "desc", time.Time{}, uuid.Nil)

		require.NoError(t, err)
		assert.Len(t, resp.Teachers, 1)
		assert.Equal(t, "TCH-001", resp.Teachers[0].EmployeeNumber)
		ms.AssertExpectations(t)
	})
}

func TestUpdateTeacher(t *testing.T) {
	t.Run("updates teacher successfully", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		teacherID := uuid.New()
		schoolID := uuid.New()
		ctx := context.Background()

		ms.On("GetTeacherByID", mock.Anything, teacherID, schoolID).Return(&storegen.Teacher{
			ID:             teacherID,
			SchoolID:       schoolID,
			EmployeeNumber: "TCH-001",
			FullName:       "Jane Doe",
			CreatedAt:      time.Now(),
			UpdatedAt:      time.Now(),
		}, nil)
		ms.On("UpdateTeacher", mock.Anything, teacherID, schoolID, "TCH-002", "Jane Smith").Return(nil)

		err := svc.UpdateTeacher(ctx, teacherID, schoolID, "TCH-002", "Jane Smith")

		require.NoError(t, err)
		ms.AssertExpectations(t)
	})

	t.Run("returns not found when teacher does not exist", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		teacherID := uuid.New()
		schoolID := uuid.New()
		ctx := context.Background()

		ms.On("GetTeacherByID", mock.Anything, teacherID, schoolID).Return(nil, sql.ErrNoRows)

		err := svc.UpdateTeacher(ctx, teacherID, schoolID, "TCH-002", "Jane Smith")

		require.Error(t, err)
		assert.Equal(t, apperr.NOT_FOUND, err.(*apperr.Error).Code)
		ms.AssertExpectations(t)
	})
}

func TestDeleteTeacher(t *testing.T) {
	t.Run("deletes teacher successfully", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		teacherID := uuid.New()
		schoolID := uuid.New()
		ctx := context.Background()

		ms.On("GetTeacherByID", mock.Anything, teacherID, schoolID).Return(&storegen.Teacher{
			ID:             teacherID,
			SchoolID:       schoolID,
			EmployeeNumber: "TCH-001",
			FullName:       "Jane Doe",
			CreatedAt:      time.Now(),
			UpdatedAt:      time.Now(),
		}, nil)
		ms.On("SoftDeleteTeacher", mock.Anything, teacherID, schoolID).Return(nil)

		err := svc.DeleteTeacher(ctx, teacherID, schoolID)

		require.NoError(t, err)
		ms.AssertExpectations(t)
	})

	t.Run("returns not found when teacher does not exist", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		teacherID := uuid.New()
		schoolID := uuid.New()
		ctx := context.Background()

		ms.On("GetTeacherByID", mock.Anything, teacherID, schoolID).Return(nil, sql.ErrNoRows)

		err := svc.DeleteTeacher(ctx, teacherID, schoolID)

		require.Error(t, err)
		assert.Equal(t, apperr.NOT_FOUND, err.(*apperr.Error).Code)
		ms.AssertExpectations(t)
	})
}
