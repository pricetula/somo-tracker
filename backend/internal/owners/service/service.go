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
	"somotracker/internal/owners/store"
)

// Service handles owner business logic.
type Service struct {
	store store.StoreInterface
	cfg   *config.Config
	log   *logger.Logger
}

// New creates an owners service.
func New(s store.StoreInterface, cfg *config.Config, log *logger.Logger) *Service {
	return &Service{
		store: s,
		cfg:   cfg,
		log:   log,
	}
}

// OwnerResponse represents an owner in the API response.
type OwnerResponse struct {
	ID           string    `json:"id"`
	Email        string    `json:"email"`
	Name         string    `json:"name,omitempty"`
	Status       string    `json:"status"`
	EmailVerified bool     `json:"email_verified"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	Role         string    `json:"role"`
}

// OwnerListResponse is the response for listing owners.
type OwnerListResponse struct {
	Owners []OwnerResponse `json:"owners"`
	Limit  int32           `json:"limit"`
	Offset int32           `json:"offset"`
}

// ListOwners returns a page of owners for a school.
func (s *Service) ListOwners(ctx context.Context, schoolID uuid.UUID, limit, offset int32) (*OwnerListResponse, error) {
	rows, err := s.store.ListOwners(ctx, schoolID, limit, offset)
	if err != nil {
		s.log.Error(ctx, err, "list owners failed", "school_id", schoolID)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to list owners")
	}

	owners := make([]OwnerResponse, 0, len(rows))
	for _, row := range rows {
		owners = append(owners, OwnerResponse{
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

	return &OwnerListResponse{
		Owners: owners,
		Limit:  limit,
		Offset: offset,
	}, nil
}

// GetOwner returns a single owner by ID within a school.
func (s *Service) GetOwner(ctx context.Context, ownerID, schoolID uuid.UUID) (*OwnerResponse, error) {
	row, err := s.store.GetOwnerByID(ctx, ownerID, schoolID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperr.New(apperr.NOT_FOUND, "owner not found")
		}
		s.log.Error(ctx, err, "get owner failed", "owner_id", ownerID, "school_id", schoolID)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to get owner")
	}

	return &OwnerResponse{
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
