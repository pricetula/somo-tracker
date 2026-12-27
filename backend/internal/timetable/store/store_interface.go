package store

import (
	"context"

	"github.com/google/uuid"
	storegen "somotracker/internal/timetable/store/gen"
)

// StoreInterface defines the methods the timetable service needs from the store.
type StoreInterface interface {
	// Periods
	ListPeriods(ctx context.Context, schoolID uuid.UUID, isActive *bool, limit, offset int32) ([]storegen.Period, error)
	GetPeriod(ctx context.Context, id, schoolID uuid.UUID) (*storegen.Period, error)
	CreatePeriod(ctx context.Context, schoolID uuid.UUID, name string, startTime, endTime string, sortOrder int32, isBreak, isActive bool) (*storegen.Period, error)
	UpdatePeriod(ctx context.Context, id, schoolID uuid.UUID, name string, startTime, endTime string, sortOrder int32, isBreak, isActive bool) error
	DeletePeriod(ctx context.Context, id, schoolID uuid.UUID) error

	// Rooms
	ListRooms(ctx context.Context, schoolID uuid.UUID, isActive *bool, limit, offset int32) ([]storegen.Room, error)
	GetRoom(ctx context.Context, id, schoolID uuid.UUID) (*storegen.Room, error)
	CreateRoom(ctx context.Context, schoolID uuid.UUID, name string, capacity *int32, roomType *string, isActive bool) (*storegen.Room, error)
	UpdateRoom(ctx context.Context, id, schoolID uuid.UUID, name string, capacity *int32, roomType *string, isActive bool) error
	DeleteRoom(ctx context.Context, id, schoolID uuid.UUID) error

	// Timetable Entries
	ListTimetableEntries(ctx context.Context, schoolID uuid.UUID, academicTermID, classID, teacherID uuid.NullUUID, dayOfWeek *int32, limit, offset int32) ([]storegen.ListTimetableEntriesRow, error)
	GetTimetableEntry(ctx context.Context, id, schoolID uuid.UUID) (*storegen.GetTimetableEntryRow, error)
	CreateTimetableEntry(ctx context.Context, schoolID, academicTermID, classID, subjectID, teacherID, periodID, roomID uuid.UUID, dayOfWeek int32, isActive bool) (*storegen.TimetableEntry, error)
	UpdateTimetableEntry(ctx context.Context, id, schoolID uuid.UUID, academicTermID, classID, subjectID, teacherID, periodID, roomID uuid.UUID, dayOfWeek int32, isActive bool) error
	DeleteTimetableEntry(ctx context.Context, id, schoolID uuid.UUID) error
	GetClassWeeklyTimetable(ctx context.Context, classID, academicTermID uuid.UUID) ([]storegen.GetClassWeeklyTimetableRow, error)
	GetTeacherWeeklyTimetable(ctx context.Context, teacherID, academicTermID uuid.UUID) ([]storegen.GetTeacherWeeklyTimetableRow, error)
}

// Compile-time check that *Store satisfies StoreInterface.
var _ StoreInterface = (*Store)(nil)
