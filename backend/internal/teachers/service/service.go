package service

import (
	"context"
	"database/sql"
	"encoding/base64"
	"errors"
	"time"

	"github.com/google/uuid"
	storegen "somotracker/internal/teachers/store/gen"
	"somotracker/internal/teachers/store"
	"somotracker/internal/platform/apperr"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/logger"
)

// Service handles teacher business logic.
type Service struct {
	store store.StoreInterface
	cfg   *config.Config
	log   *logger.Logger
}

// New creates a teachers service.
func New(s store.StoreInterface, cfg *config.Config, log *logger.Logger) *Service {
	return &Service{
		store: s,
		cfg:   cfg,
		log:   log,
	}
}

// TeacherResponse represents a teacher in the API response.
type TeacherResponse struct {
	ID             string    `json:"id"`
	SchoolID       string    `json:"school_id"`
	EmployeeNumber string    `json:"employee_number"`
	FullName       string    `json:"full_name"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// TeacherListResponse is the response for listing teachers.
type TeacherListResponse struct {
	Teachers   []TeacherResponse `json:"teachers"`
	Limit      int32             `json:"limit"`
	Offset     int32             `json:"offset"`
	NextCursor string            `json:"next_cursor,omitempty"`
	HasMore    bool              `json:"has_more"`
}

// CreateTeacherRequest is the request body for POST /api/v1/teachers.
type CreateTeacherRequest struct {
	EmployeeNumber string `json:"employee_number" validate:"required,min=1,max=50"`
	FullName       string `json:"full_name" validate:"required,min=1,max=255"`
}

// UpdateTeacherRequest is the request body for PATCH /api/v1/teachers/:id.
type UpdateTeacherRequest struct {
	EmployeeNumber *string `json:"employee_number,omitempty" validate:"omitempty,min=1,max=50"`
	FullName       *string `json:"full_name,omitempty" validate:"omitempty,min=1,max=255"`
}

// CreateTeacher creates a new teacher within a school.
func (s *Service) CreateTeacher(ctx context.Context, schoolID uuid.UUID, employeeNumber, fullName string) (*TeacherResponse, error) {
	// Check for duplicate employee number within the school.
	_, err := s.store.GetTeacherByEmployeeNumber(ctx, schoolID, employeeNumber)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		s.log.Error(ctx, err, "check duplicate employee number failed",
			"school_id", schoolID, "employee_number", employeeNumber)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to validate employee number")
	}
	if err == nil {
		return nil, apperr.New(apperr.INVALID_REQUEST, "employee number already exists within this school")
	}

	row, err := s.store.CreateTeacher(ctx, schoolID, employeeNumber, fullName)
	if err != nil {
		s.log.Error(ctx, err, "create teacher failed",
			"school_id", schoolID, "employee_number", employeeNumber)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to create teacher")
	}

	return &TeacherResponse{
		ID:             row.ID.String(),
		SchoolID:       row.SchoolID.String(),
		EmployeeNumber: row.EmployeeNumber,
		FullName:       row.FullName,
		CreatedAt:      row.CreatedAt,
		UpdatedAt:      row.UpdatedAt,
	}, nil
}

// GetTeacher returns a single teacher by ID within a school.
func (s *Service) GetTeacher(ctx context.Context, teacherID, schoolID uuid.UUID) (*TeacherResponse, error) {
	row, err := s.store.GetTeacherByID(ctx, teacherID, schoolID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperr.New(apperr.NOT_FOUND, "teacher not found")
		}
		s.log.Error(ctx, err, "get teacher failed", "teacher_id", teacherID, "school_id", schoolID)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to get teacher")
	}

	return &TeacherResponse{
		ID:             row.ID.String(),
		SchoolID:       row.SchoolID.String(),
		EmployeeNumber: row.EmployeeNumber,
		FullName:       row.FullName,
		CreatedAt:      row.CreatedAt,
		UpdatedAt:      row.UpdatedAt,
	}, nil
}

// ListTeachers returns a page of active teachers for a school.
// Supports both cursor-based (keyset) and offset-based pagination.
// Fetches limit+1 rows to determine hasMore; returns at most limit rows.
func (s *Service) ListTeachers(ctx context.Context, schoolID uuid.UUID, limit, offset int32, search, sortBy, sortOrder string, cursorCreatedAt time.Time, cursorID uuid.UUID) (*TeacherListResponse, error) {
	var rows []storegen.Teacher
	var err error
	var fetchLimit int32

	useCursor := !cursorCreatedAt.IsZero() && cursorID != uuid.Nil &&
		sortBy == "created_at" && sortOrder == "desc"

	if useCursor {
		fetchLimit = limit + 1
		rows, err = s.store.ListTeachersCursor(ctx, schoolID, fetchLimit, search, cursorCreatedAt, cursorID)
	} else {
		fetchLimit = limit + 1
		rows, err = s.store.ListTeachers(ctx, schoolID, fetchLimit, offset, search, sortBy, sortOrder)
	}
	if err != nil {
		s.log.Error(ctx, err, "list teachers failed", "school_id", schoolID)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to list teachers")
	}

	hasMore := int32(len(rows)) > fetchLimit - 1
	if hasMore {
		rows = rows[:limit]
	}

	teachers := make([]TeacherResponse, 0, len(rows))
	for _, row := range rows {
		teachers = append(teachers, TeacherResponse{
			ID:             row.ID.String(),
			SchoolID:       row.SchoolID.String(),
			EmployeeNumber: row.EmployeeNumber,
			FullName:       row.FullName,
			CreatedAt:      row.CreatedAt,
			UpdatedAt:      row.UpdatedAt,
		})
	}

	nextCursor := ""
	if hasMore && len(teachers) > 0 {
		last := teachers[len(teachers)-1]
		lastID, perr := uuid.Parse(last.ID)
		if perr != nil {
			return nil, apperr.New(apperr.INTERNAL_ERROR, "invalid teacher ID")
		}
		nextCursor = encodeCursor(last.CreatedAt, lastID)
	}

	return &TeacherListResponse{
		Teachers:   teachers,
		Limit:      limit,
		Offset:     offset,
		NextCursor: nextCursor,
		HasMore:    hasMore,
	}, nil
}

// encodeCursor creates a base64-encoded cursor string from the last row's
// created_at and id. Format: base64("created_at_rfc3339|id").
func encodeCursor(createdAt time.Time, id uuid.UUID) string {
	payload := createdAt.Format(time.RFC3339Nano) + "|" + id.String()
	return base64.StdEncoding.EncodeToString([]byte(payload))
}

// UpdateTeacher updates a teacher's employee number and full name.
func (s *Service) UpdateTeacher(ctx context.Context, teacherID, schoolID uuid.UUID, employeeNumber, fullName string) error {
	// Verify the teacher exists and is accessible.
	_, err := s.store.GetTeacherByID(ctx, teacherID, schoolID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return apperr.New(apperr.NOT_FOUND, "teacher not found")
		}
		s.log.Error(ctx, err, "get teacher for update failed", "teacher_id", teacherID, "school_id", schoolID)
		return apperr.New(apperr.INTERNAL_ERROR, "failed to validate teacher")
	}

	if err := s.store.UpdateTeacher(ctx, teacherID, schoolID, employeeNumber, fullName); err != nil {
		s.log.Error(ctx, err, "update teacher failed", "teacher_id", teacherID, "school_id", schoolID)
		return apperr.New(apperr.INTERNAL_ERROR, "failed to update teacher")
	}

	return nil
}

// DeleteTeacher soft-deletes a teacher.
func (s *Service) DeleteTeacher(ctx context.Context, teacherID, schoolID uuid.UUID) error {
	// Verify the teacher exists and is accessible.
	_, err := s.store.GetTeacherByID(ctx, teacherID, schoolID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return apperr.New(apperr.NOT_FOUND, "teacher not found")
		}
		s.log.Error(ctx, err, "get teacher for delete failed", "teacher_id", teacherID, "school_id", schoolID)
		return apperr.New(apperr.INTERNAL_ERROR, "failed to validate teacher")
	}

	if err := s.store.SoftDeleteTeacher(ctx, teacherID, schoolID); err != nil {
		s.log.Error(ctx, err, "soft delete teacher failed", "teacher_id", teacherID, "school_id", schoolID)
		return apperr.New(apperr.INTERNAL_ERROR, "failed to delete teacher")
	}

	return nil
}
