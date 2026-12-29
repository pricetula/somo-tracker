package service

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"somotracker/internal/platform/apperr"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/logger"
	"somotracker/internal/years/store"
	storegen "somotracker/internal/years/store/gen"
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
	IsLocked  bool      `json:"is_locked"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// AcademicYearInput represents input for creating/updating an academic year.
type AcademicYearInput struct {
	YearLabel string `json:"year_label" validate:"required,max=64"`
	StartDate string `json:"start_date" validate:"required,datetime=2006-01-02"`
	EndDate   string `json:"end_date" validate:"required,datetime=2006-01-02"`
	IsActive  bool   `json:"is_active"`
	IsLocked  bool   `json:"is_locked"`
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
			IsLocked:  y.IsLocked,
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

	year, err := s.store.CreateAcademicYear(ctx, schoolID, input.YearLabel, startDate, endDate, input.IsActive, input.IsLocked)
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
		IsLocked:  year.IsLocked,
		CreatedAt: year.CreatedAt,
		UpdatedAt: year.UpdatedAt,
	}, nil
}

// UpdateAcademicYear updates an academic year, scoped to the given school.
// Returns 412 Precondition Failed if the year is locked.
func (s *Service) UpdateAcademicYear(ctx context.Context, yearID, schoolID uuid.UUID, input AcademicYearInput) error {
	year, err := s.store.GetAcademicYearByID(ctx, yearID)
	if err != nil {
		if err == sql.ErrNoRows {
			return apperr.New(apperr.NOT_FOUND, "academic year not found")
		}
		return apperr.New(apperr.INTERNAL_ERROR, "update academic year failed")
	}
	if year.SchoolID != schoolID {
		return apperr.New(apperr.FORBIDDEN, "academic year does not belong to this school")
	}
	if year.IsLocked {
		return apperr.New(apperr.PRECONDITION_FAILED, "this academic period is locked and cannot be modified")
	}

	startDate, err := time.Parse("2006-01-02", input.StartDate)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid start_date")
	}
	endDate, err := time.Parse("2006-01-02", input.EndDate)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid end_date")
	}

	if err := s.store.UpdateAcademicYear(ctx, yearID, schoolID, input.YearLabel, startDate, endDate, input.IsActive, input.IsLocked); err != nil {
		if err == sql.ErrNoRows {
			return apperr.New(apperr.NOT_FOUND, "academic year not found")
		}
		return apperr.New(apperr.INTERNAL_ERROR, "update academic year failed")
	}
	return nil
}

// GetActiveAcademicYear returns the single active academic year for a school.
func (s *Service) GetActiveAcademicYear(ctx context.Context, schoolID uuid.UUID) (*AcademicYearResponse, error) {
	year, err := s.store.GetActiveAcademicYear(ctx, schoolID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, apperr.New(apperr.NOT_FOUND, "no active academic year found")
		}
		return nil, apperr.New(apperr.INTERNAL_ERROR, "get active academic year failed")
	}
	return &AcademicYearResponse{
		ID:        year.ID.String(),
		SchoolID:  year.SchoolID.String(),
		YearLabel: year.YearLabel,
		StartDate: year.StartDate.Format("2006-01-02"),
		EndDate:   year.EndDate.Format("2006-01-02"),
		IsActive:  year.IsActive,
		IsLocked:  year.IsLocked,
		CreatedAt: year.CreatedAt,
		UpdatedAt: year.UpdatedAt,
	}, nil
}

// LockAcademicYear locks an academic year, making it read-only.
func (s *Service) LockAcademicYear(ctx context.Context, yearID, schoolID uuid.UUID) error {
	year, err := s.store.GetAcademicYearByID(ctx, yearID)
	if err != nil {
		if err == sql.ErrNoRows {
			return apperr.New(apperr.NOT_FOUND, "academic year not found")
		}
		return apperr.New(apperr.INTERNAL_ERROR, "lock academic year failed")
	}
	if year.SchoolID != schoolID {
		return apperr.New(apperr.FORBIDDEN, "academic year does not belong to this school")
	}
	if year.IsLocked {
		return apperr.New(apperr.PRECONDITION_FAILED, "academic year is already locked")
	}

	if err := s.store.UpdateAcademicYear(ctx, yearID, schoolID, year.YearLabel, year.StartDate, year.EndDate, year.IsActive, true); err != nil {
		return apperr.New(apperr.INTERNAL_ERROR, "lock academic year failed")
	}
	return nil
}

// UnlockAcademicYear unlocks an academic year, allowing modifications again.
func (s *Service) UnlockAcademicYear(ctx context.Context, yearID, schoolID uuid.UUID) error {
	year, err := s.store.GetAcademicYearByID(ctx, yearID)
	if err != nil {
		if err == sql.ErrNoRows {
			return apperr.New(apperr.NOT_FOUND, "academic year not found")
		}
		return apperr.New(apperr.INTERNAL_ERROR, "unlock academic year failed")
	}
	if year.SchoolID != schoolID {
		return apperr.New(apperr.FORBIDDEN, "academic year does not belong to this school")
	}
	if !year.IsLocked {
		return apperr.New(apperr.PRECONDITION_FAILED, "academic year is not locked")
	}

	if err := s.store.UpdateAcademicYear(ctx, yearID, schoolID, year.YearLabel, year.StartDate, year.EndDate, year.IsActive, false); err != nil {
		return apperr.New(apperr.INTERNAL_ERROR, "unlock academic year failed")
	}
	return nil
}

// GetAcademicYearByID returns an academic year by ID (for cross-package use).
func (s *Service) GetAcademicYearByID(ctx context.Context, yearID uuid.UUID) (*storegen.GetAcademicYearByIDRow, error) {
	return s.store.GetAcademicYearByID(ctx, yearID)
}

// EnsureDefaultAcademicYear creates the school's default academic year for
// the given calendar year if it does not exist yet, and returns its ID. It is
// idempotent, so it can be re-run safely.
//
// When tx is non-nil the write runs inside that transaction, which keeps it
// atomic with the rest of the onboarding mutations.
func (s *Service) EnsureDefaultAcademicYear(ctx context.Context, tx *sql.Tx, schoolID uuid.UUID, year time.Time) (uuid.UUID, error) {
	yearLabel := fmt.Sprintf("%d-%d", year.Year(), year.Year()+1)
	startDate := time.Date(year.Year(), 1, 1, 0, 0, 0, 0, time.UTC)
	endDate := time.Date(year.Year()+1, 12, 31, 0, 0, 0, 0, time.UTC)

	store := s.store
	if tx != nil {
		store = s.store.WithTx(tx)
	}

	academicYear, err := store.UpsertAcademicYear(ctx, schoolID, yearLabel, startDate, endDate, true, false)
	if err != nil {
		return uuid.Nil, err
	}
	return academicYear.ID, nil
}
