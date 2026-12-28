package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	storegen "somotracker/internal/classes/store/gen"
	"somotracker/internal/platform/db"
)

// Store wraps sqlc-generated queries for the classes domain.
type Store struct {
	q    *storegen.Queries
	pool *db.Pool
}

// New creates a classes store.
func New(q *storegen.Queries, pool *db.Pool) *Store {
	return &Store{q: q, pool: pool}
}

// WithTx returns a Store bound to the given transaction.
func (s *Store) WithTx(tx *sql.Tx) StoreInterface {
	return &Store{q: s.q.WithTx(tx), pool: s.pool}
}

// BeginTx starts a new transaction on the store's connection pool.
func (s *Store) BeginTx(ctx context.Context) (*sql.Tx, error) {
	return s.pool.StdlibDB.BeginTx(ctx, nil)
}

// ListGradeYears returns a page of active grade years for a school.
func (s *Store) ListGradeYears(ctx context.Context, schoolID uuid.UUID, limit, offset int32) ([]storegen.GradeYear, error) {
	return s.q.ListGradeYears(ctx, storegen.ListGradeYearsParams{
		SchoolID: schoolID,
		Limit:    limit,
		Offset:   offset,
	})
}

// GetGradeYearByID returns a single grade year by ID within a school.
func (s *Store) GetGradeYearByID(ctx context.Context, gradeYearID, schoolID uuid.UUID) (*storegen.GradeYear, error) {
	row, err := s.q.GetGradeYearByID(ctx, storegen.GetGradeYearByIDParams{
		ID:       gradeYearID,
		SchoolID: schoolID,
	})
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// CreateGradeYear creates a new grade year within a school.
func (s *Store) CreateGradeYear(ctx context.Context, schoolID, educationLevelID uuid.UUID, gradeName string, gradeNumber int32) (*storegen.GradeYear, error) {
	row, err := s.q.CreateGradeYear(ctx, storegen.CreateGradeYearParams{
		SchoolID:         schoolID,
		EducationLevelID: educationLevelID,
		GradeName:        gradeName,
		GradeNumber:      gradeNumber,
	})
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// UpdateGradeYear updates a grade year.
func (s *Store) UpdateGradeYear(ctx context.Context, gradeYearID, schoolID uuid.UUID, educationLevelID uuid.UUID, gradeName string, gradeNumber int32, isActive bool) error {
	return s.q.UpdateGradeYear(ctx, storegen.UpdateGradeYearParams{
		ID:               gradeYearID,
		SchoolID:         schoolID,
		EducationLevelID: educationLevelID,
		GradeName:        gradeName,
		GradeNumber:      gradeNumber,
		IsActive:         isActive,
	})
}

// ListStreams returns a page of active streams for a school.
func (s *Store) ListStreams(ctx context.Context, schoolID uuid.UUID, limit, offset int32) ([]storegen.Stream, error) {
	return s.q.ListStreams(ctx, storegen.ListStreamsParams{
		SchoolID: schoolID,
		Limit:    limit,
		Offset:   offset,
	})
}

// GetStreamByID returns a single stream by ID within a school.
func (s *Store) GetStreamByID(ctx context.Context, streamID, schoolID uuid.UUID) (*storegen.Stream, error) {
	row, err := s.q.GetStreamByID(ctx, storegen.GetStreamByIDParams{
		ID:       streamID,
		SchoolID: schoolID,
	})
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// CreateStream creates a new stream within a school.
func (s *Store) CreateStream(ctx context.Context, schoolID uuid.UUID, name string, sortOrder int32) (*storegen.Stream, error) {
	row, err := s.q.CreateStream(ctx, storegen.CreateStreamParams{
		SchoolID:  schoolID,
		Name:      name,
		SortOrder: sortOrder,
	})
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// UpdateStream updates a stream.
func (s *Store) UpdateStream(ctx context.Context, streamID, schoolID uuid.UUID, name string, sortOrder int32, isActive bool) error {
	return s.q.UpdateStream(ctx, storegen.UpdateStreamParams{
		ID:        streamID,
		SchoolID:  schoolID,
		Name:      name,
		SortOrder: sortOrder,
		IsActive:  isActive,
	})
}

// ListClasses returns a page of classes for a school, with optional
// search, sort, and is_active filter parameters.
func (s *Store) ListClasses(ctx context.Context, schoolID uuid.UUID, limit, offset int32, search, sortBy, sortOrder, isActive string) ([]storegen.Class, error) {
	query := `
		SELECT c.id, c.school_id, c.grade_year_id, c.stream_id, c.class_name,
		       c.is_active, c.created_at, c.updated_at
		FROM classes c
		WHERE c.school_id = $1
		  AND ($5::text = '' OR c.is_active::text = $5::text)
		  AND ($2::text = '' OR c.class_name ILIKE '%' || $2 || '%')
		ORDER BY
		  CASE WHEN $3 = 'class_name' AND $4 = 'asc' THEN c.class_name END ASC,
		  CASE WHEN $3 = 'class_name' AND $4 = 'desc' THEN c.class_name END DESC,
		  CASE WHEN $3 = 'created_at' AND $4 = 'asc' THEN c.created_at END ASC,
		  CASE WHEN $3 = 'created_at' AND $4 = 'desc' THEN c.created_at END DESC,
		  c.created_at DESC
		LIMIT $6 OFFSET $7
	`
	rows, err := s.pool.StdlibDB.QueryContext(ctx, query, schoolID, search, sortBy, sortOrder, isActive, limit, offset)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var classes []storegen.Class
	for rows.Next() {
		var c storegen.Class
		if err := rows.Scan(
			&c.ID, &c.SchoolID, &c.GradeYearID, &c.StreamID, &c.ClassName,
			&c.IsActive, &c.CreatedAt, &c.UpdatedAt,
		); err != nil {
			return nil, err
		}
		classes = append(classes, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return classes, nil
}

// ListClassesCursor returns a page of classes using keyset
// pagination. Only supports the default sort (created_at DESC, id DESC).
func (s *Store) ListClassesCursor(ctx context.Context, schoolID uuid.UUID, limit int32, search, isActive string, cursorCreatedAt time.Time, cursorID uuid.UUID) ([]storegen.Class, error) {
	query := `
		SELECT c.id, c.school_id, c.grade_year_id, c.stream_id, c.class_name,
		       c.is_active, c.created_at, c.updated_at
		FROM classes c
		WHERE c.school_id = $1
		  AND ($2::text = '' OR c.is_active::text = $2::text)
		  AND ($3::text = '' OR c.class_name ILIKE '%' || $3 || '%')
		  AND (c.created_at, c.id) > ($4::timestamptz, $5::uuid)
		ORDER BY c.created_at DESC, c.id DESC
		LIMIT $6
	`
	rows, err := s.pool.StdlibDB.QueryContext(ctx, query, schoolID, isActive, search, cursorCreatedAt, cursorID, limit)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var classes []storegen.Class
	for rows.Next() {
		var c storegen.Class
		if err := rows.Scan(
			&c.ID, &c.SchoolID, &c.GradeYearID, &c.StreamID, &c.ClassName,
			&c.IsActive, &c.CreatedAt, &c.UpdatedAt,
		); err != nil {
			return nil, err
		}
		classes = append(classes, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return classes, nil
}

// GetClassByID returns a single class by ID within a school.
func (s *Store) GetClassByID(ctx context.Context, classID, schoolID uuid.UUID) (*storegen.Class, error) {
	row, err := s.q.GetClassByID(ctx, storegen.GetClassByIDParams{
		ID:       classID,
		SchoolID: schoolID,
	})
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// CreateClass creates a new class within a school.
func (s *Store) CreateClass(ctx context.Context, schoolID, gradeYearID, streamID uuid.UUID, className string) (*storegen.Class, error) {
	row, err := s.q.CreateClass(ctx, storegen.CreateClassParams{
		SchoolID:    schoolID,
		GradeYearID: gradeYearID,
		StreamID:    streamID,
		ClassName:   className,
	})
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// UpdateClass updates a class.
func (s *Store) UpdateClass(ctx context.Context, classID, schoolID uuid.UUID, gradeYearID, streamID uuid.UUID, className string, isActive bool) error {
	return s.q.UpdateClass(ctx, storegen.UpdateClassParams{
		ID:          classID,
		SchoolID:    schoolID,
		GradeYearID: gradeYearID,
		StreamID:    streamID,
		ClassName:   className,
		IsActive:    isActive,
	})
}

// GetUserSchoolByID returns the user's membership on a school, used for RBAC checks.
func (s *Store) GetUserSchoolByID(ctx context.Context, userID, schoolID uuid.UUID) (*storegen.UserSchool, error) {
	us, err := s.q.GetUserSchoolByID(ctx, storegen.GetUserSchoolByIDParams{
		UserID:   userID,
		SchoolID: schoolID,
	})
	if err != nil {
		return nil, err
	}
	return &us, nil
}
