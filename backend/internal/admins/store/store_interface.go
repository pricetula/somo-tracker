package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
)

// StoreInterface defines the methods the admins service needs from the store.
type StoreInterface interface {
	ListAdmins(ctx context.Context, schoolID uuid.UUID, limit, offset int32, search, sortBy, sortOrder, statuses string) ([]Admin, error)
	ListAdminsCursor(ctx context.Context, schoolID uuid.UUID, limit int32, search, statuses string, cursorCreatedAt time.Time, cursorID uuid.UUID) ([]Admin, error)
	GetAdminByID(ctx context.Context, adminID, schoolID uuid.UUID) (*Admin, error)
	GetUserSchoolByID(ctx context.Context, userID, schoolID uuid.UUID) (*UserSchool, error)

	// Transaction support
	WithTx(tx *sql.Tx) StoreInterface
	BeginTx(ctx context.Context) (*sql.Tx, error)
}

// Compile-time check that *Store satisfies StoreInterface.
var _ StoreInterface = (*Store)(nil)
