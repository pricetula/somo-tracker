package store

import (
	"context"
	"time"

	"github.com/google/uuid"
	storegen "somotracker/internal/terms/store/gen"
)

// StoreInterface defines the methods the terms service needs from the store.
type StoreInterface interface {
	CreateAcademicTerm(ctx context.Context, schoolID, academicYearID uuid.UUID, termName string, startDate, endDate time.Time, sortOrder int32) (*storegen.AcademicTerm, error)
	ListAcademicTerms(ctx context.Context, schoolID, academicYearID uuid.UUID, limit, offset int32) ([]storegen.AcademicTerm, error)
	UpdateAcademicTerm(ctx context.Context, termID, schoolID, academicYearID uuid.UUID, termName string, startDate, endDate time.Time, sortOrder int32) error
	GetAcademicYearByID(ctx context.Context, yearID uuid.UUID) (*storegen.GetAcademicYearByIDRow, error)
}

// Compile-time check that *Store satisfies StoreInterface.
var _ StoreInterface = (*Store)(nil)
