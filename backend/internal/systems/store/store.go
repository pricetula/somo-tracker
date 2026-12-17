package store

import (
	"context"

	"github.com/google/uuid"
	storegen "somotracker/internal/systems/store/gen"
)

// Store wraps sqlc-generated queries for the education systems domain.
type Store struct {
	q *storegen.Queries
}

// New creates a systems store.
func New(q *storegen.Queries) *Store {
	return &Store{q: q}
}

// ListEducationSystems returns a page of education systems with country info.
func (s *Store) ListEducationSystems(ctx context.Context, limit, offset int32) ([]storegen.ListEducationSystemsRow, error) {
	return s.q.ListEducationSystems(ctx, storegen.ListEducationSystemsParams{
		Limit:  limit,
		Offset: offset,
	})
}

// GetEducationSystem returns a single education system with country info.
func (s *Store) GetEducationSystem(ctx context.Context, id uuid.UUID) (storegen.GetEducationSystemRow, error) {
	return s.q.GetEducationSystem(ctx, id)
}

// ListEducationSystemLevels returns all levels for an education system.
func (s *Store) ListEducationSystemLevels(ctx context.Context, educationSystemID uuid.UUID) ([]storegen.ListEducationSystemLevelsRow, error) {
	return s.q.ListEducationSystemLevels(ctx, educationSystemID)
}

// ListEducationSystemGradingBands returns all grading bands for an education system.
func (s *Store) ListEducationSystemGradingBands(ctx context.Context, educationSystemID uuid.UUID) ([]storegen.ListEducationSystemGradingBandsRow, error) {
	return s.q.ListEducationSystemGradingBands(ctx, educationSystemID)
}

// ListEducationSystemSubjects returns all subjects for an education system.
func (s *Store) ListEducationSystemSubjects(ctx context.Context, educationSystemID uuid.UUID) ([]storegen.ListEducationSystemSubjectsRow, error) {
	return s.q.ListEducationSystemSubjects(ctx, educationSystemID)
}

// GetEducationSystemDefaultGradingScale returns the default grading scale
// defined at the education-system level (not attached to a school).
func (s *Store) GetEducationSystemDefaultGradingScale(ctx context.Context, educationSystemID uuid.UUID) (*storegen.GetEducationSystemDefaultGradingScaleRow, error) {
	scale, err := s.q.GetEducationSystemDefaultGradingScale(ctx, educationSystemID)
	if err != nil {
		return nil, err
	}
	return &scale, nil
}

// ListGradingBandsByScale returns all grading bands belonging to a grading scale.
func (s *Store) ListGradingBandsByScale(ctx context.Context, scaleID uuid.UUID) ([]storegen.GradingBand, error) {
	return s.q.ListGradingBandsByScale(ctx, scaleID)
}
