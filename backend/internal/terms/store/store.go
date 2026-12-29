package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	storegen "somotracker/internal/terms/store/gen"
)

// Store wraps sqlc-generated queries for the academic terms domain.
type Store struct {
	q *storegen.Queries
}

// New creates a terms store.
func New(q *storegen.Queries) *Store {
	return &Store{q: q}
}

// WithTx returns a Store bound to the given transaction.
func (s *Store) WithTx(tx *sql.Tx) StoreInterface {
	return &Store{q: s.q.WithTx(tx)}
}

// CreateAcademicTerm creates a new academic term for a school.
func (s *Store) CreateAcademicTerm(ctx context.Context, schoolID, academicYearID uuid.UUID, termName string, startDate, endDate time.Time, sortOrder int32, isActive, isLocked bool) (*storegen.CreateAcademicTermRow, error) {
	term, err := s.q.CreateAcademicTerm(ctx, storegen.CreateAcademicTermParams{
		SchoolID:       schoolID,
		AcademicYearID: academicYearID,
		TermName:       termName,
		StartDate:      startDate,
		EndDate:        endDate,
		SortOrder:      sortOrder,
		IsActive:       isActive,
		IsLocked:       isLocked,
	})
	if err != nil {
		return nil, err
	}
	return &term, nil
}

// ListAcademicTerms returns a page of academic terms for a school and year.
func (s *Store) ListAcademicTerms(ctx context.Context, schoolID, academicYearID uuid.UUID, limit, offset int32) ([]storegen.ListAcademicTermsRow, error) {
	return s.q.ListAcademicTerms(ctx, storegen.ListAcademicTermsParams{
		SchoolID:       schoolID,
		AcademicYearID: academicYearID,
		Limit:          limit,
		Offset:         offset,
	})
}

// UpdateAcademicTerm updates an academic term, scoped to the given school and year.
func (s *Store) UpdateAcademicTerm(ctx context.Context, termID, schoolID, academicYearID uuid.UUID, termName string, startDate, endDate time.Time, sortOrder int32, isActive, isLocked bool) error {
	result, err := s.q.UpdateAcademicTerm(ctx, storegen.UpdateAcademicTermParams{
		ID:             termID,
		SchoolID:       schoolID,
		AcademicYearID: academicYearID,
		TermName:       termName,
		StartDate:      startDate,
		EndDate:        endDate,
		SortOrder:      sortOrder,
		IsActive:       isActive,
		IsLocked:       isLocked,
	})
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// GetActiveAcademicTerm returns the active academic term for a school and year.
func (s *Store) GetActiveAcademicTerm(ctx context.Context, schoolID, academicYearID uuid.UUID) (*storegen.GetActiveAcademicTermRow, error) {
	term, err := s.q.GetActiveAcademicTerm(ctx, storegen.GetActiveAcademicTermParams{
		SchoolID:       schoolID,
		AcademicYearID: academicYearID,
	})
	if err != nil {
		return nil, err
	}
	return &term, nil
}

// GetAcademicYearByID returns an academic year by ID, used for ownership checks.
func (s *Store) GetAcademicYearByID(ctx context.Context, yearID uuid.UUID) (*storegen.GetAcademicYearByIDRow, error) {
	year, err := s.q.GetAcademicYearByID(ctx, yearID)
	if err != nil {
		return nil, err
	}
	return &year, nil
}

// GetAcademicTermByID returns an academic term by ID, used for ownership checks.
func (s *Store) GetAcademicTermByID(ctx context.Context, termID, schoolID uuid.UUID) (*storegen.GetAcademicTermByIDRow, error) {
	term, err := s.q.GetAcademicTermByID(ctx, storegen.GetAcademicTermByIDParams{
		ID:       termID,
		SchoolID: schoolID,
	})
	if err != nil {
		return nil, err
	}
	return &term, nil
}

// UpsertAcademicTerm creates or updates the academic term identified by the
// school, academic year, and sort order. It is idempotent, so it can be
// re-run safely.
func (s *Store) UpsertAcademicTerm(ctx context.Context, schoolID, academicYearID uuid.UUID, termName string, startDate, endDate time.Time, sortOrder int32, isActive, isLocked bool) (*storegen.UpsertAcademicTermRow, error) {
	term, err := s.q.UpsertAcademicTerm(ctx, storegen.UpsertAcademicTermParams{
		SchoolID:       schoolID,
		AcademicYearID: academicYearID,
		TermName:       termName,
		StartDate:      startDate,
		EndDate:        endDate,
		SortOrder:      sortOrder,
		IsActive:       isActive,
		IsLocked:       isLocked,
	})
	if err != nil {
		return nil, err
	}
	return &term, nil
}
