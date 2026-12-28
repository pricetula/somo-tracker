package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
)

// StoreInterface defines the methods the owners service needs from the store.
type StoreInterface interface {
	ListOwners(ctx context.Context, schoolID uuid.UUID, limit, offset int32, search, sortBy, sortOrder, statuses string) ([]Owner, error)
	ListOwnersCursor(ctx context.Context, schoolID uuid.UUID, limit int32, search, statuses string, cursorCreatedAt time.Time, cursorID uuid.UUID) ([]Owner, error)
	GetOwnerByID(ctx context.Context, ownerID, schoolID uuid.UUID) (*Owner, error)
	GetUserSchoolByID(ctx context.Context, userID, schoolID uuid.UUID) (*UserSchool, error)

	// Transaction support
	WithTx(tx *sql.Tx) StoreInterface
	BeginTx(ctx context.Context) (*sql.Tx, error)
}

// Compile-time check that *Store satisfies StoreInterface.
var _ StoreInterface = (*Store)(nil)
