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
	"somotracker/internal/admins/store"
)

// Service handles admin business logic.
type Service struct {
	store store.StoreInterface
	cfg   *config.Config
	log   *logger.Logger
}

// New creates an admins service.
func New(s store.StoreInterface, cfg *config.Config, log *logger.Logger) *Service {
	return &Service{
		store: s,
		cfg:   cfg,
		log:   log,
	}
}

// AdminResponse represents an admin in the API response.
type AdminResponse struct {
	ID           string    `json:"id"`
	Email        string    `json:"email"`
	Name         string    `json:"name,omitempty"`
	Status       string    `json:"status"`
	EmailVerified bool     `json:"email_verified"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	Role         string    `json:"role"`
}

// AdminListResponse is the response for listing admins.
type AdminListResponse struct {
	Admins []AdminResponse `json:"admins"`
	Limit  int32           `json:"limit"`
	Offset int32           `json:"offset"`
}

// ListAdmins returns a page of admins for a school.
func (s *Service) ListAdmins(ctx context.Context, schoolID uuid.UUID, limit, offset int32) (*AdminListResponse, error) {
	rows, err := s.store.ListAdmins(ctx, schoolID, limit, offset)
	if err != nil {
		s.log.Error(ctx, err, "list admins failed", "school_id", schoolID)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to list admins")
	}

	admins := make([]AdminResponse, 0, len(rows))
	for _, row := range rows {
		admins = append(admins, AdminResponse{
			ID:           row.ID,
			Email:        row.Email,
			Name:         row.Name,
			Status:       row.Status,
			EmailVerified: row.EmailVerifiedAt.Valid,
			CreatedAt:    parseTime(row.CreatedAt),
			UpdatedAt:    parseTime(row.UpdatedAt),
			Role:         row.Role,
		})
	}

	return &AdminListResponse{
		Admins: admins,
		Limit:  limit,
		Offset: offset,
	}, nil
}

// GetAdmin returns a single admin by ID within a school.
func (s *Service) GetAdmin(ctx context.Context, adminID, schoolID uuid.UUID) (*AdminResponse, error) {
	row, err := s.store.GetAdminByID(ctx, adminID, schoolID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperr.New(apperr.NOT_FOUND, "admin not found")
		}
		s.log.Error(ctx, err, "get admin failed", "admin_id", adminID, "school_id", schoolID)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to get admin")
	}

	return &AdminResponse{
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
