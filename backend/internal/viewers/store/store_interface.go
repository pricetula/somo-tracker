package store

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
)

// StoreInterface defines the methods the viewers service needs from the store.
type StoreInterface interface {
	ListViewers(ctx context.Context, schoolID uuid.UUID, limit, offset int32) ([]Viewer, error)
	GetViewerByID(ctx context.Context, viewerID, schoolID uuid.UUID) (*Viewer, error)
	GetUserSchoolByID(ctx context.Context, userID, schoolID uuid.UUID) (*UserSchool, error)

	// Transaction support
	WithTx(tx *sql.Tx) StoreInterface
	BeginTx(ctx context.Context) (*sql.Tx, error)
}

// Compile-time check that *Store satisfies StoreInterface.
var _ StoreInterface = (*Store)(nil)
