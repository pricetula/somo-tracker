package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	storegen "somotracker/internal/years/store/gen"
)

// Store wraps sqlc-generated queries for the academic years domain.
type Store struct {
	q *storegen.Queries
}

// New creates a years store.
func New(q *storegen.Queries) *Store {
	return &Store{q: q}
}

// WithTx returns a Store bound to the given transaction.
func (s *Store) WithTx(tx *sql.Tx) StoreInterface {
	return &Store{q: s.q.WithTx(tx)}
}

// CreateAcademicYear creates a new academic year for a school.
func (s *Store) CreateAcademicYear(ctx context.Context, schoolID uuid.UUID, yearLabel string, startDate, endDate time.Time, isActive, isLocked bool) (*storegen.CreateAcademicYearRow, error) {
	year, err := s.q.CreateAcademicYear(ctx, storegen.CreateAcademicYearParams{
		SchoolID:  schoolID,
		YearLabel: yearLabel,
		StartDate: startDate,
		EndDate:   endDate,
		IsActive:  isActive,
		IsLocked:  isLocked,
	})
	if err != nil {
		return nil, err
	}
	return &year, nil
}

// ListAcademicYearsPage returns a page of academic years for a school.
func (s *Store) ListAcademicYearsPage(ctx context.Context, schoolID uuid.UUID, limit, offset int32) ([]storegen.ListAcademicYearsPageRow, error) {
	return s.q.ListAcademicYearsPage(ctx, storegen.ListAcademicYearsPageParams{
		SchoolID: schoolID,
		Limit:    limit,
		Offset:   offset,
	})
}

// UpdateAcademicYear updates an academic year, scoped to the given school.
func (s *Store) UpdateAcademicYear(ctx context.Context, yearID, schoolID uuid.UUID, yearLabel string, startDate, endDate time.Time, isActive, isLocked bool) error {
	// Verify the academic year exists before updating, so we can return
	// sql.ErrNoRows for a non-existent year (the generated UpdateAcademicYear
	// query uses Exec and does not report rows affected).
	if _, err := s.q.GetAcademicYearByID(ctx, yearID); err != nil {
		return err
	}
	return s.q.UpdateAcademicYear(ctx, storegen.UpdateAcademicYearParams{
		ID:        yearID,
		SchoolID:  schoolID,
		YearLabel: yearLabel,
		StartDate: startDate,
		EndDate:   endDate,
		IsActive:  isActive,
		IsLocked:  isLocked,
	})
}

// GetActiveAcademicYear returns the single active academic year for a school.
func (s *Store) GetActiveAcademicYear(ctx context.Context, schoolID uuid.UUID) (*storegen.GetActiveAcademicYearRow, error) {
	year, err := s.q.GetActiveAcademicYear(ctx, schoolID)
	if err != nil {
		return nil, err
	}
	return &year, nil
}

// GetAcademicYearByID returns an academic year by ID, used for ownership checks.
func (s *Store) GetAcademicYearByID(ctx context.Context, yearID uuid.UUID) (*storegen.GetAcademicYearByIDRow, error) {
	year, err := s.q.GetAcademicYearByID(ctx, yearID)
	if err != nil {
		return nil, err
	}
	return &year, nil
}

// UpsertAcademicYear creates or updates the academic year identified by the
// school and year label. It is idempotent, so it can be re-run safely.
func (s *Store) UpsertAcademicYear(ctx context.Context, schoolID uuid.UUID, yearLabel string, startDate, endDate time.Time, isActive, isLocked bool) (*storegen.UpsertAcademicYearRow, error) {
	year, err := s.q.UpsertAcademicYear(ctx, storegen.UpsertAcademicYearParams{
		SchoolID:  schoolID,
		YearLabel: yearLabel,
		StartDate: startDate,
		EndDate:   endDate,
		IsActive:  isActive,
		IsLocked:  isLocked,
	})
	if err != nil {
		return nil, err
	}
	return &year, nil
}
