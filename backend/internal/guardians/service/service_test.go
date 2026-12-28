package service

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"somotracker/internal/guardians/store"
	storegen "somotracker/internal/guardians/store/gen"
	"somotracker/internal/platform/apperr"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/logger"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// mockStore implements store.StoreInterface for testing.
type mockStore struct {
	mock.Mock
}

func (m *mockStore) ListGuardians(ctx context.Context, schoolID uuid.UUID, limit, offset int32, search, sortBy, sortOrder, relationships, isEmergencyContacts string) ([]storegen.Guardian, error) {
	args := m.Called(ctx, schoolID, limit, offset, search, sortBy, sortOrder, relationships, isEmergencyContacts)
	return args.Get(0).([]storegen.Guardian), args.Error(1)
}

func (m *mockStore) ListGuardiansCursor(ctx context.Context, schoolID uuid.UUID, limit int32, search, relationships, isEmergencyContacts string, cursorCreatedAt time.Time, cursorID uuid.UUID) ([]storegen.Guardian, error) {
	args := m.Called(ctx, schoolID, limit, search, relationships, isEmergencyContacts, cursorCreatedAt, cursorID)
	return args.Get(0).([]storegen.Guardian), args.Error(1)
}

func (m *mockStore) GetGuardianByID(ctx context.Context, guardianID, schoolID uuid.UUID) (*storegen.Guardian, error) {
	args := m.Called(ctx, guardianID, schoolID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*storegen.Guardian), args.Error(1)
}

func (m *mockStore) GetGuardianByPhone(ctx context.Context, schoolID uuid.UUID, phone string) (uuid.UUID, error) {
	args := m.Called(ctx, schoolID, phone)
	return args.Get(0).(uuid.UUID), args.Error(1)
}

func (m *mockStore) CreateGuardian(ctx context.Context, schoolID uuid.UUID, fullName, phone, email, relationship, address string, isEmergencyContact bool) (*storegen.Guardian, error) {
	args := m.Called(ctx, schoolID, fullName, phone, email, relationship, address, isEmergencyContact)
	return args.Get(0).(*storegen.Guardian), args.Error(1)
}

func (m *mockStore) UpdateGuardian(ctx context.Context, guardianID, schoolID uuid.UUID, fullName, phone, email, relationship, address string, isEmergencyContact bool) error {
	args := m.Called(ctx, guardianID, schoolID, fullName, phone, email, relationship, address, isEmergencyContact)
	return args.Error(0)
}

func (m *mockStore) SoftDeleteGuardian(ctx context.Context, guardianID, schoolID uuid.UUID) error {
	args := m.Called(ctx, guardianID, schoolID)
	return args.Error(0)
}

func (m *mockStore) ListStudentGuardians(ctx context.Context, studentID uuid.UUID) ([]storegen.ListStudentGuardiansRow, error) {
	args := m.Called(ctx, studentID)
	return args.Get(0).([]storegen.ListStudentGuardiansRow), args.Error(1)
}

func (m *mockStore) CreateStudentGuardian(ctx context.Context, studentID, guardianID uuid.UUID, isPrimary bool) (*storegen.CreateStudentGuardianRow, error) {
	args := m.Called(ctx, studentID, guardianID, isPrimary)
	return args.Get(0).(*storegen.CreateStudentGuardianRow), args.Error(1)
}

func (m *mockStore) GetStudentGuardianLink(ctx context.Context, studentID, guardianID uuid.UUID) (*storegen.GetStudentGuardianLinkRow, error) {
	args := m.Called(ctx, studentID, guardianID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*storegen.GetStudentGuardianLinkRow), args.Error(1)
}

func (m *mockStore) DeleteStudentGuardian(ctx context.Context, linkID uuid.UUID) error {
	args := m.Called(ctx, linkID)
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

func TestCreateGuardian(t *testing.T) {
	t.Run("creates guardian successfully", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		schoolID := uuid.New()
		ctx := context.Background()

		ms.On("GetGuardianByPhone", mock.Anything, schoolID, "+254700123456").Return(uuid.Nil, sql.ErrNoRows)
		ms.On("CreateGuardian", mock.Anything, schoolID, "Jane Doe", "+254700123456", "jane.doe@example.com", "mother", "Nairobi, Kenya", false).Return(&storegen.Guardian{
			ID:                 uuid.New(),
			SchoolID:           schoolID,
			FullName:           "Jane Doe",
			Phone:              "+254700123456",
			Email:              sql.NullString{String: "jane.doe@example.com", Valid: true},
			Relationship:       "mother",
			Address:            sql.NullString{String: "Nairobi, Kenya", Valid: true},
			IsEmergencyContact: false,
			CreatedAt:          time.Now(),
			UpdatedAt:          time.Now(),
		}, nil)

		resp, err := svc.CreateGuardian(ctx, schoolID, "Jane Doe", "+254700123456", "jane.doe@example.com", "mother", "Nairobi, Kenya", false)

		require.NoError(t, err)
		assert.Equal(t, "Jane Doe", resp.FullName)
		assert.Equal(t, "+254700123456", resp.Phone)
		ms.AssertExpectations(t)
	})

	t.Run("rejects duplicate phone number", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		schoolID := uuid.New()
		ctx := context.Background()

		ms.On("GetGuardianByPhone", mock.Anything, schoolID, "+254700123456").Return(uuid.New(), nil)

		_, err := svc.CreateGuardian(ctx, schoolID, "Jane Doe", "+254700123456", "", "mother", "", false)

		require.Error(t, err)
		assert.Equal(t, apperr.INVALID_REQUEST, err.(*apperr.Error).Code)
		ms.AssertExpectations(t)
	})

	t.Run("returns internal error on store failure", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		schoolID := uuid.New()
		ctx := context.Background()

		ms.On("GetGuardianByPhone", mock.Anything, schoolID, "+254700123456").Return(uuid.Nil, errors.New("db error"))

		_, err := svc.CreateGuardian(ctx, schoolID, "Jane Doe", "+254700123456", "", "mother", "", false)

		require.Error(t, err)
		assert.Equal(t, apperr.INTERNAL_ERROR, err.(*apperr.Error).Code)
		ms.AssertExpectations(t)
	})
}

func TestGetGuardian(t *testing.T) {
	t.Run("returns guardian successfully", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		guardianID := uuid.New()
		schoolID := uuid.New()
		ctx := context.Background()

		ms.On("GetGuardianByID", mock.Anything, guardianID, schoolID).Return(&storegen.Guardian{
			ID:                 guardianID,
			SchoolID:           schoolID,
			FullName:           "Jane Doe",
			Phone:              "+254700123456",
			Email:              sql.NullString{String: "jane.doe@example.com", Valid: true},
			Relationship:       "mother",
			Address:            sql.NullString{String: "Nairobi, Kenya", Valid: true},
			IsEmergencyContact: false,
			CreatedAt:          time.Now(),
			UpdatedAt:          time.Now(),
		}, nil)

		resp, err := svc.GetGuardian(ctx, guardianID, schoolID)

		require.NoError(t, err)
		assert.Equal(t, guardianID.String(), resp.ID)
		assert.Equal(t, "+254700123456", resp.Phone)
		ms.AssertExpectations(t)
	})

	t.Run("returns not found when guardian does not exist", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		guardianID := uuid.New()
		schoolID := uuid.New()
		ctx := context.Background()

		ms.On("GetGuardianByID", mock.Anything, guardianID, schoolID).Return(nil, sql.ErrNoRows)

		_, err := svc.GetGuardian(ctx, guardianID, schoolID)

		require.Error(t, err)
		assert.Equal(t, apperr.NOT_FOUND, err.(*apperr.Error).Code)
		ms.AssertExpectations(t)
	})
}

func TestListGuardians(t *testing.T) {
	t.Run("returns paginated guardians", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		schoolID := uuid.New()
		ctx := context.Background()

		ms.On("ListGuardians", ctx, schoolID, int32(21), int32(0), "", "created_at", "desc", "", "", mock.Anything, mock.Anything).Return([]storegen.Guardian{
			{
				ID:                 uuid.New(),
				SchoolID:           schoolID,
				FullName:           "Jane Doe",
				Phone:              "+254700123456",
				Email:              sql.NullString{String: "jane.doe@example.com", Valid: true},
				Relationship:       "mother",
				Address:            sql.NullString{String: "Nairobi, Kenya", Valid: true},
				IsEmergencyContact: false,
				CreatedAt:          time.Now(),
				UpdatedAt:          time.Now(),
			},
		}, nil)

		resp, err := svc.ListGuardians(ctx, schoolID, int32(20), int32(0), "", "created_at", "desc", "", "", time.Time{}, uuid.Nil)

		require.NoError(t, err)
		assert.Len(t, resp.Guardians, 1)
		assert.Equal(t, "+254700123456", resp.Guardians[0].Phone)
		ms.AssertExpectations(t)
	})
}

func TestUpdateGuardian(t *testing.T) {
	t.Run("updates guardian successfully", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		guardianID := uuid.New()
		schoolID := uuid.New()
		ctx := context.Background()

		ms.On("GetGuardianByID", mock.Anything, guardianID, schoolID).Return(&storegen.Guardian{
			ID:                 guardianID,
			SchoolID:           schoolID,
			FullName:           "Jane Doe",
			Phone:              "+254700123456",
			Email:              sql.NullString{String: "jane.doe@example.com", Valid: true},
			Relationship:       "mother",
			Address:            sql.NullString{String: "Nairobi, Kenya", Valid: true},
			IsEmergencyContact: false,
			CreatedAt:          time.Now(),
			UpdatedAt:          time.Now(),
		}, nil)
		ms.On("UpdateGuardian", mock.Anything, guardianID, schoolID, "Jane Smith", "+254700123456", "jane.smith@example.com", "mother", "Nairobi, Kenya", false).Return(nil)

		err := svc.UpdateGuardian(ctx, guardianID, schoolID, "Jane Smith", "+254700123456", "jane.smith@example.com", "mother", "Nairobi, Kenya", false)

		require.NoError(t, err)
		ms.AssertExpectations(t)
	})

	t.Run("returns not found when guardian does not exist", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		guardianID := uuid.New()
		schoolID := uuid.New()
		ctx := context.Background()

		ms.On("GetGuardianByID", mock.Anything, guardianID, schoolID).Return(nil, sql.ErrNoRows)

		err := svc.UpdateGuardian(ctx, guardianID, schoolID, "Jane Smith", "+254700123456", "jane.smith@example.com", "mother", "Nairobi, Kenya", false)

		require.Error(t, err)
		assert.Equal(t, apperr.NOT_FOUND, err.(*apperr.Error).Code)
		ms.AssertExpectations(t)
	})
}

func TestDeleteGuardian(t *testing.T) {
	t.Run("deletes guardian successfully", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		guardianID := uuid.New()
		schoolID := uuid.New()
		ctx := context.Background()

		ms.On("GetGuardianByID", mock.Anything, guardianID, schoolID).Return(&storegen.Guardian{
			ID:                 guardianID,
			SchoolID:           schoolID,
			FullName:           "Jane Doe",
			Phone:              "+254700123456",
			Email:              sql.NullString{String: "jane.doe@example.com", Valid: true},
			Relationship:       "mother",
			Address:            sql.NullString{String: "Nairobi, Kenya", Valid: true},
			IsEmergencyContact: false,
			CreatedAt:          time.Now(),
			UpdatedAt:          time.Now(),
		}, nil)
		ms.On("SoftDeleteGuardian", mock.Anything, guardianID, schoolID).Return(nil)

		err := svc.DeleteGuardian(ctx, guardianID, schoolID)

		require.NoError(t, err)
		ms.AssertExpectations(t)
	})

	t.Run("returns not found when guardian does not exist", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		guardianID := uuid.New()
		schoolID := uuid.New()
		ctx := context.Background()

		ms.On("GetGuardianByID", mock.Anything, guardianID, schoolID).Return(nil, sql.ErrNoRows)

		err := svc.DeleteGuardian(ctx, guardianID, schoolID)

		require.Error(t, err)
		assert.Equal(t, apperr.NOT_FOUND, err.(*apperr.Error).Code)
		ms.AssertExpectations(t)
	})
}

func TestCreateStudentGuardian(t *testing.T) {
	t.Run("creates student-guardian link successfully", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		studentID := uuid.New()
		guardianID := uuid.New()
		ctx := context.Background()

		ms.On("GetStudentGuardianLink", mock.Anything, studentID, guardianID).Return(nil, sql.ErrNoRows)
		ms.On("CreateStudentGuardian", mock.Anything, studentID, guardianID, true).Return(&storegen.CreateStudentGuardianRow{
			ID:         uuid.New(),
			StudentID:  studentID,
			GuardianID: guardianID,
			IsPrimary:  true,
			CreatedAt:  time.Now(),
			UpdatedAt:  time.Now(),
		}, nil)

		resp, err := svc.CreateStudentGuardian(ctx, studentID, guardianID, true)

		require.NoError(t, err)
		assert.Equal(t, studentID.String(), resp.StudentID)
		assert.Equal(t, guardianID.String(), resp.GuardianID)
		assert.True(t, resp.IsPrimary)
		ms.AssertExpectations(t)
	})

	t.Run("rejects duplicate student-guardian link", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		studentID := uuid.New()
		guardianID := uuid.New()
		ctx := context.Background()

		ms.On("GetStudentGuardianLink", mock.Anything, studentID, guardianID).Return(&storegen.GetStudentGuardianLinkRow{
			ID:         uuid.New(),
			StudentID:  studentID,
			GuardianID: guardianID,
			IsPrimary:  false,
			CreatedAt:  time.Now(),
			UpdatedAt:  time.Now(),
		}, nil)

		_, err := svc.CreateStudentGuardian(ctx, studentID, guardianID, false)

		require.Error(t, err)
		assert.Equal(t, apperr.INVALID_REQUEST, err.(*apperr.Error).Code)
		ms.AssertExpectations(t)
	})
}

func TestDeleteStudentGuardian(t *testing.T) {
	t.Run("deletes student-guardian link successfully", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		linkID := uuid.New()
		ctx := context.Background()

		ms.On("DeleteStudentGuardian", mock.Anything, linkID).Return(nil)

		err := svc.DeleteStudentGuardian(ctx, linkID)

		require.NoError(t, err)
		ms.AssertExpectations(t)
	})
}
