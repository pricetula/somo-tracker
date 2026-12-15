package store

import (
	"context"

	storegen "somotracker/internal/countries/store/gen"
)

// StoreInterface defines the methods the countries service needs from the store.
type StoreInterface interface {
	ListCountries(ctx context.Context, limit, offset int32) ([]storegen.Country, error)
}

// Compile-time check that *Store satisfies StoreInterface.
var _ StoreInterface = (*Store)(nil)
