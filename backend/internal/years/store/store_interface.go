package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	storegen "somotracker/internal/years/store/gen"
)

// StoreInterface defines the methods the years service needs from the store.
type StoreInterface interface {
	CreateAcademicYear(ctx context.Context, schoolID uuid.UUID, yearLabel string, startDate, endDate time.Time, isActive, isLocked bool) (*storegen.CreateAcademicYearRow, error)
	ListAcademicYearsPage(ctx context.Context, schoolID uuid.UUID, limit, offset int32) ([]storegen.ListAcademicYearsPageRow, error)
	GetAcademicYearByID(ctx context.Context, yearID uuid.UUID) (*storegen.GetAcademicYearByIDRow, error)
	GetActiveAcademicYear(ctx context.Context, schoolID uuid.UUID) (*storegen.GetActiveAcademicYearRow, error)
	UpdateAcademicYear(ctx context.Context, yearID, schoolID uuid.UUID, yearLabel string, startDate, endDate time.Time, isActive, isLocked bool) error
	UpsertAcademicYear(ctx context.Context, schoolID uuid.UUID, yearLabel string, startDate, endDate time.Time, isActive, isLocked bool) (*storegen.UpsertAcademicYearRow, error)

	// WithTx returns a StoreInterface bound to the given transaction, so that
	// multiple store operations can run atomically.
	WithTx(tx *sql.Tx) StoreInterface
}

// Compile-time check that *Store satisfies StoreInterface.
var _ StoreInterface = (*Store)(nil)
