package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"somotracker/internal/platform/db"
	storegen "somotracker/internal/timetable/store/gen"
)

// Store wraps sqlc-generated queries for the timetable domain.
type Store struct {
	q    *storegen.Queries
	pool *db.Pool
}

// New creates a timetable store.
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

// --- Periods ---

func (s *Store) ListPeriods(ctx context.Context, schoolID uuid.UUID, isActive *bool, limit, offset int32) ([]storegen.Period, error) {
	var isActiveVal bool
	if isActive != nil {
		isActiveVal = *isActive
	}
	return s.q.ListPeriods(ctx, storegen.ListPeriodsParams{
		SchoolID: schoolID,
		Column2:  isActiveVal,
		Limit:    limit,
		Offset:   offset,
	})
}

func (s *Store) GetPeriod(ctx context.Context, id, schoolID uuid.UUID) (*storegen.Period, error) {
	period, err := s.q.GetPeriod(ctx, storegen.GetPeriodParams{
		ID:       id,
		SchoolID: schoolID,
	})
	if err != nil {
		return nil, err
	}
	return &period, nil
}

func (s *Store) CreatePeriod(ctx context.Context, schoolID uuid.UUID, name string, startTime, endTime string, sortOrder int32, isBreak, isActive bool) (*storegen.Period, error) {
	st, err := time.Parse("15:04:05", startTime)
	if err != nil {
		st, err = time.Parse("15:04", startTime)
		if err != nil {
			return nil, err
		}
	}
	et, err := time.Parse("15:04:05", endTime)
	if err != nil {
		et, err = time.Parse("15:04", endTime)
		if err != nil {
			return nil, err
		}
	}

	period, err := s.q.CreatePeriod(ctx, storegen.CreatePeriodParams{
		SchoolID:  schoolID,
		Name:      name,
		StartTime: time.Date(2000, 1, 1, st.Hour(), st.Minute(), st.Second(), 0, time.UTC),
		EndTime:   time.Date(2000, 1, 1, et.Hour(), et.Minute(), et.Second(), 0, time.UTC),
		SortOrder: sortOrder,
		IsBreak:   isBreak,
		IsActive:  isActive,
	})
	if err != nil {
		return nil, err
	}
	return &period, nil
}

func (s *Store) UpdatePeriod(ctx context.Context, id, schoolID uuid.UUID, name string, startTime, endTime string, sortOrder int32, isBreak, isActive bool) error {
	var st, et time.Time
	var err error
	if startTime != "" {
		st, err = time.Parse("15:04:05", startTime)
		if err != nil {
			st, err = time.Parse("15:04", startTime)
			if err != nil {
				return err
			}
		}
	}
	if endTime != "" {
		et, err = time.Parse("15:04:05", endTime)
		if err != nil {
			et, err = time.Parse("15:04", endTime)
			if err != nil {
				return err
			}
		}
	}

	var stVal, etVal time.Time
	if startTime != "" {
		stVal = time.Date(2000, 1, 1, st.Hour(), st.Minute(), st.Second(), 0, time.UTC)
	}
	if endTime != "" {
		etVal = time.Date(2000, 1, 1, et.Hour(), et.Minute(), et.Second(), 0, time.UTC)
	}

	return s.q.UpdatePeriod(ctx, storegen.UpdatePeriodParams{
		ID:        id,
		Name:      name,
		StartTime: stVal,
		EndTime:   etVal,
		SortOrder: sortOrder,
		IsBreak:   isBreak,
		IsActive:  isActive,
		SchoolID:  schoolID,
	})
}

func (s *Store) DeletePeriod(ctx context.Context, id, schoolID uuid.UUID) error {
	return s.q.DeletePeriod(ctx, storegen.DeletePeriodParams{
		ID:       id,
		SchoolID: schoolID,
	})
}

// --- Rooms ---

func (s *Store) ListRooms(ctx context.Context, schoolID uuid.UUID, isActive *bool, limit, offset int32) ([]storegen.Room, error) {
	var isActiveVal bool
	if isActive != nil {
		isActiveVal = *isActive
	}
	return s.q.ListRooms(ctx, storegen.ListRoomsParams{
		SchoolID: schoolID,
		Column2:  isActiveVal,
		Limit:    limit,
		Offset:   offset,
	})
}

func (s *Store) GetRoom(ctx context.Context, id, schoolID uuid.UUID) (*storegen.Room, error) {
	room, err := s.q.GetRoom(ctx, storegen.GetRoomParams{
		ID:       id,
		SchoolID: schoolID,
	})
	if err != nil {
		return nil, err
	}
	return &room, nil
}

func (s *Store) CreateRoom(ctx context.Context, schoolID uuid.UUID, name string, capacity *int32, roomType *string, isActive bool) (*storegen.Room, error) {
	var cap sql.NullInt32
	if capacity != nil {
		cap = sql.NullInt32{Int32: *capacity, Valid: true}
	}
	var rt sql.NullString
	if roomType != nil {
		rt = sql.NullString{String: *roomType, Valid: true}
	}

	room, err := s.q.CreateRoom(ctx, storegen.CreateRoomParams{
		SchoolID:  schoolID,
		Name:      name,
		Capacity:  cap,
		RoomType:  rt,
		IsActive:  isActive,
	})
	if err != nil {
		return nil, err
	}
	return &room, nil
}

func (s *Store) UpdateRoom(ctx context.Context, id, schoolID uuid.UUID, name string, capacity *int32, roomType *string, isActive bool) error {
	var cap sql.NullInt32
	if capacity != nil {
		cap = sql.NullInt32{Int32: *capacity, Valid: true}
	}
	var rt sql.NullString
	if roomType != nil {
		rt = sql.NullString{String: *roomType, Valid: true}
	}

	return s.q.UpdateRoom(ctx, storegen.UpdateRoomParams{
		ID:        id,
		Name:      name,
		Capacity:  cap,
		RoomType:  rt,
		IsActive:  isActive,
		SchoolID:  schoolID,
	})
}

func (s *Store) DeleteRoom(ctx context.Context, id, schoolID uuid.UUID) error {
	return s.q.DeleteRoom(ctx, storegen.DeleteRoomParams{
		ID:       id,
		SchoolID: schoolID,
	})
}

// --- Timetable Entries ---

func (s *Store) ListTimetableEntries(ctx context.Context, schoolID uuid.UUID, academicTermID, classID, teacherID uuid.NullUUID, dayOfWeek *int32, limit, offset int32) ([]storegen.ListTimetableEntriesRow, error) {
	var termID uuid.UUID
	var classIDVal uuid.UUID
	var teacherIDVal uuid.UUID
	var dow int32
	if academicTermID.Valid {
		termID = academicTermID.UUID
	}
	if classID.Valid {
		classIDVal = classID.UUID
	}
	if teacherID.Valid {
		teacherIDVal = teacherID.UUID
	}
	if dayOfWeek != nil {
		dow = *dayOfWeek
	}

	return s.q.ListTimetableEntries(ctx, storegen.ListTimetableEntriesParams{
		SchoolID: schoolID,
		Column2:  termID,
		Column3:  classIDVal,
		Column4:  teacherIDVal,
		Column5:  dow,
		Limit:    limit,
		Offset:   offset,
	})
}

func (s *Store) GetTimetableEntry(ctx context.Context, id, schoolID uuid.UUID) (*storegen.GetTimetableEntryRow, error) {
	entry, err := s.q.GetTimetableEntry(ctx, storegen.GetTimetableEntryParams{
		ID:       id,
		SchoolID: schoolID,
	})
	if err != nil {
		return nil, err
	}
	return &entry, nil
}

func (s *Store) CreateTimetableEntry(ctx context.Context, schoolID, academicTermID, classID, subjectID, teacherID, periodID, roomID uuid.UUID, dayOfWeek int32, isActive bool) (*storegen.TimetableEntry, error) {
	entry, err := s.q.CreateTimetableEntry(ctx, storegen.CreateTimetableEntryParams{
		SchoolID:        schoolID,
		AcademicTermID:  academicTermID,
		ClassID:         classID,
		SubjectID:       subjectID,
		TeacherID:       teacherID,
		PeriodID:        periodID,
		RoomID:          roomID,
		DayOfWeek:       dayOfWeek,
		IsActive:        isActive,
	})
	if err != nil {
		return nil, err
	}
	return &entry, nil
}

func (s *Store) UpdateTimetableEntry(ctx context.Context, id, schoolID uuid.UUID, academicTermID, classID, subjectID, teacherID, periodID, roomID uuid.UUID, dayOfWeek int32, isActive bool) error {
	return s.q.UpdateTimetableEntry(ctx, storegen.UpdateTimetableEntryParams{
		ID:              id,
		AcademicTermID:  academicTermID,
		ClassID:         classID,
		SubjectID:       subjectID,
		TeacherID:       teacherID,
		PeriodID:        periodID,
		RoomID:          roomID,
		DayOfWeek:       dayOfWeek,
		IsActive:        isActive,
		SchoolID:        schoolID,
	})
}

func (s *Store) DeleteTimetableEntry(ctx context.Context, id, schoolID uuid.UUID) error {
	return s.q.DeleteTimetableEntry(ctx, storegen.DeleteTimetableEntryParams{
		ID:       id,
		SchoolID: schoolID,
	})
}

func (s *Store) GetClassWeeklyTimetable(ctx context.Context, classID, academicTermID uuid.UUID) ([]storegen.GetClassWeeklyTimetableRow, error) {
	return s.q.GetClassWeeklyTimetable(ctx, storegen.GetClassWeeklyTimetableParams{
		ClassID:         classID,
		AcademicTermID:  academicTermID,
	})
}

func (s *Store) GetTeacherWeeklyTimetable(ctx context.Context, teacherID, academicTermID uuid.UUID) ([]storegen.GetTeacherWeeklyTimetableRow, error) {
	return s.q.GetTeacherWeeklyTimetable(ctx, storegen.GetTeacherWeeklyTimetableParams{
		TeacherID:       teacherID,
		AcademicTermID:  academicTermID,
	})
}
