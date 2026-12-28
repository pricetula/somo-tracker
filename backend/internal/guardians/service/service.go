package service

import (
	"context"
	"database/sql"
	"encoding/base64"
	"errors"
	"time"

	"github.com/google/uuid"
	storegen "somotracker/internal/guardians/store/gen"
	"somotracker/internal/guardians/store"
	"somotracker/internal/platform/apperr"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/logger"
)

// Service handles guardian business logic.
type Service struct {
	store store.StoreInterface
	cfg   *config.Config
	log   *logger.Logger
}

// New creates a guardians service.
func New(s store.StoreInterface, cfg *config.Config, log *logger.Logger) *Service {
	return &Service{
		store: s,
		cfg:   cfg,
		log:   log,
	}
}

// GuardianResponse represents a guardian in the API response.
type GuardianResponse struct {
	ID                 string    `json:"id"`
	SchoolID           string    `json:"school_id"`
	FullName           string    `json:"full_name"`
	Phone              string    `json:"phone"`
	Email              string    `json:"email,omitempty"`
	Relationship       string    `json:"relationship"`
	Address            string    `json:"address,omitempty"`
	IsEmergencyContact bool      `json:"is_emergency_contact"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

// GuardianListResponse is the response for listing guardians.
type GuardianListResponse struct {
	Guardians  []GuardianResponse `json:"guardians"`
	Limit      int32              `json:"limit"`
	Offset     int32              `json:"offset"`
	NextCursor string             `json:"next_cursor,omitempty"`
	HasMore    bool               `json:"has_more"`
}

// StudentGuardianResponse represents a student-guardian link in the API response.
type StudentGuardianResponse struct {
	ID         string    `json:"id"`
	StudentID  string    `json:"student_id"`
	GuardianID string    `json:"guardian_id"`
	IsPrimary  bool      `json:"is_primary"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// CreateGuardianRequest is the request body for POST /api/v1/guardians.
type CreateGuardianRequest struct {
	FullName           string `json:"full_name" validate:"required,min=1,max=255"`
	Phone              string `json:"phone" validate:"required,min=1,max=50"`
	Email              string `json:"email,omitempty" validate:"omitempty,email,max=254"`
	Relationship       string `json:"relationship" validate:"required,min=1,max=100"`
	Address            string `json:"address,omitempty" validate:"omitempty,max=500"`
	IsEmergencyContact bool   `json:"is_emergency_contact"`
}

// UpdateGuardianRequest is the request body for PATCH /api/v1/guardians/:id.
type UpdateGuardianRequest struct {
	FullName           *string `json:"full_name,omitempty" validate:"omitempty,min=1,max=255"`
	Phone              *string `json:"phone,omitempty" validate:"omitempty,min=1,max=50"`
	Email              *string `json:"email,omitempty" validate:"omitempty,email,max=254"`
	Relationship       *string `json:"relationship,omitempty" validate:"omitempty,min=1,max=100"`
	Address            *string `json:"address,omitempty" validate:"omitempty,max=500"`
	IsEmergencyContact *bool   `json:"is_emergency_contact,omitempty"`
}

// CreateStudentGuardianRequest is the request body for POST /api/v1/student-guardians.
type CreateStudentGuardianRequest struct {
	StudentID  string `json:"student_id" validate:"required,uuid"`
	GuardianID string `json:"guardian_id" validate:"required,uuid"`
	IsPrimary  bool   `json:"is_primary"`
}

// CreateGuardian creates a new guardian within a school.
func (s *Service) CreateGuardian(ctx context.Context, schoolID uuid.UUID, fullName, phone, email, relationship, address string, isEmergencyContact bool) (*GuardianResponse, error) {
	// Check for duplicate phone number within the school.
	_, err := s.store.GetGuardianByPhone(ctx, schoolID, phone)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		s.log.Error(ctx, err, "check duplicate phone number failed",
			"school_id", schoolID, "phone", phone)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to validate phone number")
	}
	if err == nil {
		return nil, apperr.New(apperr.INVALID_REQUEST, "phone number already exists within this school")
	}

	row, err := s.store.CreateGuardian(ctx, schoolID, fullName, phone, email, relationship, address, isEmergencyContact)
	if err != nil {
		s.log.Error(ctx, err, "create guardian failed",
			"school_id", schoolID, "full_name", fullName)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to create guardian")
	}

	return &GuardianResponse{
		ID:                 row.ID.String(),
		SchoolID:           row.SchoolID.String(),
		FullName:           row.FullName,
		Phone:              row.Phone,
		Email:              emailFromNullString(row.Email),
		Relationship:       row.Relationship,
		Address:            addressFromNullString(row.Address),
		IsEmergencyContact: row.IsEmergencyContact,
		CreatedAt:          row.CreatedAt,
		UpdatedAt:          row.UpdatedAt,
	}, nil
}

// GetGuardian returns a single guardian by ID within a school.
func (s *Service) GetGuardian(ctx context.Context, guardianID, schoolID uuid.UUID) (*GuardianResponse, error) {
	row, err := s.store.GetGuardianByID(ctx, guardianID, schoolID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperr.New(apperr.NOT_FOUND, "guardian not found")
		}
		s.log.Error(ctx, err, "get guardian failed", "guardian_id", guardianID, "school_id", schoolID)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to get guardian")
	}

	return &GuardianResponse{
		ID:                 row.ID.String(),
		SchoolID:           row.SchoolID.String(),
		FullName:           row.FullName,
		Phone:              row.Phone,
		Email:              emailFromNullString(row.Email),
		Relationship:       row.Relationship,
		Address:            addressFromNullString(row.Address),
		IsEmergencyContact: row.IsEmergencyContact,
		CreatedAt:          row.CreatedAt,
		UpdatedAt:          row.UpdatedAt,
	}, nil
}

// ListGuardians returns a page of active guardians for a school.
// Supports both cursor-based (keyset) and offset-based pagination.
// Fetches limit+1 rows to determine hasMore; returns at most limit rows.
func (s *Service) ListGuardians(ctx context.Context, schoolID uuid.UUID, limit, offset int32, search, sortBy, sortOrder, relationships, isEmergencyContacts string, cursorCreatedAt time.Time, cursorID uuid.UUID) (*GuardianListResponse, error) {
	var rows []storegen.Guardian
	var err error
	var fetchLimit int32

	useCursor := !cursorCreatedAt.IsZero() && cursorID != uuid.Nil &&
		sortBy == "created_at" && sortOrder == "desc"

	if useCursor {
		fetchLimit = limit + 1
		rows, err = s.store.ListGuardiansCursor(ctx, schoolID, fetchLimit, search, relationships, isEmergencyContacts, cursorCreatedAt, cursorID)
	} else {
		fetchLimit = limit + 1
		rows, err = s.store.ListGuardians(ctx, schoolID, fetchLimit, offset, search, sortBy, sortOrder, relationships, isEmergencyContacts)
	}
	if err != nil {
		s.log.Error(ctx, err, "list guardians failed", "school_id", schoolID)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to list guardians")
	}

	hasMore := int32(len(rows)) > fetchLimit - 1
	if hasMore {
		rows = rows[:limit]
	}

	guardians := make([]GuardianResponse, 0, len(rows))
	for _, row := range rows {
		guardians = append(guardians, GuardianResponse{
			ID:                 row.ID.String(),
			SchoolID:           row.SchoolID.String(),
			FullName:           row.FullName,
			Phone:              row.Phone,
			Email:              emailFromNullString(row.Email),
			Relationship:       row.Relationship,
			Address:            addressFromNullString(row.Address),
			IsEmergencyContact: row.IsEmergencyContact,
			CreatedAt:          row.CreatedAt,
			UpdatedAt:          row.UpdatedAt,
		})
	}

	nextCursor := ""
	if hasMore && len(guardians) > 0 {
		last := guardians[len(guardians)-1]
		lastID, perr := uuid.Parse(last.ID)
		if perr != nil {
			return nil, apperr.New(apperr.INTERNAL_ERROR, "invalid guardian ID")
		}
		nextCursor = encodeCursor(last.CreatedAt, lastID)
	}

	return &GuardianListResponse{
		Guardians:  guardians,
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

// UpdateGuardian updates a guardian's contact information.
func (s *Service) UpdateGuardian(ctx context.Context, guardianID, schoolID uuid.UUID, fullName, phone, email, relationship, address string, isEmergencyContact bool) error {
	// Verify the guardian exists and is accessible.
	_, err := s.store.GetGuardianByID(ctx, guardianID, schoolID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return apperr.New(apperr.NOT_FOUND, "guardian not found")
		}
		s.log.Error(ctx, err, "get guardian for update failed", "guardian_id", guardianID, "school_id", schoolID)
		return apperr.New(apperr.INTERNAL_ERROR, "failed to validate guardian")
	}

	if err := s.store.UpdateGuardian(ctx, guardianID, schoolID, fullName, phone, email, relationship, address, isEmergencyContact); err != nil {
		s.log.Error(ctx, err, "update guardian failed", "guardian_id", guardianID, "school_id", schoolID)
		return apperr.New(apperr.INTERNAL_ERROR, "failed to update guardian")
	}

	return nil
}

// DeleteGuardian soft-deletes a guardian.
func (s *Service) DeleteGuardian(ctx context.Context, guardianID, schoolID uuid.UUID) error {
	// Verify the guardian exists and is accessible.
	_, err := s.store.GetGuardianByID(ctx, guardianID, schoolID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return apperr.New(apperr.NOT_FOUND, "guardian not found")
		}
		s.log.Error(ctx, err, "get guardian for delete failed", "guardian_id", guardianID, "school_id", schoolID)
		return apperr.New(apperr.INTERNAL_ERROR, "failed to validate guardian")
	}

	if err := s.store.SoftDeleteGuardian(ctx, guardianID, schoolID); err != nil {
		s.log.Error(ctx, err, "soft delete guardian failed", "guardian_id", guardianID, "school_id", schoolID)
		return apperr.New(apperr.INTERNAL_ERROR, "failed to delete guardian")
	}

	return nil
}

// CreateStudentGuardian creates a student-guardian link.
func (s *Service) CreateStudentGuardian(ctx context.Context, studentID, guardianID uuid.UUID, isPrimary bool) (*StudentGuardianResponse, error) {
	// Check for existing link.
	_, err := s.store.GetStudentGuardianLink(ctx, studentID, guardianID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		s.log.Error(ctx, err, "check existing student-guardian link failed",
			"student_id", studentID, "guardian_id", guardianID)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to validate student-guardian link")
	}
	if err == nil {
		return nil, apperr.New(apperr.INVALID_REQUEST, "student-guardian link already exists")
	}

	row, err := s.store.CreateStudentGuardian(ctx, studentID, guardianID, isPrimary)
	if err != nil {
		s.log.Error(ctx, err, "create student-guardian link failed",
			"student_id", studentID, "guardian_id", guardianID)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to create student-guardian link")
	}

	return &StudentGuardianResponse{
		ID:         row.ID.String(),
		StudentID:  row.StudentID.String(),
		GuardianID: row.GuardianID.String(),
		IsPrimary:  row.IsPrimary,
		CreatedAt:  row.CreatedAt,
		UpdatedAt:  row.UpdatedAt,
	}, nil
}

// DeleteStudentGuardian removes a student-guardian link.
func (s *Service) DeleteStudentGuardian(ctx context.Context, linkID uuid.UUID) error {
	if err := s.store.DeleteStudentGuardian(ctx, linkID); err != nil {
		s.log.Error(ctx, err, "delete student-guardian link failed", "link_id", linkID)
		return apperr.New(apperr.INTERNAL_ERROR, "failed to delete student-guardian link")
	}

	return nil
}

// emailFromNullString converts a sql.NullString to a string, returning empty string if not valid.
func emailFromNullString(ns sql.NullString) string {
	if ns.Valid {
		return ns.String
	}
	return ""
}

// addressFromNullString converts a sql.NullString to a string, returning empty string if not valid.
func addressFromNullString(ns sql.NullString) string {
	if ns.Valid {
		return ns.String
	}
	return ""
}
