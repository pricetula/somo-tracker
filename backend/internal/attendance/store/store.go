package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"somotracker/internal/platform/db"
	storegen "somotracker/internal/attendance/store/gen"
)

// Store wraps sqlc-generated queries for the attendance domain.
type Store struct {
	q    *storegen.Queries
	pool *db.Pool
}

// New creates an attendance store.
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

// parseDate parses a date string in YYYY-MM-DD format, returning zero time if empty.
func parseDate(s string) time.Time {
	if s == "" {
		return time.Time{}
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return time.Time{}
	}
	return t
}

// ListAttendance returns a page of attendance records for a school with optional filters.
func (s *Store) ListAttendance(ctx context.Context, schoolID uuid.UUID, classID, studentID, academicYearID *uuid.UUID, attendanceDate, startDate, endDate *string, limit, offset int32) ([]storegen.ListAttendanceRow, error) {
	var attDate, start, end time.Time
	if attendanceDate != nil && *attendanceDate != "" {
		attDate = parseDate(*attendanceDate)
	}
	if startDate != nil && *startDate != "" {
		start = parseDate(*startDate)
	}
	if endDate != nil && *endDate != "" {
		end = parseDate(*endDate)
	}

	return s.q.ListAttendance(ctx, storegen.ListAttendanceParams{
		SchoolID:        schoolID,
		Column2:         uuidPtr(classID),
		Column3:         uuidPtr(studentID),
		Column4:         attDate,
		Column5:         start,
		Column6:         end,
		Column7:         uuidPtr(academicYearID),
		Limit:           limit,
		Offset:          offset,
	})
}

// GetAttendanceByDate returns all attendance records for a given date in a school.
func (s *Store) GetAttendanceByDate(ctx context.Context, schoolID uuid.UUID, attendanceDate string) ([]storegen.GetAttendanceByDateRow, error) {
	return s.q.GetAttendanceByDate(ctx, storegen.GetAttendanceByDateParams{
		SchoolID:       schoolID,
		AttendanceDate: parseDate(attendanceDate),
	})
}

// GetAttendanceByStudent returns attendance history for a student within a date range.
func (s *Store) GetAttendanceByStudent(ctx context.Context, schoolID, studentID uuid.UUID, startDate, endDate *string) ([]storegen.GetAttendanceByStudentRow, error) {
	var start, end time.Time
	if startDate != nil && *startDate != "" {
		start = parseDate(*startDate)
	}
	if endDate != nil && *endDate != "" {
		end = parseDate(*endDate)
	}

	return s.q.GetAttendanceByStudent(ctx, storegen.GetAttendanceByStudentParams{
		SchoolID:  schoolID,
		StudentID: studentID,
		Column3:   start,
		Column4:   end,
	})
}

// GetAttendanceByID returns a single attendance record by ID within a school.
func (s *Store) GetAttendanceByID(ctx context.Context, id, schoolID uuid.UUID) (*storegen.GetAttendanceByIDRow, error) {
	row, err := s.q.GetAttendanceByID(ctx, storegen.GetAttendanceByIDParams{
		ID:       id,
		SchoolID: schoolID,
	})
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// CreateAttendance creates a new attendance record.
func (s *Store) CreateAttendance(ctx context.Context, schoolID, studentID, classID, academicYearID, termID, recordedByTeacherID uuid.UUID, attendanceDate string, status string) (*storegen.CreateAttendanceRow, error) {
	row, err := s.q.CreateAttendance(ctx, storegen.CreateAttendanceParams{
		SchoolID:            schoolID,
		StudentID:           studentID,
		ClassID:             classID,
		AcademicYearID:      academicYearID,
		TermID:              termID,
		AttendanceDate:      parseDate(attendanceDate),
		Status:              status,
		RecordedByTeacherID: recordedByTeacherID,
	})
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// UpdateAttendance updates an attendance record's status.
func (s *Store) UpdateAttendance(ctx context.Context, id, schoolID uuid.UUID, status string) error {
	return s.q.UpdateAttendance(ctx, storegen.UpdateAttendanceParams{
		ID:        id,
		Status:    status,
		SchoolID:  schoolID,
	})
}

// UpsertAttendance inserts or updates an attendance record.
// Uses ON CONFLICT (student_id, attendance_date) to enforce one record per student per day.
func (s *Store) UpsertAttendance(ctx context.Context, schoolID, studentID, classID, academicYearID, termID, recordedByTeacherID uuid.UUID, attendanceDate string, status string) (*storegen.UpsertAttendanceRow, error) {
	row, err := s.q.UpsertAttendance(ctx, storegen.UpsertAttendanceParams{
		SchoolID:            schoolID,
		StudentID:           studentID,
		ClassID:             classID,
		AcademicYearID:      academicYearID,
		TermID:              termID,
		AttendanceDate:      parseDate(attendanceDate),
		Status:              status,
		RecordedByTeacherID: recordedByTeacherID,
	})
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// CheckTeacherAssignedToClass checks if a teacher is assigned to teach at a class's level.
func (s *Store) CheckTeacherAssignedToClass(ctx context.Context, teacherID, classID, schoolID uuid.UUID) (bool, error) {
	return s.q.CheckTeacherAssignedToClass(ctx, storegen.CheckTeacherAssignedToClassParams{
		TeacherID: teacherID,
		ID:        classID,
		SchoolID:  schoolID,
	})
}

// GetUserSchoolByID returns the user's membership on a school, used for RBAC checks.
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

// uuidPtr returns a pointer to the UUID if non-nil, otherwise returns nil UUID.
func uuidPtr(u *uuid.UUID) uuid.UUID {
	if u != nil {
		return *u
	}
	return uuid.Nil
}
