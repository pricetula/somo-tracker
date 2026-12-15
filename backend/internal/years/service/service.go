package service

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	storegen "somotracker/internal/years/store/gen"
	"somotracker/internal/platform/apperr"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/logger"
	"somotracker/internal/years/store"
)

// Service handles academic year business logic.
type Service struct {
	store store.StoreInterface
	cfg   *config.Config
	log   *logger.Logger
}

// New creates a years service.
func New(s store.StoreInterface, cfg *config.Config, log *logger.Logger) *Service {
	return &Service{store: s, cfg: cfg, log: log}
}

// AcademicYearResponse represents an academic year.
type AcademicYearResponse struct {
	ID        string    `json:"id"`
	SchoolID  string    `json:"school_id"`
	YearLabel string    `json:"year_label"`
	StartDate string    `json:"start_date"`
	EndDate   string    `json:"end_date"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// AcademicYearInput represents input for creating/updating an academic year.
type AcademicYearInput struct {
	YearLabel string `json:"year_label" validate:"required,max=64"`
	StartDate string `json:"start_date" validate:"required,datetime=2006-01-02"`
	EndDate   string `json:"end_date" validate:"required,datetime=2006-01-02"`
	IsActive  bool   `json:"is_active"`
}

// ListAcademicYears returns a page of academic years for a school.
func (s *Service) ListAcademicYears(ctx context.Context, schoolID uuid.UUID, limit, offset int32) ([]AcademicYearResponse, error) {
	years, err := s.store.ListAcademicYearsPage(ctx, schoolID, limit, offset)
	if err != nil {
		return nil, apperr.New(apperr.INTERNAL_ERROR, "list academic years failed")
	}

	resp := make([]AcademicYearResponse, len(years))
	for i, y := range years {
		resp[i] = AcademicYearResponse{
			ID:        y.ID.String(),
			SchoolID:  y.SchoolID.String(),
			YearLabel: y.YearLabel,
			StartDate: y.StartDate.Format("2006-01-02"),
			EndDate:   y.EndDate.Format("2006-01-02"),
			IsActive:  y.IsActive,
			CreatedAt: y.CreatedAt,
			UpdatedAt: y.UpdatedAt,
		}
	}
	return resp, nil
}

// CreateAcademicYear creates a new academic year for a school.
func (s *Service) CreateAcademicYear(ctx context.Context, schoolID uuid.UUID, input AcademicYearInput) (*AcademicYearResponse, error) {
	startDate, err := time.Parse("2006-01-02", input.StartDate)
	if err != nil {
		return nil, apperr.New(apperr.INVALID_REQUEST, "invalid start_date")
	}
	endDate, err := time.Parse("2006-01-02", input.EndDate)
	if err != nil {
		return nil, apperr.New(apperr.INVALID_REQUEST, "invalid end_date")
	}

	year, err := s.store.CreateAcademicYear(ctx, schoolID, input.YearLabel, startDate, endDate, input.IsActive)
	if err != nil {
		return nil, apperr.New(apperr.INTERNAL_ERROR, "create academic year failed")
	}

	return &AcademicYearResponse{
		ID:        year.ID.String(),
		SchoolID:  year.SchoolID.String(),
		YearLabel: year.YearLabel,
		StartDate: year.StartDate.Format("2006-01-02"),
		EndDate:   year.EndDate.Format("2006-01-02"),
		IsActive:  year.IsActive,
		CreatedAt: year.CreatedAt,
		UpdatedAt: year.UpdatedAt,
	}, nil
}

// UpdateAcademicYear updates an academic year, scoped to the given school.
func (s *Service) UpdateAcademicYear(ctx context.Context, yearID, schoolID uuid.UUID, input AcademicYearInput) error {
	startDate, err := time.Parse("2006-01-02", input.StartDate)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid start_date")
	}
	endDate, err := time.Parse("2006-01-02", input.EndDate)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid end_date")
	}

	if err := s.store.UpdateAcademicYear(ctx, yearID, schoolID, input.YearLabel, startDate, endDate, input.IsActive); err != nil {
		if err == sql.ErrNoRows {
			return apperr.New(apperr.NOT_FOUND, "academic year not found")
		}
		return apperr.New(apperr.INTERNAL_ERROR, "update academic year failed")
	}
	return nil
}

// GetAcademicYearByID returns an academic year by ID (for cross-package use).
func (s *Service) GetAcademicYearByID(ctx context.Context, yearID uuid.UUID) (*storegen.GetAcademicYearByIDRow, error) {
	return s.store.GetAcademicYearByID(ctx, yearID)
}
