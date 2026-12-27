package store

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	storegen "somotracker/internal/attendance/store/gen"
)

// StoreInterface defines the methods the attendance service needs from the store.
type StoreInterface interface {
	// Attendance records
	ListAttendance(ctx context.Context, schoolID uuid.UUID, classID, studentID, academicYearID *uuid.UUID, attendanceDate, startDate, endDate *string, limit, offset int32) ([]storegen.AttendanceRecord, error)
	GetAttendanceByDate(ctx context.Context, schoolID uuid.UUID, attendanceDate string) ([]storegen.AttendanceRecord, error)
	GetAttendanceByStudent(ctx context.Context, schoolID, studentID uuid.UUID, startDate, endDate *string) ([]storegen.AttendanceRecord, error)
	GetAttendanceByID(ctx context.Context, id, schoolID uuid.UUID) (*storegen.AttendanceRecord, error)
	CreateAttendance(ctx context.Context, schoolID, studentID, classID, academicYearID, recordedByTeacherID uuid.UUID, attendanceDate string, status string) (*storegen.AttendanceRecord, error)
	UpdateAttendance(ctx context.Context, id, schoolID uuid.UUID, status string) error
	UpsertAttendance(ctx context.Context, schoolID, studentID, classID, academicYearID, recordedByTeacherID uuid.UUID, attendanceDate string, status string) (*storegen.AttendanceRecord, error)

	// Teacher assignment
	CheckTeacherAssignedToClass(ctx context.Context, teacherID, classID, schoolID uuid.UUID) (bool, error)

	// GetUserSchoolByID returns the user's membership on a school, used for RBAC checks.
	GetUserSchoolByID(ctx context.Context, userID, schoolID uuid.UUID) (*storegen.UserSchool, error)

	// Transaction support
	WithTx(tx *sql.Tx) StoreInterface
	BeginTx(ctx context.Context) (*sql.Tx, error)
}

// Compile-time check that *Store satisfies StoreInterface.
var _ StoreInterface = (*Store)(nil)
