package service

import (
	"context"
	"database/sql"
	"encoding/base64"
	"errors"
	"time"

	"github.com/google/uuid"
	storegen "somotracker/internal/classes/store/gen"
	"somotracker/internal/classes/store"
	"somotracker/internal/platform/apperr"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/logger"
)

// Service handles class business logic.
type Service struct {
	store store.StoreInterface
	cfg   *config.Config
	log   *logger.Logger
}

// New creates a classes service.
func New(s store.StoreInterface, cfg *config.Config, log *logger.Logger) *Service {
	return &Service{
		store: s,
		cfg:   cfg,
		log:   log,
	}
}

// GradeYearResponse represents a grade year in the API response.
type GradeYearResponse struct {
	ID               string    `json:"id"`
	SchoolID         string    `json:"school_id"`
	EducationLevelID string    `json:"education_level_id"`
	GradeName        string    `json:"grade_name"`
	GradeNumber      int32     `json:"grade_number"`
	IsActive         bool      `json:"is_active"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// StreamResponse represents a stream in the API response.
type StreamResponse struct {
	ID        string    `json:"id"`
	SchoolID  string    `json:"school_id"`
	Name      string    `json:"name"`
	SortOrder int32     `json:"sort_order"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ClassResponse represents a class in the API response.
type ClassResponse struct {
	ID          string    `json:"id"`
	SchoolID    string    `json:"school_id"`
	GradeYearID string    `json:"grade_year_id"`
	StreamID    string    `json:"stream_id"`
	ClassName   string    `json:"class_name"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// CreateGradeYearRequest is the request body for POST /api/v1/grade-years.
type CreateGradeYearRequest struct {
	EducationLevelID string `json:"education_level_id" validate:"required,uuid"`
	GradeName        string `json:"grade_name" validate:"required,min=1,max=100"`
	GradeNumber      int32  `json:"grade_number" validate:"required,gte=1"`
}

// UpdateGradeYearRequest is the request body for PATCH /api/v1/grade-years/:id.
type UpdateGradeYearRequest struct {
	EducationLevelID *string `json:"education_level_id,omitempty" validate:"omitempty,uuid"`
	GradeName        *string `json:"grade_name,omitempty" validate:"omitempty,min=1,max=100"`
	GradeNumber      *int32  `json:"grade_number,omitempty" validate:"omitempty,gte=1"`
	IsActive         *bool   `json:"is_active,omitempty"`
}

// CreateStreamRequest is the request body for POST /api/v1/streams.
type CreateStreamRequest struct {
	Name      string `json:"name" validate:"required,min=1,max=100"`
	SortOrder int32  `json:"sort_order" validate:"gte=0"`
}

// UpdateStreamRequest is the request body for PATCH /api/v1/streams/:id.
type UpdateStreamRequest struct {
	Name      *string `json:"name,omitempty" validate:"omitempty,min=1,max=100"`
	SortOrder *int32  `json:"sort_order,omitempty" validate:"omitempty,gte=0"`
	IsActive  *bool   `json:"is_active,omitempty"`
}

// CreateClassRequest is the request body for POST /api/v1/classes.
type CreateClassRequest struct {
	GradeYearID string `json:"grade_year_id" validate:"required,uuid"`
	StreamID    string `json:"stream_id" validate:"required,uuid"`
	ClassName   string `json:"class_name" validate:"required,min=1,max=100"`
}

// UpdateClassRequest is the request body for PATCH /api/v1/classes/:id.
type UpdateClassRequest struct {
	GradeYearID *string `json:"grade_year_id,omitempty" validate:"omitempty,uuid"`
	StreamID    *string `json:"stream_id,omitempty" validate:"omitempty,uuid"`
	ClassName   *string `json:"class_name,omitempty" validate:"omitempty,min=1,max=100"`
	IsActive    *bool   `json:"is_active,omitempty"`
}

// CreateGradeYear creates a new grade year within a school.
func (s *Service) CreateGradeYear(ctx context.Context, schoolID uuid.UUID, educationLevelID uuid.UUID, gradeName string, gradeNumber int32) (*GradeYearResponse, error) {
	row, err := s.store.CreateGradeYear(ctx, schoolID, educationLevelID, gradeName, gradeNumber)
	if err != nil {
		s.log.Error(ctx, err, "create grade year failed",
			"school_id", schoolID, "grade_name", gradeName)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to create grade year")
	}

	return &GradeYearResponse{
		ID:               row.ID.String(),
		SchoolID:         row.SchoolID.String(),
		EducationLevelID: row.EducationLevelID.String(),
		GradeName:        row.GradeName,
		GradeNumber:      row.GradeNumber,
		IsActive:         row.IsActive,
		CreatedAt:        row.CreatedAt,
		UpdatedAt:        row.UpdatedAt,
	}, nil
}

// GetGradeYear returns a single grade year by ID within a school.
func (s *Service) GetGradeYear(ctx context.Context, gradeYearID, schoolID uuid.UUID) (*GradeYearResponse, error) {
	row, err := s.store.GetGradeYearByID(ctx, gradeYearID, schoolID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperr.New(apperr.NOT_FOUND, "grade year not found")
		}
		s.log.Error(ctx, err, "get grade year failed", "grade_year_id", gradeYearID, "school_id", schoolID)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to get grade year")
	}

	return &GradeYearResponse{
		ID:               row.ID.String(),
		SchoolID:         row.SchoolID.String(),
		EducationLevelID: row.EducationLevelID.String(),
		GradeName:        row.GradeName,
		GradeNumber:      row.GradeNumber,
		IsActive:         row.IsActive,
		CreatedAt:        row.CreatedAt,
		UpdatedAt:        row.UpdatedAt,
	}, nil
}

// ListGradeYears returns a page of grade years for a school.
func (s *Service) ListGradeYears(ctx context.Context, schoolID uuid.UUID, limit, offset int32) ([]GradeYearResponse, error) {
	rows, err := s.store.ListGradeYears(ctx, schoolID, limit, offset)
	if err != nil {
		s.log.Error(ctx, err, "list grade years failed", "school_id", schoolID)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to list grade years")
	}

	gradeYears := make([]GradeYearResponse, 0, len(rows))
	for _, row := range rows {
		gradeYears = append(gradeYears, GradeYearResponse{
			ID:               row.ID.String(),
			SchoolID:         row.SchoolID.String(),
			EducationLevelID: row.EducationLevelID.String(),
			GradeName:        row.GradeName,
			GradeNumber:      row.GradeNumber,
			IsActive:         row.IsActive,
			CreatedAt:        row.CreatedAt,
			UpdatedAt:        row.UpdatedAt,
		})
	}

	return gradeYears, nil
}

// UpdateGradeYear updates a grade year.
func (s *Service) UpdateGradeYear(ctx context.Context, gradeYearID, schoolID uuid.UUID, educationLevelID uuid.UUID, gradeName string, gradeNumber int32, isActive bool) error {
	if err := s.store.UpdateGradeYear(ctx, gradeYearID, schoolID, educationLevelID, gradeName, gradeNumber, isActive); err != nil {
		s.log.Error(ctx, err, "update grade year failed", "grade_year_id", gradeYearID, "school_id", schoolID)
		return apperr.New(apperr.INTERNAL_ERROR, "failed to update grade year")
	}

	return nil
}

// CreateStream creates a new stream within a school.
func (s *Service) CreateStream(ctx context.Context, schoolID uuid.UUID, name string, sortOrder int32) (*StreamResponse, error) {
	row, err := s.store.CreateStream(ctx, schoolID, name, sortOrder)
	if err != nil {
		s.log.Error(ctx, err, "create stream failed",
			"school_id", schoolID, "name", name)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to create stream")
	}

	return &StreamResponse{
		ID:        row.ID.String(),
		SchoolID:  row.SchoolID.String(),
		Name:      row.Name,
		SortOrder: row.SortOrder,
		IsActive:  row.IsActive,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}, nil
}

// GetStream returns a single stream by ID within a school.
func (s *Service) GetStream(ctx context.Context, streamID, schoolID uuid.UUID) (*StreamResponse, error) {
	row, err := s.store.GetStreamByID(ctx, streamID, schoolID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperr.New(apperr.NOT_FOUND, "stream not found")
		}
		s.log.Error(ctx, err, "get stream failed", "stream_id", streamID, "school_id", schoolID)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to get stream")
	}

	return &StreamResponse{
		ID:        row.ID.String(),
		SchoolID:  row.SchoolID.String(),
		Name:      row.Name,
		SortOrder: row.SortOrder,
		IsActive:  row.IsActive,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}, nil
}

// ListStreams returns a page of streams for a school.
func (s *Service) ListStreams(ctx context.Context, schoolID uuid.UUID, limit, offset int32) ([]StreamResponse, error) {
	rows, err := s.store.ListStreams(ctx, schoolID, limit, offset)
	if err != nil {
		s.log.Error(ctx, err, "list streams failed", "school_id", schoolID)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to list streams")
	}

	streams := make([]StreamResponse, 0, len(rows))
	for _, row := range rows {
		streams = append(streams, StreamResponse{
			ID:        row.ID.String(),
			SchoolID:  row.SchoolID.String(),
			Name:      row.Name,
			SortOrder: row.SortOrder,
			IsActive:  row.IsActive,
			CreatedAt: row.CreatedAt,
			UpdatedAt: row.UpdatedAt,
		})
	}

	return streams, nil
}

// UpdateStream updates a stream.
func (s *Service) UpdateStream(ctx context.Context, streamID, schoolID uuid.UUID, name string, sortOrder int32, isActive bool) error {
	if err := s.store.UpdateStream(ctx, streamID, schoolID, name, sortOrder, isActive); err != nil {
		s.log.Error(ctx, err, "update stream failed", "stream_id", streamID, "school_id", schoolID)
		return apperr.New(apperr.INTERNAL_ERROR, "failed to update stream")
	}

	return nil
}

// CreateClass creates a new class within a school.
func (s *Service) CreateClass(ctx context.Context, schoolID, gradeYearID, streamID uuid.UUID, className string) (*ClassResponse, error) {
	row, err := s.store.CreateClass(ctx, schoolID, gradeYearID, streamID, className)
	if err != nil {
		s.log.Error(ctx, err, "create class failed",
			"school_id", schoolID, "grade_year_id", gradeYearID, "stream_id", streamID)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to create class")
	}

	return &ClassResponse{
		ID:          row.ID.String(),
		SchoolID:    row.SchoolID.String(),
		GradeYearID: row.GradeYearID.String(),
		StreamID:    row.StreamID.String(),
		ClassName:   row.ClassName,
		IsActive:    row.IsActive,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
	}, nil
}

// GetClass returns a single class by ID within a school.
func (s *Service) GetClass(ctx context.Context, classID, schoolID uuid.UUID) (*ClassResponse, error) {
	row, err := s.store.GetClassByID(ctx, classID, schoolID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperr.New(apperr.NOT_FOUND, "class not found")
		}
		s.log.Error(ctx, err, "get class failed", "class_id", classID, "school_id", schoolID)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to get class")
	}

	return &ClassResponse{
		ID:          row.ID.String(),
		SchoolID:    row.SchoolID.String(),
		GradeYearID: row.GradeYearID.String(),
		StreamID:    row.StreamID.String(),
		ClassName:   row.ClassName,
		IsActive:    row.IsActive,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
	}, nil
}

// ListClasses returns a page of classes for a school.
// ListClasses returns a page of active classes for a school.
// Supports both cursor-based (keyset) and offset-based pagination.
// Fetches limit+1 rows to determine hasMore; returns at most limit rows.
func (s *Service) ListClasses(ctx context.Context, schoolID uuid.UUID, limit, offset int32, search, sortBy, sortOrder, isActive string, cursorCreatedAt time.Time, cursorID uuid.UUID) (*ClassListResponse, error) {
	var rows []storegen.Class
	var err error
	var fetchLimit int32

	// Use keyset pagination when a cursor is provided and sort is default.
	useCursor := !cursorCreatedAt.IsZero() && cursorID != uuid.Nil &&
		sortBy == "created_at" && sortOrder == "desc"

	if useCursor {
		fetchLimit = limit + 1
		rows, err = s.store.ListClassesCursor(ctx, schoolID, fetchLimit, search, isActive, cursorCreatedAt, cursorID)
	} else {
		fetchLimit = limit + 1
		rows, err = s.store.ListClasses(ctx, schoolID, fetchLimit, offset, search, sortBy, sortOrder, isActive)
	}
	if err != nil {
		s.log.Error(ctx, err, "list classes failed", "school_id", schoolID)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to list classes")
	}

	hasMore := int32(len(rows)) > fetchLimit - 1
	if hasMore {
		rows = rows[:limit]
	}

	classes := make([]ClassResponse, 0, len(rows))
	for _, row := range rows {
		classes = append(classes, ClassResponse{
			ID:          row.ID.String(),
			SchoolID:    row.SchoolID.String(),
			GradeYearID: row.GradeYearID.String(),
			StreamID:    row.StreamID.String(),
			ClassName:   row.ClassName,
			IsActive:    row.IsActive,
			CreatedAt:   row.CreatedAt,
			UpdatedAt:   row.UpdatedAt,
		})
	}

	nextCursor := ""
	if hasMore && len(classes) > 0 {
		last := classes[len(classes)-1]
		lastID, perr := uuid.Parse(last.ID)
		if perr != nil {
			return nil, apperr.New(apperr.INTERNAL_ERROR, "invalid class ID")
		}
		nextCursor = encodeCursor(last.CreatedAt, lastID)
	}

	return &ClassListResponse{
		Classes:   classes,
		Limit:     limit,
		Offset:    offset,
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

// UpdateClass updates a class.
func (s *Service) UpdateClass(ctx context.Context, classID, schoolID uuid.UUID, gradeYearID, streamID uuid.UUID, className string, isActive bool) error {
	if err := s.store.UpdateClass(ctx, classID, schoolID, gradeYearID, streamID, className, isActive); err != nil {
		s.log.Error(ctx, err, "update class failed", "class_id", classID, "school_id", schoolID)
		return apperr.New(apperr.INTERNAL_ERROR, "failed to update class")
	}

	return nil
}

// GradeYearListResponse is the response for listing grade years.
type GradeYearListResponse struct {
	GradeYears []GradeYearResponse `json:"grade_years"`
	Limit      int32               `json:"limit"`
	Offset     int32               `json:"offset"`
}

// StreamListResponse is the response for listing streams.
type StreamListResponse struct {
	Streams []StreamResponse `json:"streams"`
	Limit   int32            `json:"limit"`
	Offset  int32            `json:"offset"`
}

// ClassListResponse is the response for listing classes.
type ClassListResponse struct {
	Classes   []ClassResponse `json:"classes"`
	Limit     int32           `json:"limit"`
	Offset    int32           `json:"offset"`
	NextCursor string          `json:"next_cursor,omitempty"`
	HasMore    bool            `json:"has_more"`
}
