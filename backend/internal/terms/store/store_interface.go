package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	storegen "somotracker/internal/terms/store/gen"
)

// StoreInterface defines the methods the terms service needs from the store.
type StoreInterface interface {
	CreateAcademicTerm(ctx context.Context, schoolID, academicYearID uuid.UUID, termName string, startDate, endDate time.Time, sortOrder int32, isActive, isLocked bool) (*storegen.CreateAcademicTermRow, error)
	ListAcademicTerms(ctx context.Context, schoolID, academicYearID uuid.UUID, limit, offset int32) ([]storegen.ListAcademicTermsRow, error)
	UpdateAcademicTerm(ctx context.Context, termID, schoolID, academicYearID uuid.UUID, termName string, startDate, endDate time.Time, sortOrder int32, isActive, isLocked bool) error
	GetAcademicYearByID(ctx context.Context, yearID uuid.UUID) (*storegen.GetAcademicYearByIDRow, error)
	GetAcademicTermByID(ctx context.Context, termID, schoolID uuid.UUID) (*storegen.GetAcademicTermByIDRow, error)
	GetActiveAcademicTerm(ctx context.Context, schoolID, academicYearID uuid.UUID) (*storegen.GetActiveAcademicTermRow, error)
	UpsertAcademicTerm(ctx context.Context, schoolID, academicYearID uuid.UUID, termName string, startDate, endDate time.Time, sortOrder int32, isActive, isLocked bool) (*storegen.UpsertAcademicTermRow, error)

	// WithTx returns a StoreInterface bound to the given transaction, so that
	// multiple store operations can run atomically.
	WithTx(tx *sql.Tx) StoreInterface
}

// Compile-time check that *Store satisfies StoreInterface.
var _ StoreInterface = (*Store)(nil)
