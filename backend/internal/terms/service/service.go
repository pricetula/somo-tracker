package service

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"somotracker/internal/platform/apperr"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/logger"
	"somotracker/internal/terms/store"
	storegen "somotracker/internal/terms/store/gen"
)

// Service handles academic term business logic.
type Service struct {
	store store.StoreInterface
	cfg   *config.Config
	log   *logger.Logger
}

// New creates a terms service.
func New(s store.StoreInterface, cfg *config.Config, log *logger.Logger) *Service {
	return &Service{store: s, cfg: cfg, log: log}
}

// AcademicTermResponse represents an academic term.
type AcademicTermResponse struct {
	ID             string    `json:"id"`
	SchoolID       string    `json:"school_id"`
	AcademicYearID string    `json:"academic_year_id"`
	TermName       string    `json:"term_name"`
	StartDate      string    `json:"start_date"`
	EndDate        string    `json:"end_date"`
	SortOrder      int32     `json:"sort_order"`
	IsActive       bool      `json:"is_active"`
	IsLocked       bool      `json:"is_locked"`
	CreatedAt      time.Time `json:"created_at"`
}

// CreateAcademicTermInput represents input for creating an academic term.
type CreateAcademicTermInput struct {
	YearID    string `json:"year_id" validate:"required,uuid"`
	TermName  string `json:"term_name" validate:"required,max=128"`
	StartDate string `json:"start_date" validate:"required,datetime=2006-01-02"`
	EndDate   string `json:"end_date" validate:"required,datetime=2006-01-02"`
	SortOrder int32  `json:"sort_order" validate:"gte=0,lte=1000"`
	IsActive  bool   `json:"is_active"`
	IsLocked  bool   `json:"is_locked"`
}

// UpdateAcademicTermInput represents input for updating an academic term.
type UpdateAcademicTermInput struct {
	YearID    string `json:"year_id" validate:"required,uuid"`
	TermName  string `json:"term_name" validate:"required,max=128"`
	StartDate string `json:"start_date" validate:"required,datetime=2006-01-02"`
	EndDate   string `json:"end_date" validate:"required,datetime=2006-01-02"`
	SortOrder int32  `json:"sort_order" validate:"gte=0,lte=1000"`
	IsActive  bool   `json:"is_active"`
	IsLocked  bool   `json:"is_locked"`
}

// CreateAcademicTerm creates a new academic term for a school.
// Returns 412 Precondition Failed if the parent academic year is locked.
func (s *Service) CreateAcademicTerm(ctx context.Context, schoolID, yearID uuid.UUID, input CreateAcademicTermInput) (*AcademicTermResponse, error) {
	// Verify the academic year belongs to the active school (BOLA check)
	year, err := s.store.GetAcademicYearByID(ctx, yearID)
	if err != nil {
		return nil, apperr.New(apperr.NOT_FOUND, "academic year not found")
	}
	if year.SchoolID != schoolID {
		return nil, apperr.New(apperr.INVALID_REQUEST, "academic year does not belong to this school")
	}
	if year.IsLocked {
		return nil, apperr.New(apperr.PRECONDITION_FAILED, "this academic period is locked and cannot be modified")
	}

	startDate, err := time.Parse("2006-01-02", input.StartDate)
	if err != nil {
		return nil, apperr.New(apperr.INVALID_REQUEST, "invalid start_date")
	}
	endDate, err := time.Parse("2006-01-02", input.EndDate)
	if err != nil {
		return nil, apperr.New(apperr.INVALID_REQUEST, "invalid end_date")
	}

	term, err := s.store.CreateAcademicTerm(ctx, schoolID, yearID, input.TermName, startDate, endDate, input.SortOrder, input.IsActive, input.IsLocked)
	if err != nil {
		return nil, apperr.New(apperr.INTERNAL_ERROR, "create term failed")
	}

	resp := toTermResponse(term)
	return &resp, nil
}

// ListAcademicTerms returns a page of academic terms for a school and year.
func (s *Service) ListAcademicTerms(ctx context.Context, schoolID, yearID uuid.UUID, limit, offset int32) ([]AcademicTermResponse, error) {
	// Verify the academic year belongs to the active school (BOLA check)
	year, err := s.store.GetAcademicYearByID(ctx, yearID)
	if err != nil {
		return nil, apperr.New(apperr.NOT_FOUND, "academic year not found")
	}
	if year.SchoolID != schoolID {
		return nil, apperr.New(apperr.INVALID_REQUEST, "academic year does not belong to this school")
	}

	terms, err := s.store.ListAcademicTerms(ctx, schoolID, yearID, limit, offset)
	if err != nil {
		return nil, apperr.New(apperr.INTERNAL_ERROR, "list terms failed")
	}

	resp := make([]AcademicTermResponse, len(terms))
	for i, t := range terms {
		resp[i] = toTermResponse(&t)
	}
	return resp, nil
}

// GetAcademicTermByID returns an academic term by ID.
func (s *Service) GetAcademicTermByID(ctx context.Context, termID, schoolID uuid.UUID) (*AcademicTermResponse, error) {
	term, err := s.store.GetAcademicTermByID(ctx, termID, schoolID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, apperr.New(apperr.NOT_FOUND, "academic term not found")
		}
		return nil, apperr.New(apperr.INTERNAL_ERROR, "get academic term failed")
	}
	resp := toTermResponse(term)
	return &resp, nil
}

// UpdateAcademicTerm updates an academic term.
// Returns 412 Precondition Failed if the term is locked.
func (s *Service) UpdateAcademicTerm(ctx context.Context, termID, schoolID, yearID uuid.UUID, input UpdateAcademicTermInput) error {
	term, err := s.store.GetAcademicTermByID(ctx, termID, schoolID)
	if err != nil {
		if err == sql.ErrNoRows {
			return apperr.New(apperr.NOT_FOUND, "academic term not found")
		}
		return apperr.New(apperr.INTERNAL_ERROR, "update term failed")
	}
	if term.IsLocked {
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

	if err := s.store.UpdateAcademicTerm(ctx, termID, schoolID, yearID, input.TermName, startDate, endDate, input.SortOrder, input.IsActive, input.IsLocked); err != nil {
		if err == sql.ErrNoRows {
			return apperr.New(apperr.NOT_FOUND, "academic term not found")
		}
		return apperr.New(apperr.INTERNAL_ERROR, "update term failed")
	}
	return nil
}

// EnsureDefaultTerms creates the school's default three-term structure for the
// given academic year if it does not exist yet. It is idempotent, so it can be
// re-run safely.
//
// When tx is non-nil the writes run inside that transaction, which keeps them
// atomic with the rest of the onboarding mutations.
func (s *Service) EnsureDefaultTerms(ctx context.Context, tx *sql.Tx, schoolID, academicYearID uuid.UUID, year time.Time) error {
	store := s.store
	if tx != nil {
		store = s.store.WithTx(tx)
	}

	terms := []struct {
		name      string
		sortOrder int32
		start     time.Month
		end       time.Month
	}{
		{"Term 1", 1, time.January, time.March},
		{"Term 2", 2, time.April, time.June},
		{"Term 3", 3, time.July, time.September},
	}

	for _, term := range terms {
		startDate := time.Date(year.Year(), term.start, 1, 0, 0, 0, 0, time.UTC)
		endDate := time.Date(year.Year(), term.end, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 1, -1)

		if _, err := store.UpsertAcademicTerm(ctx, schoolID, academicYearID, term.name, startDate, endDate, term.sortOrder, false, false); err != nil {
			return err
		}
	}
	return nil
}

// GetActiveAcademicTerm returns the active academic term for a school and year.
func (s *Service) GetActiveAcademicTerm(ctx context.Context, schoolID, yearID uuid.UUID) (*AcademicTermResponse, error) {
	term, err := s.store.GetActiveAcademicTerm(ctx, schoolID, yearID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, apperr.New(apperr.NOT_FOUND, "no active academic term found")
		}
		return nil, apperr.New(apperr.INTERNAL_ERROR, "get active academic term failed")
	}
	resp := toTermResponse(term)
	return &resp, nil
}

// LockAcademicTerm locks an academic term, making it read-only.
func (s *Service) LockAcademicTerm(ctx context.Context, termID, schoolID uuid.UUID) error {
	term, err := s.store.GetAcademicTermByID(ctx, termID, schoolID)
	if err != nil {
		if err == sql.ErrNoRows {
			return apperr.New(apperr.NOT_FOUND, "academic term not found")
		}
		return apperr.New(apperr.INTERNAL_ERROR, "lock academic term failed")
	}
	if term.IsLocked {
		return apperr.New(apperr.PRECONDITION_FAILED, "academic term is already locked")
	}

	if err := s.store.UpdateAcademicTerm(ctx, termID, schoolID, term.AcademicYearID, term.TermName, term.StartDate, term.EndDate, term.SortOrder, term.IsActive, true); err != nil {
		return apperr.New(apperr.INTERNAL_ERROR, "lock academic term failed")
	}
	return nil
}

// UnlockAcademicTerm unlocks an academic term, allowing modifications again.
func (s *Service) UnlockAcademicTerm(ctx context.Context, termID, schoolID uuid.UUID) error {
	term, err := s.store.GetAcademicTermByID(ctx, termID, schoolID)
	if err != nil {
		if err == sql.ErrNoRows {
			return apperr.New(apperr.NOT_FOUND, "academic term not found")
		}
		return apperr.New(apperr.INTERNAL_ERROR, "unlock academic term failed")
	}
	if !term.IsLocked {
		return apperr.New(apperr.PRECONDITION_FAILED, "academic term is not locked")
	}

	if err := s.store.UpdateAcademicTerm(ctx, termID, schoolID, term.AcademicYearID, term.TermName, term.StartDate, term.EndDate, term.SortOrder, term.IsActive, false); err != nil {
		return apperr.New(apperr.INTERNAL_ERROR, "unlock academic term failed")
	}
	return nil
}

// toTermResponse converts any term row type to an API response.
func toTermResponse(r any) AcademicTermResponse {
	switch v := r.(type) {
	case *storegen.CreateAcademicTermRow:
		return termResponseFromRow(v)
	case *storegen.ListAcademicTermsRow:
		return termResponseFromRow(v)
	case *storegen.GetAcademicTermByIDRow:
		return termResponseFromRow(v)
	case *storegen.UpsertAcademicTermRow:
		return termResponseFromRow(v)
	case *storegen.GetActiveAcademicTermRow:
		return termResponseFromRow(v)
	default:
		return AcademicTermResponse{}
	}
}

// termResponseFromRow converts a row with term fields to an API response.
func termResponseFromRow(r any) AcademicTermResponse {
	switch v := r.(type) {
	case *storegen.CreateAcademicTermRow:
		return AcademicTermResponse{
			ID:             v.ID.String(),
			SchoolID:       v.SchoolID.String(),
			AcademicYearID: v.AcademicYearID.String(),
			TermName:       v.TermName,
			StartDate:      v.StartDate.Format("2006-01-02"),
			EndDate:        v.EndDate.Format("2006-01-02"),
			SortOrder:      v.SortOrder,
			IsActive:       v.IsActive,
			IsLocked:       v.IsLocked,
			CreatedAt:      v.CreatedAt,
		}
	case *storegen.ListAcademicTermsRow:
		return AcademicTermResponse{
			ID:             v.ID.String(),
			SchoolID:       v.SchoolID.String(),
			AcademicYearID: v.AcademicYearID.String(),
			TermName:       v.TermName,
			StartDate:      v.StartDate.Format("2006-01-02"),
			EndDate:        v.EndDate.Format("2006-01-02"),
			SortOrder:      v.SortOrder,
			IsActive:       v.IsActive,
			IsLocked:       v.IsLocked,
			CreatedAt:      v.CreatedAt,
		}
	case *storegen.GetAcademicTermByIDRow:
		return AcademicTermResponse{
			ID:             v.ID.String(),
			SchoolID:       v.SchoolID.String(),
			AcademicYearID: v.AcademicYearID.String(),
			TermName:       v.TermName,
			StartDate:      v.StartDate.Format("2006-01-02"),
			EndDate:        v.EndDate.Format("2006-01-02"),
			SortOrder:      v.SortOrder,
			IsActive:       v.IsActive,
			IsLocked:       v.IsLocked,
			CreatedAt:      v.CreatedAt,
		}
	case *storegen.UpsertAcademicTermRow:
		return AcademicTermResponse{
			ID:             v.ID.String(),
			SchoolID:       v.SchoolID.String(),
			AcademicYearID: v.AcademicYearID.String(),
			TermName:       v.TermName,
			StartDate:      v.StartDate.Format("2006-01-02"),
			EndDate:        v.EndDate.Format("2006-01-02"),
			SortOrder:      v.SortOrder,
			IsActive:       v.IsActive,
			IsLocked:       v.IsLocked,
			CreatedAt:      v.CreatedAt,
		}
	case *storegen.GetActiveAcademicTermRow:
		return AcademicTermResponse{
			ID:             v.ID.String(),
			SchoolID:       v.SchoolID.String(),
			AcademicYearID: v.AcademicYearID.String(),
			TermName:       v.TermName,
			StartDate:      v.StartDate.Format("2006-01-02"),
			EndDate:        v.EndDate.Format("2006-01-02"),
			SortOrder:      v.SortOrder,
			IsActive:       v.IsActive,
			IsLocked:       v.IsLocked,
			CreatedAt:      v.CreatedAt,
		}
	default:
		return AcademicTermResponse{}
	}
}
