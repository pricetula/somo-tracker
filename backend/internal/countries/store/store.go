package store

import (
	"context"

	storegen "somotracker/internal/countries/store/gen"
)

// Store wraps sqlc-generated queries for the countries domain.
type Store struct {
	q *storegen.Queries
}

// New creates a countries store.
func New(q *storegen.Queries) *Store {
	return &Store{q: q}
}

// ListCountries returns a page of countries ordered by name.
func (s *Store) ListCountries(ctx context.Context, limit, offset int32) ([]storegen.Country, error) {
	return s.q.ListCountries(ctx, storegen.ListCountriesParams{
		Limit:  limit,
		Offset: offset,
	})
}
