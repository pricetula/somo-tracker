package service

import (
	"strings"
	"context"
	"database/sql"
	
	"time"

	"github.com/google/uuid"
	"somotracker/internal/platform/apperr"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/logger"
	"somotracker/internal/timetable/store"
	
)

// Service handles timetable business logic.
type Service struct {
	store store.StoreInterface
	cfg   *config.Config
	log   *logger.Logger
}

// New creates a timetable service.
func New(s store.StoreInterface, cfg *config.Config, log *logger.Logger) *Service {
	return &Service{store: s, cfg: cfg, log: log}
}

// --- Periods ---

type PeriodResponse struct {
	ID        string    `json:"id"`
	SchoolID  string    `json:"school_id"`
	Name      string    `json:"name"`
	StartTime string    `json:"start_time"`
	EndTime   string    `json:"end_time"`
	SortOrder int32     `json:"sort_order"`
	IsBreak   bool      `json:"is_break"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type PeriodListResponse struct {
	Periods []PeriodResponse `json:"periods"`
}

type CreatePeriodRequest struct {
	Name      string `json:"name" validate:"required,max=64"`
	StartTime string `json:"start_time" validate:"required"`
	EndTime   string `json:"end_time" validate:"required"`
	SortOrder int32  `json:"sort_order" validate:"gte=0"`
	IsBreak   bool   `json:"is_break"`
	IsActive  bool   `json:"is_active"`
}

type UpdatePeriodRequest struct {
	Name      *string `json:"name,omitempty" validate:"omitempty,max=64"`
	StartTime *string `json:"start_time,omitempty"`
	EndTime   *string `json:"end_time,omitempty"`
	SortOrder *int32  `json:"sort_order,omitempty" validate:"omitempty,gte=0"`
	IsBreak   *bool   `json:"is_break,omitempty"`
	IsActive  *bool   `json:"is_active,omitempty"`
}

func (s *Service) ListPeriods(ctx context.Context, schoolID uuid.UUID, isActive *bool, limit, offset int32) (PeriodListResponse, error) {
	periods, err := s.store.ListPeriods(ctx, schoolID, isActive, limit, offset)
	if err != nil {
		s.log.Error(ctx, err, "list periods failed")
		return PeriodListResponse{}, apperr.New(apperr.INTERNAL_ERROR, "list periods failed")
	}

	resp := PeriodListResponse{Periods: make([]PeriodResponse, len(periods))}
	for i, p := range periods {
		resp.Periods[i] = PeriodResponse{
			ID:        p.ID.String(),
			SchoolID:  p.SchoolID.String(),
			Name:      p.Name,
			StartTime: p.StartTime.Format("15:04"),
			EndTime:   p.EndTime.Format("15:04"),
			SortOrder: p.SortOrder,
			IsBreak:   p.IsBreak,
			IsActive:  p.IsActive,
			CreatedAt: p.CreatedAt,
			UpdatedAt: p.UpdatedAt,
		}
	}
	return resp, nil
}

func (s *Service) CreatePeriod(ctx context.Context, schoolID uuid.UUID, input CreatePeriodRequest) (*PeriodResponse, error) {
	// Validate start_time < end_time
	st, err := time.Parse("15:04", input.StartTime)
	if err != nil {
		return nil, apperr.New(apperr.INVALID_REQUEST, "invalid start_time format (HH:MM)")
	}
	et, err := time.Parse("15:04", input.EndTime)
	if err != nil {
		return nil, apperr.New(apperr.INVALID_REQUEST, "invalid end_time format (HH:MM)")
	}
	if !st.Before(et) {
		return nil, apperr.New(apperr.INVALID_REQUEST, "start_time must be before end_time")
	}

	period, err := s.store.CreatePeriod(ctx, schoolID, input.Name, input.StartTime, input.EndTime, input.SortOrder, input.IsBreak, input.IsActive)
	if err != nil {
		s.log.Error(ctx, err, "create period failed")
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to create period")
	}

	return &PeriodResponse{
		ID:        period.ID.String(),
		SchoolID:  period.SchoolID.String(),
		Name:      period.Name,
		StartTime: period.StartTime.Format("15:04"),
		EndTime:   period.EndTime.Format("15:04"),
		SortOrder: period.SortOrder,
		IsBreak:   period.IsBreak,
		IsActive:  period.IsActive,
		CreatedAt: period.CreatedAt,
		UpdatedAt: period.UpdatedAt,
	}, nil
}

func (s *Service) UpdatePeriod(ctx context.Context, id, schoolID uuid.UUID, input UpdatePeriodRequest) (*PeriodResponse, error) {
	// Validate time formats if provided
	if input.StartTime != nil {
		if _, err := time.Parse("15:04", *input.StartTime); err != nil {
			return nil, apperr.New(apperr.INVALID_REQUEST, "invalid start_time format (HH:MM)")
		}
	}
	if input.EndTime != nil {
		if _, err := time.Parse("15:04", *input.EndTime); err != nil {
			return nil, apperr.New(apperr.INVALID_REQUEST, "invalid end_time format (HH:MM)")
		}
	}
	if input.StartTime != nil && input.EndTime != nil {
		st, _ := time.Parse("15:04", *input.StartTime)
		et, _ := time.Parse("15:04", *input.EndTime)
		if !st.Before(et) {
			return nil, apperr.New(apperr.INVALID_REQUEST, "start_time must be before end_time")
		}
	}

	name := ""
	startTime := ""
	endTime := ""
	sortOrder := int32(0)
	isBreak := false

	// Get current period to preserve unchanged fields
	current, err := s.store.GetPeriod(ctx, id, schoolID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, apperr.New(apperr.NOT_FOUND, "period not found")
		}
		return nil, apperr.New(apperr.INTERNAL_ERROR, "get period failed")
	}
	name = current.Name
	startTime = current.StartTime.Format("15:04")
	endTime = current.EndTime.Format("15:04")
	sortOrder = current.SortOrder
	isBreak = current.IsBreak
	isActive := current.IsActive

	if input.Name != nil {
		name = *input.Name
	}
	if input.StartTime != nil {
		startTime = *input.StartTime
	}
	if input.EndTime != nil {
		endTime = *input.EndTime
	}
	if input.SortOrder != nil {
		sortOrder = *input.SortOrder
	}
	if input.IsBreak != nil {
		isBreak = *input.IsBreak
	}
	if input.IsActive != nil {
		isActive = *input.IsActive
	}

	if err := s.store.UpdatePeriod(ctx, id, schoolID, name, startTime, endTime, sortOrder, isBreak, isActive); err != nil {
		if err == sql.ErrNoRows {
			return nil, apperr.New(apperr.NOT_FOUND, "period not found")
		}
		s.log.Error(ctx, err, "update period failed")
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to update period")
	}

	updated, err := s.store.GetPeriod(ctx, id, schoolID)
	if err != nil {
		return nil, apperr.New(apperr.INTERNAL_ERROR, "get updated period failed")
	}

	return &PeriodResponse{
		ID:        updated.ID.String(),
		SchoolID:  updated.SchoolID.String(),
		Name:      updated.Name,
		StartTime: updated.StartTime.Format("15:04"),
		EndTime:   updated.EndTime.Format("15:04"),
		SortOrder: updated.SortOrder,
		IsBreak:   updated.IsBreak,
		IsActive:  updated.IsActive,
		CreatedAt: updated.CreatedAt,
		UpdatedAt: updated.UpdatedAt,
	}, nil
}

func (s *Service) DeletePeriod(ctx context.Context, id, schoolID uuid.UUID) error {
	if err := s.store.DeletePeriod(ctx, id, schoolID); err != nil {
		if err == sql.ErrNoRows {
			return apperr.New(apperr.NOT_FOUND, "period not found")
		}
		s.log.Error(ctx, err, "delete period failed")
		return apperr.New(apperr.INTERNAL_ERROR, "failed to delete period")
	}
	return nil
}

// --- Rooms ---

type RoomResponse struct {
	ID        string     `json:"id"`
	SchoolID  string     `json:"school_id"`
	Name      string     `json:"name"`
	Capacity  *int32     `json:"capacity,omitempty"`
	RoomType  *string    `json:"room_type,omitempty"`
	IsActive  bool       `json:"is_active"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type RoomListResponse struct {
	Rooms []RoomResponse `json:"rooms"`
}

type CreateRoomRequest struct {
	Name     string  `json:"name" validate:"required,max=128"`
	Capacity *int32  `json:"capacity,omitempty" validate:"omitempty,gte=1"`
	RoomType *string `json:"room_type,omitempty" validate:"omitempty,max=64"`
	IsActive bool    `json:"is_active"`
}

type UpdateRoomRequest struct {
	Name     *string `json:"name,omitempty" validate:"omitempty,max=128"`
	Capacity *int32  `json:"capacity,omitempty" validate:"omitempty,gte=1"`
	RoomType *string `json:"room_type,omitempty" validate:"omitempty,max=64"`
	IsActive *bool   `json:"is_active,omitempty"`
}

func (s *Service) ListRooms(ctx context.Context, schoolID uuid.UUID, isActive *bool, limit, offset int32) (RoomListResponse, error) {
	rooms, err := s.store.ListRooms(ctx, schoolID, isActive, limit, offset)
	if err != nil {
		s.log.Error(ctx, err, "list rooms failed")
		return RoomListResponse{}, apperr.New(apperr.INTERNAL_ERROR, "list rooms failed")
	}

	resp := RoomListResponse{Rooms: make([]RoomResponse, len(rooms))}
	for i, r := range rooms {
		var cap *int32
		if r.Capacity.Valid {
			cap = &r.Capacity.Int32
		}
		var rt *string
		if r.RoomType.Valid {
			rt = &r.RoomType.String
		}
		resp.Rooms[i] = RoomResponse{
			ID:        r.ID.String(),
			SchoolID:  r.SchoolID.String(),
			Name:      r.Name,
			Capacity:  cap,
			RoomType:  rt,
			IsActive:  r.IsActive,
			CreatedAt: r.CreatedAt,
			UpdatedAt: r.UpdatedAt,
		}
	}
	return resp, nil
}

func (s *Service) CreateRoom(ctx context.Context, schoolID uuid.UUID, input CreateRoomRequest) (*RoomResponse, error) {
	room, err := s.store.CreateRoom(ctx, schoolID, input.Name, input.Capacity, input.RoomType, input.IsActive)
	if err != nil {
		s.log.Error(ctx, err, "create room failed")
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to create room")
	}

	var cap *int32
	if room.Capacity.Valid {
		cap = &room.Capacity.Int32
	}
	var rt *string
	if room.RoomType.Valid {
		rt = &room.RoomType.String
	}

	return &RoomResponse{
		ID:        room.ID.String(),
		SchoolID:  room.SchoolID.String(),
		Name:      room.Name,
		Capacity:  cap,
		RoomType:  rt,
		IsActive:  room.IsActive,
		CreatedAt: room.CreatedAt,
		UpdatedAt: room.UpdatedAt,
	}, nil
}

func (s *Service) UpdateRoom(ctx context.Context, id, schoolID uuid.UUID, input UpdateRoomRequest) (*RoomResponse, error) {
	// Get current room to preserve unchanged fields
	current, err := s.store.GetRoom(ctx, id, schoolID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, apperr.New(apperr.NOT_FOUND, "room not found")
		}
		return nil, apperr.New(apperr.INTERNAL_ERROR, "get room failed")
	}

	name := current.Name
	var cap *int32
	if current.Capacity.Valid {
		cap = &current.Capacity.Int32
	}
	var rt *string
	if current.RoomType.Valid {
		rt = &current.RoomType.String
	}
	isActive := current.IsActive

	if input.Name != nil {
		name = *input.Name
	}
	if input.Capacity != nil {
		cap = input.Capacity
	}
	if input.RoomType != nil {
		rt = input.RoomType
	}
	if input.IsActive != nil {
		isActive = *input.IsActive
	}

	if err := s.store.UpdateRoom(ctx, id, schoolID, name, cap, rt, isActive); err != nil {
		if err == sql.ErrNoRows {
			return nil, apperr.New(apperr.NOT_FOUND, "room not found")
		}
		s.log.Error(ctx, err, "update room failed")
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to update room")
	}

	updated, err := s.store.GetRoom(ctx, id, schoolID)
	if err != nil {
		return nil, apperr.New(apperr.INTERNAL_ERROR, "get updated room failed")
	}

	var updatedCap *int32
	if updated.Capacity.Valid {
		updatedCap = &updated.Capacity.Int32
	}
	var updatedRt *string
	if updated.RoomType.Valid {
		updatedRt = &updated.RoomType.String
	}

	return &RoomResponse{
		ID:        updated.ID.String(),
		SchoolID:  updated.SchoolID.String(),
		Name:      updated.Name,
		Capacity:  updatedCap,
		RoomType:  updatedRt,
		IsActive:  updated.IsActive,
		CreatedAt: updated.CreatedAt,
		UpdatedAt: updated.UpdatedAt,
	}, nil
}

func (s *Service) DeleteRoom(ctx context.Context, id, schoolID uuid.UUID) error {
	if err := s.store.DeleteRoom(ctx, id, schoolID); err != nil {
		if err == sql.ErrNoRows {
			return apperr.New(apperr.NOT_FOUND, "room not found")
		}
		s.log.Error(ctx, err, "delete room failed")
		return apperr.New(apperr.INTERNAL_ERROR, "failed to delete room")
	}
	return nil
}

// --- Timetable Entries ---

type TimetableEntryResponse struct {
	ID              string    `json:"id"`
	SchoolID        string    `json:"school_id"`
	AcademicTermID  string    `json:"academic_term_id"`
	ClassID         string    `json:"class_id"`
	SubjectID       string    `json:"subject_id"`
	TeacherID       string    `json:"teacher_id"`
	PeriodID        string    `json:"period_id"`
	RoomID          string    `json:"room_id"`
	DayOfWeek       int32     `json:"day_of_week"`
	IsActive        bool      `json:"is_active"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
	// Joined fields for display
	ClassName   string `json:"class_name"`
	SubjectName string `json:"subject_name"`
	TeacherName string `json:"teacher_name"`
	PeriodName  string `json:"period_name"`
	PeriodStart string `json:"period_start"`
	PeriodEnd   string `json:"period_end"`
	PeriodOrder int32  `json:"period_order"`
	RoomName    string `json:"room_name"`
}

type TimetableEntryListResponse struct {
	Entries []TimetableEntryResponse `json:"entries"`
}

type CreateTimetableEntryRequest struct {
	AcademicTermID string `json:"academic_term_id" validate:"required,uuid"`
	ClassID        string `json:"class_id" validate:"required,uuid"`
	SubjectID      string `json:"subject_id" validate:"required,uuid"`
	TeacherID      string `json:"teacher_id" validate:"required,uuid"`
	PeriodID       string `json:"period_id" validate:"required,uuid"`
	RoomID         string `json:"room_id" validate:"required,uuid"`
	DayOfWeek      int32  `json:"day_of_week" validate:"required,gte=1,lte=7"`
	IsActive       bool   `json:"is_active"`
}

type UpdateTimetableEntryRequest struct {
	AcademicTermID *string `json:"academic_term_id,omitempty" validate:"omitempty,uuid"`
	ClassID        *string `json:"class_id,omitempty" validate:"omitempty,uuid"`
	SubjectID      *string `json:"subject_id,omitempty" validate:"omitempty,uuid"`
	TeacherID      *string `json:"teacher_id,omitempty" validate:"omitempty,uuid"`
	PeriodID       *string `json:"period_id,omitempty" validate:"omitempty,uuid"`
	RoomID         *string `json:"room_id,omitempty" validate:"omitempty,uuid"`
	DayOfWeek      *int32  `json:"day_of_week,omitempty" validate:"omitempty,gte=1,lte=7"`
	IsActive       *bool   `json:"is_active,omitempty"`
}

func (s *Service) ListTimetableEntries(ctx context.Context, schoolID uuid.UUID, academicTermID, classID, teacherID uuid.NullUUID, dayOfWeek *int32, limit, offset int32) (TimetableEntryListResponse, error) {
	entries, err := s.store.ListTimetableEntries(ctx, schoolID, academicTermID, classID, teacherID, dayOfWeek, limit, offset)
	if err != nil {
		s.log.Error(ctx, err, "list timetable entries failed")
		return TimetableEntryListResponse{}, apperr.New(apperr.INTERNAL_ERROR, "list timetable entries failed")
	}

	resp := TimetableEntryListResponse{Entries: make([]TimetableEntryResponse, len(entries))}
	for i, e := range entries {
		resp.Entries[i] = TimetableEntryResponse{
			ID:            e.ID.String(),
			SchoolID:      e.SchoolID.String(),
			AcademicTermID: e.AcademicTermID.String(),
			ClassID:       e.ClassID.String(),
			SubjectID:     e.SubjectID.String(),
			TeacherID:     e.TeacherID.String(),
			PeriodID:      e.PeriodID.String(),
			RoomID:        e.RoomID.String(),
			DayOfWeek:     e.DayOfWeek,
			IsActive:      e.IsActive,
			CreatedAt:     e.CreatedAt,
			UpdatedAt:     e.UpdatedAt,
			ClassName:     e.ClassName,
			SubjectName:   e.SubjectName,
			TeacherName:   e.TeacherName,
			PeriodName:    e.PeriodName,
			PeriodStart:   e.StartTime.Format("15:04"),
			PeriodEnd:     e.EndTime.Format("15:04"),
			PeriodOrder:   e.SortOrder,
			RoomName:      e.RoomName,
		}
	}
	return resp, nil
}

func (s *Service) GetTimetableEntry(ctx context.Context, id, schoolID uuid.UUID) (*TimetableEntryResponse, error) {
	e, err := s.store.GetTimetableEntry(ctx, id, schoolID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, apperr.New(apperr.NOT_FOUND, "timetable entry not found")
		}
		s.log.Error(ctx, err, "get timetable entry failed")
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to get timetable entry")
	}

	return &TimetableEntryResponse{
		ID:            e.ID.String(),
		SchoolID:      e.SchoolID.String(),
		AcademicTermID: e.AcademicTermID.String(),
		ClassID:       e.ClassID.String(),
		SubjectID:     e.SubjectID.String(),
		TeacherID:     e.TeacherID.String(),
		PeriodID:      e.PeriodID.String(),
		RoomID:        e.RoomID.String(),
		DayOfWeek:     e.DayOfWeek,
		IsActive:      e.IsActive,
		CreatedAt:     e.CreatedAt,
		UpdatedAt:     e.UpdatedAt,
		ClassName:     e.ClassName,
		SubjectName:   e.SubjectName,
		TeacherName:   e.TeacherName,
		PeriodName:    e.PeriodName,
		PeriodStart:   e.StartTime.Format("15:04"),
		PeriodEnd:     e.EndTime.Format("15:04"),
		PeriodOrder:   e.SortOrder,
		RoomName:      e.RoomName,
	}, nil
}

func (s *Service) CreateTimetableEntry(ctx context.Context, schoolID uuid.UUID, input CreateTimetableEntryRequest) (*TimetableEntryResponse, error) {
	// Parse UUIDs
	termID, err := uuid.Parse(input.AcademicTermID)
	if err != nil {
		return nil, apperr.New(apperr.INVALID_REQUEST, "invalid academic_term_id")
	}
	classID, err := uuid.Parse(input.ClassID)
	if err != nil {
		return nil, apperr.New(apperr.INVALID_REQUEST, "invalid class_id")
	}
	subjectID, err := uuid.Parse(input.SubjectID)
	if err != nil {
		return nil, apperr.New(apperr.INVALID_REQUEST, "invalid subject_id")
	}
	teacherID, err := uuid.Parse(input.TeacherID)
	if err != nil {
		return nil, apperr.New(apperr.INVALID_REQUEST, "invalid teacher_id")
	}
	periodID, err := uuid.Parse(input.PeriodID)
	if err != nil {
		return nil, apperr.New(apperr.INVALID_REQUEST, "invalid period_id")
	}
	roomID, err := uuid.Parse(input.RoomID)
	if err != nil {
		return nil, apperr.New(apperr.INVALID_REQUEST, "invalid room_id")
	}

	entry, err := s.store.CreateTimetableEntry(ctx, schoolID, termID, classID, subjectID, teacherID, periodID, roomID, input.DayOfWeek, input.IsActive)
	if err != nil {
		s.log.Error(ctx, err, "create timetable entry failed")
		// Check for unique constraint violations (PostgreSQL error code 23505)
		if err != nil && (strings.Contains(err.Error(), "duplicate key value violates unique constraint") || 
			strings.Contains(err.Error(), "23505")) {
			return nil, apperr.New(apperr.CONFLICT, "timetable conflict: class, teacher, or room already booked for this period and day")
		}
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to create timetable entry")
	}

	return s.GetTimetableEntry(ctx, entry.ID, schoolID)
}

func (s *Service) UpdateTimetableEntry(ctx context.Context, id, schoolID uuid.UUID, input UpdateTimetableEntryRequest) (*TimetableEntryResponse, error) {
	// Get current entry to preserve unchanged fields
	current, err := s.store.GetTimetableEntry(ctx, id, schoolID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, apperr.New(apperr.NOT_FOUND, "timetable entry not found")
		}
		return nil, apperr.New(apperr.INTERNAL_ERROR, "get timetable entry failed")
	}

	termID := current.AcademicTermID
	classID := current.ClassID
	subjectID := current.SubjectID
	teacherID := current.TeacherID
	periodID := current.PeriodID
	roomID := current.RoomID
	dayOfWeek := current.DayOfWeek
	isActive := current.IsActive

	if input.AcademicTermID != nil {
		termID, err = uuid.Parse(*input.AcademicTermID)
		if err != nil {
			return nil, apperr.New(apperr.INVALID_REQUEST, "invalid academic_term_id")
		}
	}
	if input.ClassID != nil {
		classID, err = uuid.Parse(*input.ClassID)
		if err != nil {
			return nil, apperr.New(apperr.INVALID_REQUEST, "invalid class_id")
		}
	}
	if input.SubjectID != nil {
		subjectID, err = uuid.Parse(*input.SubjectID)
		if err != nil {
			return nil, apperr.New(apperr.INVALID_REQUEST, "invalid subject_id")
		}
	}
	if input.TeacherID != nil {
		teacherID, err = uuid.Parse(*input.TeacherID)
		if err != nil {
			return nil, apperr.New(apperr.INVALID_REQUEST, "invalid teacher_id")
		}
	}
	if input.PeriodID != nil {
		periodID, err = uuid.Parse(*input.PeriodID)
		if err != nil {
			return nil, apperr.New(apperr.INVALID_REQUEST, "invalid period_id")
		}
	}
	if input.RoomID != nil {
		roomID, err = uuid.Parse(*input.RoomID)
		if err != nil {
			return nil, apperr.New(apperr.INVALID_REQUEST, "invalid room_id")
		}
	}
	if input.DayOfWeek != nil {
		dayOfWeek = *input.DayOfWeek
	}
	if input.IsActive != nil {
		isActive = *input.IsActive
	}

	if err := s.store.UpdateTimetableEntry(ctx, id, schoolID, termID, classID, subjectID, teacherID, periodID, roomID, dayOfWeek, isActive); err != nil {
		if err == sql.ErrNoRows {
			return nil, apperr.New(apperr.NOT_FOUND, "timetable entry not found")
		}
		s.log.Error(ctx, err, "update timetable entry failed")
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to update timetable entry")
	}

	return s.GetTimetableEntry(ctx, id, schoolID)
}

func (s *Service) DeleteTimetableEntry(ctx context.Context, id, schoolID uuid.UUID) error {
	if err := s.store.DeleteTimetableEntry(ctx, id, schoolID); err != nil {
		if err == sql.ErrNoRows {
			return apperr.New(apperr.NOT_FOUND, "timetable entry not found")
		}
		s.log.Error(ctx, err, "delete timetable entry failed")
		return apperr.New(apperr.INTERNAL_ERROR, "failed to delete timetable entry")
	}
	return nil
}

func (s *Service) GetClassWeeklyTimetable(ctx context.Context, classID, academicTermID uuid.UUID) (TimetableEntryListResponse, error) {
	entries, err := s.store.GetClassWeeklyTimetable(ctx, classID, academicTermID)
	if err != nil {
		s.log.Error(ctx, err, "get class weekly timetable failed")
		return TimetableEntryListResponse{}, apperr.New(apperr.INTERNAL_ERROR, "failed to get class weekly timetable")
	}

	resp := TimetableEntryListResponse{Entries: make([]TimetableEntryResponse, len(entries))}
	for i, e := range entries {
		resp.Entries[i] = TimetableEntryResponse{
			ID:            e.ID.String(),
			SchoolID:      e.SchoolID.String(),
			AcademicTermID: e.AcademicTermID.String(),
			ClassID:       e.ClassID.String(),
			SubjectID:     e.SubjectID.String(),
			TeacherID:     e.TeacherID.String(),
			PeriodID:      e.PeriodID.String(),
			RoomID:        e.RoomID.String(),
			DayOfWeek:     e.DayOfWeek,
			IsActive:      e.IsActive,
			CreatedAt:     e.CreatedAt,
			UpdatedAt:     e.UpdatedAt,
			ClassName:     "", // Not available in this query
			SubjectName:   e.SubjectName,
			TeacherName:   e.TeacherName,
			PeriodName:    e.PeriodName,
			PeriodStart:   e.StartTime.Format("15:04"),
			PeriodEnd:     e.EndTime.Format("15:04"),
			PeriodOrder:   e.SortOrder,
			RoomName:      e.RoomName,
		}
	}
	return resp, nil
}

func (s *Service) GetTeacherWeeklyTimetable(ctx context.Context, teacherID, academicTermID uuid.UUID) (TimetableEntryListResponse, error) {
	entries, err := s.store.GetTeacherWeeklyTimetable(ctx, teacherID, academicTermID)
	if err != nil {
		s.log.Error(ctx, err, "get teacher weekly timetable failed")
		return TimetableEntryListResponse{}, apperr.New(apperr.INTERNAL_ERROR, "failed to get teacher weekly timetable")
	}

	resp := TimetableEntryListResponse{Entries: make([]TimetableEntryResponse, len(entries))}
	for i, e := range entries {
		resp.Entries[i] = TimetableEntryResponse{
			ID:            e.ID.String(),
			SchoolID:      e.SchoolID.String(),
			AcademicTermID: e.AcademicTermID.String(),
			ClassID:       e.ClassID.String(),
			SubjectID:     e.SubjectID.String(),
			TeacherID:     e.TeacherID.String(),
			PeriodID:      e.PeriodID.String(),
			RoomID:        e.RoomID.String(),
			DayOfWeek:     e.DayOfWeek,
			IsActive:      e.IsActive,
			CreatedAt:     e.CreatedAt,
			UpdatedAt:     e.UpdatedAt,
			ClassName:     e.ClassName,
			SubjectName:   e.SubjectName,
			TeacherName:   "", // Not available in this query
			PeriodName:    e.PeriodName,
			PeriodStart:   e.StartTime.Format("15:04"),
			PeriodEnd:     e.EndTime.Format("15:04"),
			PeriodOrder:   e.SortOrder,
			RoomName:      e.RoomName,
		}
	}
	return resp, nil
}
