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
	Owners   []OwnerResponse `json:"owners"`
	Limit    int32           `json:"limit"`
	Offset   int32           `json:"offset"`
	NextCursor string         `json:"next_cursor,omitempty"`
	HasMore   bool            `json:"has_more"`
}

// ListOwners returns a page of owners for a school.
// Supports both cursor-based (keyset) and offset-based pagination.
// Fetches limit+1 rows to determine hasMore; returns at most limit rows.
func (s *Service) ListOwners(ctx context.Context, schoolID uuid.UUID, limit, offset int32, search, sortBy, sortOrder, statuses string, cursorCreatedAt time.Time, cursorID uuid.UUID) (*OwnerListResponse, error) {
	var rows []store.Owner
	var err error
	var fetchLimit int32

	useCursor := !cursorCreatedAt.IsZero() && cursorID != uuid.Nil &&
		sortBy == "created_at" && sortOrder == "desc"

	if useCursor {
		fetchLimit = limit + 1
		rows, err = s.store.ListOwnersCursor(ctx, schoolID, fetchLimit, search, statuses, cursorCreatedAt, cursorID)
	} else {
		fetchLimit = limit + 1
		rows, err = s.store.ListOwners(ctx, schoolID, fetchLimit, offset, search, sortBy, sortOrder, statuses)
	}
	if err != nil {
		s.log.Error(ctx, err, "list owners failed", "school_id", schoolID)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to list owners")
	}

	hasMore := int32(len(rows)) > fetchLimit - 1
	if hasMore {
		rows = rows[:limit]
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

	nextCursor := ""
	if hasMore && len(owners) > 0 {
		last := owners[len(owners)-1]
		lastID, perr := uuid.Parse(last.ID)
		if perr != nil {
			return nil, apperr.New(apperr.INTERNAL_ERROR, "invalid owner ID")
		}
		nextCursor = encodeCursor(last.CreatedAt, lastID)
	}

	return &OwnerListResponse{
		Owners:   owners,
		Limit:    limit,
		Offset:   offset,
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
