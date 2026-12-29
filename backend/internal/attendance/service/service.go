package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"somotracker/internal/platform/apperr"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/logger"
	"somotracker/internal/attendance/store"
	storegen "somotracker/internal/attendance/store/gen"
)

// Service handles attendance tracking business logic.
type Service struct {
	store store.StoreInterface
	cfg   *config.Config
	log   *logger.Logger
}

// New creates an attendance service.
func New(s store.StoreInterface, cfg *config.Config, log *logger.Logger) *Service {
	return &Service{
		store: s,
		cfg:   cfg,
		log:   log,
	}
}

// AttendanceResponse represents an attendance record in the API response.
type AttendanceResponse struct {
	ID                   string    `json:"id"`
	SchoolID             string    `json:"school_id"`
	StudentID            string    `json:"student_id"`
	ClassID              string    `json:"class_id"`
	AcademicYearID       string    `json:"academic_year_id"`
	TermID               string    `json:"term_id"`
	AttendanceDate       string    `json:"attendance_date"`
	Status               string    `json:"status"`
	RecordedByTeacherID  string    `json:"recorded_by_teacher_id"`
	RecordedAt           time.Time `json:"recorded_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

// AttendanceListResponse is the response for listing attendance.
type AttendanceListResponse struct {
	Records []AttendanceResponse `json:"records"`
	Limit   int32                `json:"limit"`
	Offset  int32                `json:"offset"`
}

// RecordAttendanceRequest is the request body for POST /api/v1/attendance.
type RecordAttendanceRequest struct {
	StudentID    string `json:"student_id" validate:"required,uuid"`
	ClassID      string `json:"class_id" validate:"required,uuid"`
	TermID       string `json:"term_id" validate:"required,uuid"`
	AttendanceDate string `json:"attendance_date,omitempty" validate:"omitempty,datetime=2006-01-02"`
	Status       string `json:"status" validate:"required,oneof=present absent late excused"`
}

// UpdateAttendanceRequest is the request body for PATCH /api/v1/attendance/:id.
type UpdateAttendanceRequest struct {
	Status string `json:"status" validate:"required,oneof=present absent late excused"`
}

// toAttendanceResponse converts any attendance row type to an API response.
func toAttendanceResponse(r any) AttendanceResponse {
	switch v := r.(type) {
	case storegen.ListAttendanceRow:
		return attendanceResponseFromRow(v)
	case storegen.GetAttendanceByDateRow:
		return attendanceResponseFromRow(v)
	case storegen.GetAttendanceByStudentRow:
		return attendanceResponseFromRow(v)
	case storegen.GetAttendanceByIDRow:
		return attendanceResponseFromRow(v)
	case storegen.CreateAttendanceRow:
		return attendanceResponseFromRow(v)
	case storegen.UpsertAttendanceRow:
		return attendanceResponseFromRow(v)
	default:
		return AttendanceResponse{}
	}
}

// attendanceResponseFromRow converts a row with attendance fields to an API response.
// All sqlc-generated attendance row types share the same field names.
func attendanceResponseFromRow(r any) AttendanceResponse {
	// Use reflection-free field access via type switch on concrete types.
	switch v := r.(type) {
	case storegen.ListAttendanceRow:
		return AttendanceResponse{
			ID:                   v.ID.String(),
			SchoolID:             v.SchoolID.String(),
			StudentID:            v.StudentID.String(),
			ClassID:              v.ClassID.String(),
			AcademicYearID:       v.AcademicYearID.String(),
			TermID:               v.TermID.String(),
			AttendanceDate:       v.AttendanceDate.Format("2006-01-02"),
			Status:               v.Status,
			RecordedByTeacherID:  v.RecordedByTeacherID.String(),
			RecordedAt:           v.RecordedAt,
			UpdatedAt:            v.UpdatedAt,
		}
	case storegen.GetAttendanceByDateRow:
		return AttendanceResponse{
			ID:                   v.ID.String(),
			SchoolID:             v.SchoolID.String(),
			StudentID:            v.StudentID.String(),
			ClassID:              v.ClassID.String(),
			AcademicYearID:       v.AcademicYearID.String(),
			TermID:               v.TermID.String(),
			AttendanceDate:       v.AttendanceDate.Format("2006-01-02"),
			Status:               v.Status,
			RecordedByTeacherID:  v.RecordedByTeacherID.String(),
			RecordedAt:           v.RecordedAt,
			UpdatedAt:            v.UpdatedAt,
		}
	case storegen.GetAttendanceByStudentRow:
		return AttendanceResponse{
			ID:                   v.ID.String(),
			SchoolID:             v.SchoolID.String(),
			StudentID:            v.StudentID.String(),
			ClassID:              v.ClassID.String(),
			AcademicYearID:       v.AcademicYearID.String(),
			TermID:               v.TermID.String(),
			AttendanceDate:       v.AttendanceDate.Format("2006-01-02"),
			Status:               v.Status,
			RecordedByTeacherID:  v.RecordedByTeacherID.String(),
			RecordedAt:           v.RecordedAt,
			UpdatedAt:            v.UpdatedAt,
		}
	case storegen.GetAttendanceByIDRow:
		return AttendanceResponse{
			ID:                   v.ID.String(),
			SchoolID:             v.SchoolID.String(),
			StudentID:            v.StudentID.String(),
			ClassID:              v.ClassID.String(),
			AcademicYearID:       v.AcademicYearID.String(),
			TermID:               v.TermID.String(),
			AttendanceDate:       v.AttendanceDate.Format("2006-01-02"),
			Status:               v.Status,
			RecordedByTeacherID:  v.RecordedByTeacherID.String(),
			RecordedAt:           v.RecordedAt,
			UpdatedAt:            v.UpdatedAt,
		}
	case storegen.CreateAttendanceRow:
		return AttendanceResponse{
			ID:                   v.ID.String(),
			SchoolID:             v.SchoolID.String(),
			StudentID:            v.StudentID.String(),
			ClassID:              v.ClassID.String(),
			AcademicYearID:       v.AcademicYearID.String(),
			TermID:               v.TermID.String(),
			AttendanceDate:       v.AttendanceDate.Format("2006-01-02"),
			Status:               v.Status,
			RecordedByTeacherID:  v.RecordedByTeacherID.String(),
			RecordedAt:           v.RecordedAt,
			UpdatedAt:            v.UpdatedAt,
		}
	case storegen.UpsertAttendanceRow:
		return AttendanceResponse{
			ID:                   v.ID.String(),
			SchoolID:             v.SchoolID.String(),
			StudentID:            v.StudentID.String(),
			ClassID:              v.ClassID.String(),
			AcademicYearID:       v.AcademicYearID.String(),
			TermID:               v.TermID.String(),
			AttendanceDate:       v.AttendanceDate.Format("2006-01-02"),
			Status:               v.Status,
			RecordedByTeacherID:  v.RecordedByTeacherID.String(),
			RecordedAt:           v.RecordedAt,
			UpdatedAt:            v.UpdatedAt,
		}
	default:
		return AttendanceResponse{}
	}
}

// RecordAttendance records attendance for a student.
// The teacher must be assigned to the class. One record per student per day
// (upsert behavior on duplicate).
func (s *Service) RecordAttendance(ctx context.Context, schoolID, studentID, classID, academicYearID, termID, recordedByTeacherID uuid.UUID, attendanceDate, status string) (*AttendanceResponse, error) {
	// Validate status.
	validStatuses := map[string]bool{"present": true, "absent": true, "late": true, "excused": true}
	if !validStatuses[status] {
		return nil, apperr.New(apperr.INVALID_REQUEST, "status must be one of: present, absent, late, excused")
	}

	// Validate attendance_date is not in the future.
	if attendanceDate != "" {
		parsed, err := time.Parse("2006-01-02", attendanceDate)
		if err != nil {
			return nil, apperr.New(apperr.INVALID_REQUEST, "attendance_date must be a valid date in YYYY-MM-DD format")
		}
		if parsed.After(time.Now().Truncate(24 * time.Hour)) {
			return nil, apperr.New(apperr.INVALID_REQUEST, "attendance_date cannot be in the future")
		}
	} else {
		attendanceDate = time.Now().Format("2006-01-02")
	}

	// Teacher assignment check: the recording teacher must be assigned to the class.
	assigned, err := s.store.CheckTeacherAssignedToClass(ctx, recordedByTeacherID, classID, schoolID)
	if err != nil {
		s.log.Error(ctx, err, "teacher class assignment check failed",
			"teacher_id", recordedByTeacherID, "class_id", classID)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to validate teacher class assignment")
	}
	if !assigned {
		return nil, apperr.New(apperr.FORBIDDEN, "teacher is not assigned to this class")
	}

	row, err := s.store.UpsertAttendance(ctx, schoolID, studentID, classID, academicYearID, termID, recordedByTeacherID, attendanceDate, status)
	if err != nil {
		s.log.Error(ctx, err, "record attendance failed",
			"school_id", schoolID, "student_id", studentID, "class_id", classID)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to record attendance")
	}

	resp := toAttendanceResponse(*row)
	return &resp, nil
}

// ListAttendance returns a page of attendance records for a school with optional filters.
func (s *Service) ListAttendance(ctx context.Context, schoolID uuid.UUID, classID, studentID, academicYearID *uuid.UUID, attendanceDate, startDate, endDate *string, limit, offset int32) (*AttendanceListResponse, error) {
	rows, err := s.store.ListAttendance(ctx, schoolID, classID, studentID, academicYearID, attendanceDate, startDate, endDate, limit, offset)
	if err != nil {
		s.log.Error(ctx, err, "list attendance failed", "school_id", schoolID)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to list attendance")
	}

	records := make([]AttendanceResponse, 0, len(rows))
	for _, row := range rows {
		records = append(records, toAttendanceResponse(row))
	}

	return &AttendanceListResponse{
		Records: records,
		Limit:   limit,
		Offset:  offset,
	}, nil
}

// GetAttendanceByDate returns all attendance records for a given date.
func (s *Service) GetAttendanceByDate(ctx context.Context, schoolID uuid.UUID, attendanceDate string) (*AttendanceListResponse, error) {
	rows, err := s.store.GetAttendanceByDate(ctx, schoolID, attendanceDate)
	if err != nil {
		s.log.Error(ctx, err, "get attendance by date failed", "school_id", schoolID, "date", attendanceDate)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to get attendance by date")
	}

	records := make([]AttendanceResponse, 0, len(rows))
	for _, row := range rows {
		records = append(records, toAttendanceResponse(row))
	}

	return &AttendanceListResponse{
		Records: records,
		Limit:   int32(len(records)),
		Offset:  0,
	}, nil
}

// GetAttendanceByStudent returns attendance history for a student within a date range.
func (s *Service) GetAttendanceByStudent(ctx context.Context, schoolID, studentID uuid.UUID, startDate, endDate *string) (*AttendanceListResponse, error) {
	rows, err := s.store.GetAttendanceByStudent(ctx, schoolID, studentID, startDate, endDate)
	if err != nil {
		s.log.Error(ctx, err, "get attendance by student failed", "school_id", schoolID, "student_id", studentID)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to get attendance by student")
	}

	records := make([]AttendanceResponse, 0, len(rows))
	for _, row := range rows {
		records = append(records, toAttendanceResponse(row))
	}

	return &AttendanceListResponse{
		Records: records,
		Limit:   int32(len(records)),
		Offset:  0,
	}, nil
}

// GetAttendance returns a single attendance record by ID.
func (s *Service) GetAttendance(ctx context.Context, id, schoolID uuid.UUID) (*AttendanceResponse, error) {
	row, err := s.store.GetAttendanceByID(ctx, id, schoolID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperr.New(apperr.NOT_FOUND, "attendance record not found")
		}
		s.log.Error(ctx, err, "get attendance failed", "attendance_id", id, "school_id", schoolID)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to get attendance")
	}

	resp := toAttendanceResponse(*row)
	return &resp, nil
}

// UpdateAttendance updates an attendance record's status.
func (s *Service) UpdateAttendance(ctx context.Context, id, schoolID, teacherID uuid.UUID, status string) (*AttendanceResponse, error) {
	// Verify the attendance record exists and belongs to the school.
	existing, err := s.store.GetAttendanceByID(ctx, id, schoolID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperr.New(apperr.NOT_FOUND, "attendance record not found")
		}
		s.log.Error(ctx, err, "get attendance for update failed", "attendance_id", id, "school_id", schoolID)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to validate attendance record")
	}

	if existing.RecordedByTeacherID != teacherID {
		return nil, apperr.New(apperr.FORBIDDEN, "only the recording teacher can update this attendance record")
	}

	// Validate status.
	validStatuses := map[string]bool{"present": true, "absent": true, "late": true, "excused": true}
	if !validStatuses[status] {
		return nil, apperr.New(apperr.INVALID_REQUEST, "status must be one of: present, absent, late, excused")
	}

	if err := s.store.UpdateAttendance(ctx, id, schoolID, status); err != nil {
		s.log.Error(ctx, err, "update attendance failed", "attendance_id", id)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to update attendance")
	}

	// Return the updated record.
	return s.GetAttendance(ctx, id, schoolID)
}

// Ensure fmt is used.
var _ = fmt.Sprintf
