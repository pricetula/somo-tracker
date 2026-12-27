package service

import (
	"context"
	"database/sql"
	"encoding/base64"
	"errors"
	"time"

	"github.com/google/uuid"
	"somotracker/internal/platform/apperr"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/logger"
	"somotracker/internal/students/store"
	storegen "somotracker/internal/students/store/gen"
)

// Service handles student business logic.
type Service struct {
	store store.StoreInterface
	cfg   *config.Config
	log   *logger.Logger
}

// New creates a students service.
func New(s store.StoreInterface, cfg *config.Config, log *logger.Logger) *Service {
	return &Service{
		store: s,
		cfg:   cfg,
		log:   log,
	}
}

// StudentResponse represents a student in the API response.
type StudentResponse struct {
	ID              string    `json:"id"`
	SchoolID        string    `json:"school_id"`
	AdmissionNumber string    `json:"admission_number"`
	FullName        string    `json:"full_name"`
	Status          string    `json:"status"`
	DateOfBirth     *string   `json:"date_of_birth,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// StudentListResponse is the response for listing students.
type StudentListResponse struct {
	Students   []StudentResponse `json:"students"`
	Limit      int32             `json:"limit"`
	Offset     int32             `json:"offset"`
	NextCursor string            `json:"next_cursor,omitempty"`
	HasMore    bool              `json:"has_more"`
}

// BulkEnrollRequest is the request body for POST /api/v1/students/enroll.
type BulkEnrollRequest struct {
	StudentIDs     []string `json:"student_ids" validate:"required,min=1,max=100"`
	ClassID        string   `json:"class_id" validate:"required,uuid"`
	AcademicYearID string   `json:"academic_year_id" validate:"required,uuid"`
}

// BulkEnrollResponse is the response for bulk enroll.
type BulkEnrollResponse struct {
	EnrolledIDs []string             `json:"enrolled_ids"`
	Failed      []BulkOperationError `json:"failed"`
}

// BulkDeleteRequest is the request body for POST /api/v1/students/bulk-delete.
type BulkDeleteRequest struct {
	StudentIDs []string `json:"student_ids" validate:"required,min=1,max=100"`
}

// BulkDeleteResponse is the response for bulk delete.
type BulkDeleteResponse struct {
	DeletedIDs []string             `json:"deleted_ids"`
	Failed     []BulkOperationError `json:"failed"`
}

// BulkOperationError represents a failure for a single item in a bulk operation.
type BulkOperationError struct {
	ID      string `json:"id"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// CreateStudent creates a new student within a school.
func (s *Service) CreateStudent(ctx context.Context, schoolID uuid.UUID, admissionNumber, fullName string, dateOfBirth sql.NullTime) (*StudentResponse, error) {
	// Check for duplicate admission number within the school.
	_, err := s.store.GetStudentByAdmissionNumber(ctx, schoolID, admissionNumber)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		s.log.Error(ctx, err, "check duplicate admission number failed",
			"school_id", schoolID, "admission_number", admissionNumber)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to validate admission number")
	}
	if err == nil {
		// A row was returned — admission number already exists.
		return nil, apperr.New(apperr.INVALID_REQUEST, "admission number already exists within this school")
	}

	row, err := s.store.CreateStudent(ctx, schoolID, admissionNumber, fullName, dateOfBirth)
	if err != nil {
		s.log.Error(ctx, err, "create student failed",
			"school_id", schoolID, "admission_number", admissionNumber)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to create student")
	}

	return &StudentResponse{
		ID:              row.ID.String(),
		SchoolID:        row.SchoolID.String(),
		AdmissionNumber: row.AdmissionNumber,
		FullName:        row.FullName,
		DateOfBirth:     nullableDateTime(row.DateOfBirth),
		CreatedAt:       row.CreatedAt,
		UpdatedAt:       row.UpdatedAt,
	}, nil
}

// GetStudent returns a single student by ID within a school.
func (s *Service) GetStudent(ctx context.Context, studentID, schoolID uuid.UUID) (*StudentResponse, error) {
	row, err := s.store.GetStudentByID(ctx, studentID, schoolID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperr.New(apperr.NOT_FOUND, "student not found")
		}
		s.log.Error(ctx, err, "get student failed", "student_id", studentID, "school_id", schoolID)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to get student")
	}

	return &StudentResponse{
		ID:              row.ID.String(),
		SchoolID:        row.SchoolID.String(),
		AdmissionNumber: row.AdmissionNumber,
		FullName:        row.FullName,
		DateOfBirth:     nullableDateTime(row.DateOfBirth),
		CreatedAt:       row.CreatedAt,
		UpdatedAt:       row.UpdatedAt,
	}, nil
}

// ListStudents returns a page of students for a school.
// Supports both cursor-based (keyset) and offset-based pagination.
// When cursorCreatedAt/cursorID are non-zero, uses keyset pagination;
// otherwise falls back to offset-based pagination.
// Fetches limit+1 rows to determine hasMore; returns at most limit rows.
func (s *Service) ListStudents(ctx context.Context, schoolID uuid.UUID, limit, offset int32, search, statuses, sortBy, sortOrder string, cursorCreatedAt time.Time, cursorID uuid.UUID) (*StudentListResponse, error) {
	var rows []storegen.Student
	var err error
	var fetchLimit int32

	// Use keyset (cursor-based) pagination when a cursor is provided and
	// the sort is the default (created_at DESC). Otherwise fall back to
	// offset-based pagination.
	useCursor := !cursorCreatedAt.IsZero() && cursorID != uuid.Nil &&
		sortBy == "created_at" && sortOrder == "desc"

	if useCursor {
		fetchLimit = limit + 1
		rows, err = s.store.ListStudentsCursor(ctx, schoolID, fetchLimit, search, statuses, cursorCreatedAt, cursorID)
	} else {
		fetchLimit = limit + 1
		rows, err = s.store.ListStudents(ctx, schoolID, fetchLimit, offset, search, statuses, sortBy, sortOrder)
	}
	if err != nil {
		s.log.Error(ctx, err, "list students failed", "school_id", schoolID)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to list students")
	}

	hasMore := int32(len(rows)) > fetchLimit - 1 // len(rows) > limit
	if hasMore {
		rows = rows[:limit]
	}

	students := make([]StudentResponse, 0, len(rows))
	for _, row := range rows {
		students = append(students, StudentResponse{
			ID:              row.ID.String(),
			SchoolID:        row.SchoolID.String(),
			AdmissionNumber: row.AdmissionNumber,
			FullName:        row.FullName,
			Status:          row.Status,
			DateOfBirth:     nullableDateTime(row.DateOfBirth),
			CreatedAt:       row.CreatedAt,
			UpdatedAt:       row.UpdatedAt,
		})
	}

	nextCursor := ""
	if hasMore && len(students) > 0 {
		last := students[len(students)-1]
		lastID, err := uuid.Parse(last.ID)
		if err != nil {
			return nil, apperr.New(apperr.INTERNAL_ERROR, "invalid student ID")
		}
		nextCursor = encodeCursor(last.CreatedAt, lastID)
	}

	return &StudentListResponse{
		Students:   students,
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

// UpdateStudent updates a student's full name and date of birth.
func (s *Service) UpdateStudent(ctx context.Context, studentID, schoolID uuid.UUID, fullName string, dateOfBirth sql.NullTime) error {
	// Verify the student exists and is accessible.
	_, err := s.store.GetStudentByID(ctx, studentID, schoolID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return apperr.New(apperr.NOT_FOUND, "student not found")
		}
		s.log.Error(ctx, err, "get student for update failed", "student_id", studentID, "school_id", schoolID)
		return apperr.New(apperr.INTERNAL_ERROR, "failed to validate student")
	}

	if err := s.store.UpdateStudent(ctx, studentID, schoolID, fullName, dateOfBirth); err != nil {
		s.log.Error(ctx, err, "update student failed", "student_id", studentID, "school_id", schoolID)
		return apperr.New(apperr.INTERNAL_ERROR, "failed to update student")
	}

	return nil
}

// DeleteStudent soft-deletes a student and withdraws their active enrollments.
func (s *Service) DeleteStudent(ctx context.Context, studentID, schoolID uuid.UUID) error {
	// Verify the student exists and is accessible.
	_, err := s.store.GetStudentByID(ctx, studentID, schoolID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return apperr.New(apperr.NOT_FOUND, "student not found")
		}
		s.log.Error(ctx, err, "get student for delete failed", "student_id", studentID, "school_id", schoolID)
		return apperr.New(apperr.INTERNAL_ERROR, "failed to validate student")
	}

	// Withdraw all active enrollments for this student across all academic years.
	if err := s.store.WithdrawAllEnrollmentsForStudent(ctx, studentID); err != nil {
		s.log.Error(ctx, err, "withdraw all enrollments failed", "student_id", studentID)
		return apperr.New(apperr.INTERNAL_ERROR, "failed to withdraw enrollments")
	}

	if err := s.store.SoftDeleteStudent(ctx, studentID, schoolID); err != nil {
		s.log.Error(ctx, err, "soft delete student failed", "student_id", studentID, "school_id", schoolID)
		return apperr.New(apperr.INTERNAL_ERROR, "failed to delete student")
	}

	return nil
}

// BulkDeleteStudents soft-deletes multiple students within a school.
// Returns the IDs that were successfully deleted and any per-student failures.
func (s *Service) BulkDeleteStudents(ctx context.Context, studentIDs []uuid.UUID, schoolID uuid.UUID) (*BulkDeleteResponse, error) {
	deletedIDs := make([]string, 0, len(studentIDs))
	failed := make([]BulkOperationError, 0)

	for _, studentID := range studentIDs {
		// Verify the student exists and belongs to the school.
		_, err := s.store.GetStudentByID(ctx, studentID, schoolID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				failed = append(failed, BulkOperationError{
					ID:      studentID.String(),
					Code:    "NOT_FOUND",
					Message: "student not found or not accessible",
				})
				continue
			}
			s.log.Error(ctx, err, "validate student for bulk delete failed",
				"student_id", studentID, "school_id", schoolID)
			failed = append(failed, BulkOperationError{
				ID:      studentID.String(),
				Code:    "INTERNAL_ERROR",
				Message: "failed to validate student",
			})
			continue
		}

		// Withdraw all active enrollments for this student.
		if err := s.store.WithdrawAllEnrollmentsForStudent(ctx, studentID); err != nil {
			s.log.Error(ctx, err, "withdraw enrollments for bulk delete failed",
				"student_id", studentID)
			failed = append(failed, BulkOperationError{
				ID:      studentID.String(),
				Code:    "INTERNAL_ERROR",
				Message: "failed to withdraw enrollments",
			})
			continue
		}

		// Soft delete the student.
		if err := s.store.SoftDeleteStudent(ctx, studentID, schoolID); err != nil {
			s.log.Error(ctx, err, "soft delete student failed in bulk delete",
				"student_id", studentID, "school_id", schoolID)
			failed = append(failed, BulkOperationError{
				ID:      studentID.String(),
				Code:    "INTERNAL_ERROR",
				Message: "failed to delete student",
			})
			continue
		}

		deletedIDs = append(deletedIDs, studentID.String())
	}

	return &BulkDeleteResponse{
		DeletedIDs: deletedIDs,
		Failed:     failed,
	}, nil
}

// BulkEnrollStudents enrolls multiple students in a class for an academic year.
// Returns the IDs that were successfully enrolled and any per-student failures.
func (s *Service) BulkEnrollStudents(ctx context.Context, schoolID uuid.UUID, studentIDs []uuid.UUID, classID, academicYearID uuid.UUID) (*BulkEnrollResponse, error) {
	// Validate the class belongs to the school.
	if _, err := s.store.GetClassByID(ctx, classID, schoolID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperr.New(apperr.INVALID_REQUEST, "class not found for this school")
		}
		s.log.Error(ctx, err, "validate class failed", "class_id", classID, "school_id", schoolID)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to validate class")
	}

	// Validate the academic year belongs to the school.
	if _, err := s.store.GetAcademicYearByID(ctx, academicYearID, schoolID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperr.New(apperr.INVALID_REQUEST, "academic year not found for this school")
		}
		s.log.Error(ctx, err, "validate academic year failed",
			"academic_year_id", academicYearID, "school_id", schoolID)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to validate academic year")
	}

	enrolledIDs := make([]string, 0, len(studentIDs))
	failed := make([]BulkOperationError, 0)

	for _, studentID := range studentIDs {
		// Verify the student exists and belongs to the school.
		_, err := s.store.GetStudentByID(ctx, studentID, schoolID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				failed = append(failed, BulkOperationError{
					ID:      studentID.String(),
					Code:    "NOT_FOUND",
					Message: "student not found or not accessible",
				})
				continue
			}
			s.log.Error(ctx, err, "validate student for enroll failed",
				"student_id", studentID, "school_id", schoolID)
			failed = append(failed, BulkOperationError{
				ID:      studentID.String(),
				Code:    "INTERNAL_ERROR",
				Message: "failed to validate student",
			})
			continue
		}

		// Check for existing active enrollment in this academic year.
		existing, err := s.store.GetActiveEnrollment(ctx, studentID, academicYearID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			s.log.Error(ctx, err, "check active enrollment failed",
				"student_id", studentID, "academic_year_id", academicYearID)
			failed = append(failed, BulkOperationError{
				ID:      studentID.String(),
				Code:    "INTERNAL_ERROR",
				Message: "failed to check enrollment",
			})
			continue
		}
		if existing != nil {
			failed = append(failed, BulkOperationError{
				ID:      studentID.String(),
				Code:    "ACTIVE_ENROLLMENT_EXISTS",
				Message: "student already has an active enrollment for this academic year",
			})
			continue
		}

		// Create the enrollment.
		_, err = s.store.CreateEnrollment(ctx, schoolID, studentID, classID, academicYearID)
		if err != nil {
			s.log.Error(ctx, err, "create enrollment failed",
				"student_id", studentID, "class_id", classID, "academic_year_id", academicYearID)
			failed = append(failed, BulkOperationError{
				ID:      studentID.String(),
				Code:    "INTERNAL_ERROR",
				Message: "failed to create enrollment",
			})
			continue
		}

		enrolledIDs = append(enrolledIDs, studentID.String())
	}

	return &BulkEnrollResponse{
		EnrolledIDs: enrolledIDs,
		Failed:      failed,
	}, nil
}

// nullableDateTime converts a sql.NullTime to a *string in RFC3339 format, or nil if not set.
func nullableDateTime(nt sql.NullTime) *string {
	if !nt.Valid {
		return nil
	}
	s := nt.Time.Format(time.RFC3339)
	return &s
}
