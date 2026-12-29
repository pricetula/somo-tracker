package service

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"somotracker/internal/platform/apperr"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/logger"
	"somotracker/internal/attendance/store"
	storegen "somotracker/internal/attendance/store/gen"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// mockStore implements store.StoreInterface for testing.
type mockStore struct {
	mock.Mock
}

func (m *mockStore) ListAttendance(ctx context.Context, schoolID uuid.UUID, classID, studentID, academicYearID *uuid.UUID, attendanceDate, startDate, endDate *string, limit, offset int32) ([]storegen.ListAttendanceRow, error) {
	args := m.Called(ctx, schoolID, classID, studentID, academicYearID, attendanceDate, startDate, endDate, limit, offset)
	return args.Get(0).([]storegen.ListAttendanceRow), args.Error(1)
}

func (m *mockStore) GetAttendanceByDate(ctx context.Context, schoolID uuid.UUID, attendanceDate string) ([]storegen.GetAttendanceByDateRow, error) {
	args := m.Called(ctx, schoolID, attendanceDate)
	return args.Get(0).([]storegen.GetAttendanceByDateRow), args.Error(1)
}

func (m *mockStore) GetAttendanceByStudent(ctx context.Context, schoolID, studentID uuid.UUID, startDate, endDate *string) ([]storegen.GetAttendanceByStudentRow, error) {
	args := m.Called(ctx, schoolID, studentID, startDate, endDate)
	return args.Get(0).([]storegen.GetAttendanceByStudentRow), args.Error(1)
}

func (m *mockStore) GetAttendanceByID(ctx context.Context, id, schoolID uuid.UUID) (*storegen.GetAttendanceByIDRow, error) {
	args := m.Called(ctx, id, schoolID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*storegen.GetAttendanceByIDRow), args.Error(1)
}

func (m *mockStore) CreateAttendance(ctx context.Context, schoolID, studentID, classID, academicYearID, termID, recordedByTeacherID uuid.UUID, attendanceDate string, status string) (*storegen.CreateAttendanceRow, error) {
	args := m.Called(ctx, schoolID, studentID, classID, academicYearID, termID, recordedByTeacherID, attendanceDate, status)
	return args.Get(0).(*storegen.CreateAttendanceRow), args.Error(1)
}

func (m *mockStore) UpdateAttendance(ctx context.Context, id, schoolID uuid.UUID, status string) error {
	args := m.Called(ctx, id, schoolID, status)
	return args.Error(0)
}

func (m *mockStore) UpsertAttendance(ctx context.Context, schoolID, studentID, classID, academicYearID, termID, recordedByTeacherID uuid.UUID, attendanceDate string, status string) (*storegen.UpsertAttendanceRow, error) {
	args := m.Called(ctx, schoolID, studentID, classID, academicYearID, termID, recordedByTeacherID, attendanceDate, status)
	return args.Get(0).(*storegen.UpsertAttendanceRow), args.Error(1)
}

func (m *mockStore) CheckTeacherAssignedToClass(ctx context.Context, teacherID, classID, schoolID uuid.UUID) (bool, error) {
	args := m.Called(ctx, teacherID, classID, schoolID)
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
	testSchoolID       = uuid.MustParse("11111111-1111-1111-1111-111111111111")
	testClassID        = uuid.MustParse("22222222-2222-2222-2222-222222222222")
	testStudentID      = uuid.MustParse("33333333-3333-3333-3333-333333333333")
	testAcademicYearID = uuid.MustParse("44444444-4444-4444-4444-444444444444")
	testTermID         = uuid.MustParse("55555555-5555-5555-5555-555555555555")
	testTeacherID      = uuid.MustParse("66666666-6666-6666-6666-666666666666")
	testAttendanceID   = uuid.MustParse("77777777-7777-7777-7777-777777777777")
)

func TestRecordAttendance(t *testing.T) {
	t.Run("records attendance when teacher is assigned to class", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		ms.On("CheckTeacherAssignedToClass", mock.Anything, testTeacherID, testClassID, testSchoolID).Return(true, nil)
		ms.On("UpsertAttendance", mock.Anything, testSchoolID, testStudentID, testClassID, testAcademicYearID, testTermID, testTeacherID, "2024-01-15", "present").Return(&storegen.UpsertAttendanceRow{
			ID:                   testAttendanceID,
			SchoolID:             testSchoolID,
			StudentID:            testStudentID,
			ClassID:              testClassID,
			AcademicYearID:       testAcademicYearID,
			TermID:               testTermID,
			AttendanceDate:       time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC),
			Status:               "present",
			RecordedByTeacherID:  testTeacherID,
			RecordedAt:           time.Now(),
			UpdatedAt:            time.Now(),
		}, nil)

		resp, err := svc.RecordAttendance(ctx, testSchoolID, testStudentID, testClassID, testAcademicYearID, testTermID, testTeacherID, "2024-01-15", "present")

		require.NoError(t, err)
		assert.Equal(t, "present", resp.Status)
		assert.Equal(t, "2024-01-15", resp.AttendanceDate)
		assert.Equal(t, testTermID.String(), resp.TermID)
	})

	t.Run("rejects when teacher is not assigned to class", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		ms.On("CheckTeacherAssignedToClass", mock.Anything, testTeacherID, testClassID, testSchoolID).Return(false, nil)

		_, err := svc.RecordAttendance(ctx, testSchoolID, testStudentID, testClassID, testAcademicYearID, testTermID, testTeacherID, "2024-01-15", "present")
		require.Error(t, err)
		assert.True(t, apperr.IsCode(err, apperr.FORBIDDEN))
		assert.Contains(t, err.Error(), "not assigned to this class")
	})

	t.Run("rejects invalid status", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		_, err := svc.RecordAttendance(ctx, testSchoolID, testStudentID, testClassID, testAcademicYearID, testTermID, testTeacherID, "2024-01-15", "latee")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "one of")
	})

	t.Run("rejects future date", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		futureDate := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
		_, err := svc.RecordAttendance(ctx, testSchoolID, testStudentID, testClassID, testAcademicYearID, testTermID, testTeacherID, futureDate, "present")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "cannot be in the future")
	})

	t.Run("rejects invalid date format", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		_, err := svc.RecordAttendance(ctx, testSchoolID, testStudentID, testClassID, testAcademicYearID, testTermID, testTeacherID, "not-a-date", "present")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "attendance_date")
	})

	t.Run("defaults to today when no date provided", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		ms.On("CheckTeacherAssignedToClass", mock.Anything, testTeacherID, testClassID, testSchoolID).Return(true, nil)
		ms.On("UpsertAttendance", mock.Anything, testSchoolID, testStudentID, testClassID, testAcademicYearID, testTermID, testTeacherID, mock.Anything, "absent").Return(&storegen.UpsertAttendanceRow{
			ID:                   testAttendanceID,
			SchoolID:             testSchoolID,
			StudentID:            testStudentID,
			ClassID:              testClassID,
			AcademicYearID:       testAcademicYearID,
			TermID:               testTermID,
			AttendanceDate:       time.Now().Truncate(24 * time.Hour),
			Status:               "absent",
			RecordedByTeacherID:  testTeacherID,
			RecordedAt:           time.Now(),
			UpdatedAt:            time.Now(),
		}, nil)

		resp, err := svc.RecordAttendance(ctx, testSchoolID, testStudentID, testClassID, testAcademicYearID, testTermID, testTeacherID, "", "absent")
		require.NoError(t, err)
		// Date may differ by a day if run near midnight; accept today or yesterday.
		parsed, err := time.Parse("2006-01-02", resp.AttendanceDate)
		require.NoError(t, err)
		now := time.Now().Truncate(24 * time.Hour)
		assert.True(t, parsed.Equal(now) || parsed.Equal(now.AddDate(0, 0, -1)), "attendance date %s not today or yesterday", resp.AttendanceDate)
	})

	t.Run("upserts on duplicate student + date", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		ms.On("CheckTeacherAssignedToClass", mock.Anything, testTeacherID, testClassID, testSchoolID).Return(true, nil)
		ms.On("UpsertAttendance", mock.Anything, testSchoolID, testStudentID, testClassID, testAcademicYearID, testTermID, testTeacherID, "2024-01-15", "present").Return(&storegen.UpsertAttendanceRow{
			ID:                   testAttendanceID,
			SchoolID:             testSchoolID,
			StudentID:            testStudentID,
			ClassID:              testClassID,
			AcademicYearID:       testAcademicYearID,
			TermID:               testTermID,
			AttendanceDate:       time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC),
			Status:               "present",
			RecordedByTeacherID:  testTeacherID,
			RecordedAt:           time.Now(),
			UpdatedAt:            time.Now(),
		}, nil)
		ms.On("UpsertAttendance", mock.Anything, testSchoolID, testStudentID, testClassID, testAcademicYearID, testTermID, testTeacherID, "2024-01-15", "absent").Return(&storegen.UpsertAttendanceRow{
			ID:                   testAttendanceID,
			SchoolID:             testSchoolID,
			StudentID:            testStudentID,
			ClassID:              testClassID,
			AcademicYearID:       testAcademicYearID,
			TermID:               testTermID,
			AttendanceDate:       time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC),
			Status:               "absent",
			RecordedByTeacherID:  testTeacherID,
			RecordedAt:           time.Now(),
			UpdatedAt:            time.Now(),
		}, nil)

		// First record
		_, err := svc.RecordAttendance(ctx, testSchoolID, testStudentID, testClassID, testAcademicYearID, testTermID, testTeacherID, "2024-01-15", "present")
		require.NoError(t, err)

		// Re-record (upsert)
		resp, err := svc.RecordAttendance(ctx, testSchoolID, testStudentID, testClassID, testAcademicYearID, testTermID, testTeacherID, "2024-01-15", "absent")
		require.NoError(t, err)
		assert.Equal(t, "absent", resp.Status)
	})
}

func TestListAttendance(t *testing.T) {
	t.Run("returns paginated attendance records", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		ms.On("ListAttendance", mock.Anything, testSchoolID, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, int32(10), int32(0)).Return([]storegen.ListAttendanceRow{
			{ID: testAttendanceID, SchoolID: testSchoolID, StudentID: testStudentID, Status: "present"},
		}, nil)

		resp, err := svc.ListAttendance(ctx, testSchoolID, nil, nil, nil, nil, nil, nil, 10, 0)
		require.NoError(t, err)
		assert.Len(t, resp.Records, 1)
		assert.Equal(t, "present", resp.Records[0].Status)
	})
}

func TestGetAttendanceByDate(t *testing.T) {
	t.Run("returns attendance records for a date", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		ms.On("GetAttendanceByDate", mock.Anything, testSchoolID, "2024-01-15").Return([]storegen.GetAttendanceByDateRow{
			{ID: testAttendanceID, SchoolID: testSchoolID, StudentID: testStudentID, Status: "present"},
		}, nil)

		resp, err := svc.GetAttendanceByDate(ctx, testSchoolID, "2024-01-15")
		require.NoError(t, err)
		assert.Len(t, resp.Records, 1)
		assert.Equal(t, "present", resp.Records[0].Status)
	})
}

func TestGetAttendanceByStudent(t *testing.T) {
	t.Run("returns attendance history for a student", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		ms.On("GetAttendanceByStudent", mock.Anything, testSchoolID, testStudentID, mock.Anything, mock.Anything).Return([]storegen.GetAttendanceByStudentRow{
			{ID: testAttendanceID, SchoolID: testSchoolID, StudentID: testStudentID, Status: "absent"},
		}, nil)

		resp, err := svc.GetAttendanceByStudent(ctx, testSchoolID, testStudentID, nil, nil)
		require.NoError(t, err)
		assert.Len(t, resp.Records, 1)
		assert.Equal(t, "absent", resp.Records[0].Status)
	})
}

func TestGetAttendance(t *testing.T) {
	t.Run("returns attendance record when it exists", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		ms.On("GetAttendanceByID", mock.Anything, testAttendanceID, testSchoolID).Return(&storegen.GetAttendanceByIDRow{
			ID:           testAttendanceID,
			SchoolID:     testSchoolID,
			Status:       "present",
		}, nil)

		resp, err := svc.GetAttendance(ctx, testAttendanceID, testSchoolID)
		require.NoError(t, err)
		assert.Equal(t, "present", resp.Status)
	})

	t.Run("returns not found when attendance does not exist", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		ms.On("GetAttendanceByID", mock.Anything, testAttendanceID, testSchoolID).Return(nil, sql.ErrNoRows)

		_, err := svc.GetAttendance(ctx, testAttendanceID, testSchoolID)
		require.Error(t, err)
		assert.True(t, apperr.IsCode(err, apperr.NOT_FOUND))
	})
}

func TestUpdateAttendance(t *testing.T) {
	t.Run("allows recording teacher to update", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		ms.On("GetAttendanceByID", mock.Anything, testAttendanceID, testSchoolID).Return(&storegen.GetAttendanceByIDRow{
			ID:                   testAttendanceID,
			SchoolID:             testSchoolID,
			Status:               "present",
			RecordedByTeacherID:  testTeacherID,
		}, nil).Once()
		ms.On("UpdateAttendance", mock.Anything, testAttendanceID, testSchoolID, "absent").Return(nil)
		ms.On("GetAttendanceByID", mock.Anything, testAttendanceID, testSchoolID).Return(&storegen.GetAttendanceByIDRow{
			ID:                   testAttendanceID,
			SchoolID:             testSchoolID,
			Status:               "absent",
			RecordedByTeacherID:  testTeacherID,
		}, nil)

		resp, err := svc.UpdateAttendance(ctx, testAttendanceID, testSchoolID, testTeacherID, "absent")
		require.NoError(t, err)
		assert.Equal(t, "absent", resp.Status)
	})

	t.Run("forbids non-recording teacher from updating", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()
		otherTeacher := uuid.MustParse("99999999-9999-9999-9999-999999999999")

		ms.On("GetAttendanceByID", mock.Anything, testAttendanceID, testSchoolID).Return(&storegen.GetAttendanceByIDRow{
			ID:                   testAttendanceID,
			SchoolID:             testSchoolID,
			RecordedByTeacherID:  testTeacherID,
		}, nil)

		_, err := svc.UpdateAttendance(ctx, testAttendanceID, testSchoolID, otherTeacher, "absent")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "only the recording teacher")
	})

	t.Run("rejects invalid status on update", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		ms.On("GetAttendanceByID", mock.Anything, testAttendanceID, testSchoolID).Return(&storegen.GetAttendanceByIDRow{
			ID:                   testAttendanceID,
			SchoolID:             testSchoolID,
			RecordedByTeacherID:  testTeacherID,
		}, nil)

		_, err := svc.UpdateAttendance(ctx, testAttendanceID, testSchoolID, testTeacherID, "latee")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "one of")
	})

	t.Run("returns not found when attendance does not exist", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ctx := context.Background()

		ms.On("GetAttendanceByID", mock.Anything, testAttendanceID, testSchoolID).Return(nil, sql.ErrNoRows)

		_, err := svc.UpdateAttendance(ctx, testAttendanceID, testSchoolID, testTeacherID, "absent")
		require.Error(t, err)
		assert.True(t, apperr.IsCode(err, apperr.NOT_FOUND))
	})
}
