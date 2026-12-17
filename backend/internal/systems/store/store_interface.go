package store

import (
	"context"

	"github.com/google/uuid"
	storegen "somotracker/internal/systems/store/gen"
)

// StoreInterface defines the methods the systems service needs from the store.
type StoreInterface interface {
	ListEducationSystems(ctx context.Context, limit, offset int32) ([]storegen.ListEducationSystemsRow, error)
	GetEducationSystem(ctx context.Context, id uuid.UUID) (storegen.GetEducationSystemRow, error)
	ListEducationSystemLevels(ctx context.Context, educationSystemID uuid.UUID) ([]storegen.ListEducationSystemLevelsRow, error)
	ListEducationSystemGradingBands(ctx context.Context, educationSystemID uuid.UUID) ([]storegen.ListEducationSystemGradingBandsRow, error)
	ListEducationSystemSubjects(ctx context.Context, educationSystemID uuid.UUID) ([]storegen.ListEducationSystemSubjectsRow, error)
	GetEducationSystemDefaultGradingScale(ctx context.Context, educationSystemID uuid.UUID) (*storegen.GetEducationSystemDefaultGradingScaleRow, error)
	ListGradingBandsByScale(ctx context.Context, scaleID uuid.UUID) ([]storegen.GradingBand, error)
}

// Compile-time check that *Store satisfies StoreInterface.
var _ StoreInterface = (*Store)(nil)
