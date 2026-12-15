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
	CreatedAt      time.Time `json:"created_at"`
}

// CreateAcademicTermInput represents input for creating an academic term.
type CreateAcademicTermInput struct {
	YearID    string `json:"year_id" validate:"required,uuid"`
	TermName  string `json:"term_name" validate:"required,max=128"`
	StartDate string `json:"start_date" validate:"required,datetime=2006-01-02"`
	EndDate   string `json:"end_date" validate:"required,datetime=2006-01-02"`
	SortOrder int32  `json:"sort_order" validate:"gte=0,lte=1000"`
}

// UpdateAcademicTermInput represents input for updating an academic term.
type UpdateAcademicTermInput struct {
	YearID    string `json:"year_id" validate:"required,uuid"`
	TermName  string `json:"term_name" validate:"required,max=128"`
	StartDate string `json:"start_date" validate:"required,datetime=2006-01-02"`
	EndDate   string `json:"end_date" validate:"required,datetime=2006-01-02"`
	SortOrder int32  `json:"sort_order" validate:"gte=0,lte=1000"`
}

// CreateAcademicTerm creates a new academic term for a school.
func (s *Service) CreateAcademicTerm(ctx context.Context, schoolID, yearID uuid.UUID, input CreateAcademicTermInput) (*AcademicTermResponse, error) {
	// Verify the academic year belongs to the active school (BOLA check)
	year, err := s.store.GetAcademicYearByID(ctx, yearID)
	if err != nil {
		return nil, apperr.New(apperr.NOT_FOUND, "academic year not found")
	}
	if year.SchoolID != schoolID {
		return nil, apperr.New(apperr.INVALID_REQUEST, "academic year does not belong to this school")
	}

	startDate, err := time.Parse("2006-01-02", input.StartDate)
	if err != nil {
		return nil, apperr.New(apperr.INVALID_REQUEST, "invalid start_date")
	}
	endDate, err := time.Parse("2006-01-02", input.EndDate)
	if err != nil {
		return nil, apperr.New(apperr.INVALID_REQUEST, "invalid end_date")
	}

	term, err := s.store.CreateAcademicTerm(ctx, schoolID, yearID, input.TermName, startDate, endDate, input.SortOrder)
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
		tr := toTermResponse(&t)
		resp[i] = tr
	}
	return resp, nil
}

// UpdateAcademicTerm updates an academic term.
func (s *Service) UpdateAcademicTerm(ctx context.Context, termID, schoolID, yearID uuid.UUID, input UpdateAcademicTermInput) error {
	startDate, err := time.Parse("2006-01-02", input.StartDate)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid start_date")
	}
	endDate, err := time.Parse("2006-01-02", input.EndDate)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid end_date")
	}

	if err := s.store.UpdateAcademicTerm(ctx, termID, schoolID, yearID, input.TermName, startDate, endDate, input.SortOrder); err != nil {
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

		if _, err := store.UpsertAcademicTerm(ctx, schoolID, academicYearID, term.name, startDate, endDate, term.sortOrder); err != nil {
			return err
		}
	}
	return nil
}

func toTermResponse(term *storegen.AcademicTerm) AcademicTermResponse {
	return AcademicTermResponse{
		ID:             term.ID.String(),
		SchoolID:       term.SchoolID.String(),
		AcademicYearID: term.AcademicYearID.String(),
		TermName:       term.TermName,
		StartDate:      term.StartDate.Format("2006-01-02"),
		EndDate:        term.EndDate.Format("2006-01-02"),
		SortOrder:      term.SortOrder,
		CreatedAt:      term.CreatedAt,
	}
}
