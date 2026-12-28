package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	storegen "somotracker/internal/guardians/store/gen"
)

// StoreInterface defines the methods the guardians service needs from the store.
type StoreInterface interface {
	ListGuardians(ctx context.Context, schoolID uuid.UUID, limit, offset int32, search, sortBy, sortOrder, relationships, isEmergencyContacts string) ([]storegen.Guardian, error)
	ListGuardiansCursor(ctx context.Context, schoolID uuid.UUID, limit int32, search, relationships, isEmergencyContacts string, cursorCreatedAt time.Time, cursorID uuid.UUID) ([]storegen.Guardian, error)
	GetGuardianByID(ctx context.Context, guardianID, schoolID uuid.UUID) (*storegen.Guardian, error)
	GetGuardianByPhone(ctx context.Context, schoolID uuid.UUID, phone string) (uuid.UUID, error)
	CreateGuardian(ctx context.Context, schoolID uuid.UUID, fullName, phone, email, relationship, address string, isEmergencyContact bool) (*storegen.Guardian, error)
	UpdateGuardian(ctx context.Context, guardianID, schoolID uuid.UUID, fullName, phone, email, relationship, address string, isEmergencyContact bool) error
	SoftDeleteGuardian(ctx context.Context, guardianID, schoolID uuid.UUID) error
	ListStudentGuardians(ctx context.Context, studentID uuid.UUID) ([]storegen.ListStudentGuardiansRow, error)
	CreateStudentGuardian(ctx context.Context, studentID, guardianID uuid.UUID, isPrimary bool) (*storegen.CreateStudentGuardianRow, error)
	GetStudentGuardianLink(ctx context.Context, studentID, guardianID uuid.UUID) (*storegen.GetStudentGuardianLinkRow, error)
	DeleteStudentGuardian(ctx context.Context, linkID uuid.UUID) error
	GetUserSchoolByID(ctx context.Context, userID, schoolID uuid.UUID) (*storegen.UserSchool, error)

	// Transaction support
	WithTx(tx *sql.Tx) StoreInterface
	BeginTx(ctx context.Context) (*sql.Tx, error)
}

// Compile-time check that *Store satisfies StoreInterface.
var _ StoreInterface = (*Store)(nil)
