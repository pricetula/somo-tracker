package service

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"somotracker/internal/platform/apperr"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/logger"
	"somotracker/internal/viewers/store"
)

// Service handles viewer business logic.
type Service struct {
	store store.StoreInterface
	cfg   *config.Config
	log   *logger.Logger
}

// New creates a viewers service.
func New(s store.StoreInterface, cfg *config.Config, log *logger.Logger) *Service {
	return &Service{
		store: s,
		cfg:   cfg,
		log:   log,
	}
}

// ViewerResponse represents a viewer in the API response.
type ViewerResponse struct {
	ID               string    `json:"id"`
	Email            string    `json:"email"`
	Name             string    `json:"name,omitempty"`
	Status           string    `json:"status"`
	EmailVerified    bool      `json:"email_verified"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
	Role             string    `json:"role"`
}

// ViewerListResponse is the response for listing viewers.
type ViewerListResponse struct {
	Viewers []ViewerResponse `json:"viewers"`
	Limit   int32            `json:"limit"`
	Offset  int32            `json:"offset"`
}

// ListViewers returns a page of viewers for a school.
func (s *Service) ListViewers(ctx context.Context, schoolID uuid.UUID, limit, offset int32) (*ViewerListResponse, error) {
	rows, err := s.store.ListViewers(ctx, schoolID, limit, offset)
	if err != nil {
		s.log.Error(ctx, err, "list viewers failed", "school_id", schoolID)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to list viewers")
	}

	viewers := make([]ViewerResponse, 0, len(rows))
	for _, row := range rows {
		viewers = append(viewers, ViewerResponse{
			ID:          row.ID,
			Email:       row.Email,
			Name:        row.Name,
			Status:      row.Status,
			EmailVerified: row.EmailVerifiedAt.Valid,
			CreatedAt:   parseTime(row.CreatedAt),
			UpdatedAt:   parseTime(row.UpdatedAt),
			Role:        row.Role,
		})
	}

	return &ViewerListResponse{
		Viewers: viewers,
		Limit:   limit,
		Offset:  offset,
	}, nil
}

// GetViewer returns a single viewer by ID within a school.
func (s *Service) GetViewer(ctx context.Context, viewerID, schoolID uuid.UUID) (*ViewerResponse, error) {
	row, err := s.store.GetViewerByID(ctx, viewerID, schoolID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperr.New(apperr.NOT_FOUND, "viewer not found")
		}
		s.log.Error(ctx, err, "get viewer failed", "viewer_id", viewerID, "school_id", schoolID)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to get viewer")
	}

	return &ViewerResponse{
		ID:           row.ID,
		Email:        row.Email,
		Name:         row.Name,
		Status:       row.Status,
		EmailVerified: row.EmailVerifiedAt.Valid,
		CreatedAt:    parseTime(row.CreatedAt),
		UpdatedAt:    parseTime(row.UpdatedAt),
		Role:         row.Role,
	}, nil
}

// parseTime parses a time string, returning zero time on failure.
func parseTime(s string) time.Time {
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t
	}
	return time.Time{}
}
