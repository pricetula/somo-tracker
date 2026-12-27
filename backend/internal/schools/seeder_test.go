package schools

import (
	"context"
	"database/sql"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"somotracker/internal/platform/logger"
	"somotracker/internal/schools/store"
	storegen "somotracker/internal/schools/store/gen"
)

// fakeCurriculumReader implements CurriculumReader with canned data.
type fakeCurriculumReader struct {
	levels      []Level
	subjects    []Subject
	scale       *GradingScale
	scaleErr    error
	bands       []GradingBand
	bandsErr    error
	scaleCalled bool
	bandsCalled bool
}

func (f *fakeCurriculumReader) ListEducationSystemLevels(ctx context.Context, educationSystemID uuid.UUID) ([]Level, error) {
	return f.levels, nil
}

func (f *fakeCurriculumReader) ListEducationSystemSubjects(ctx context.Context, educationSystemID uuid.UUID) ([]Subject, error) {
	return f.subjects, nil
}

func (f *fakeCurriculumReader) GetDefaultGradingScale(ctx context.Context, educationSystemID uuid.UUID) (*GradingScale, error) {
	f.scaleCalled = true
	if f.scaleErr != nil {
		return nil, f.scaleErr
	}
	return f.scale, nil
}

func (f *fakeCurriculumReader) ListGradingBandsByScale(ctx context.Context, scaleID uuid.UUID) ([]GradingBand, error) {
	f.bandsCalled = true
	if f.bandsErr != nil {
		return nil, f.bandsErr
	}
	return f.bands, nil
}

// fakeStore implements StoreInterface, recording only calls relevant to seeding.
type fakeStore struct {
	mu                  sync.Mutex
	claimCalls          int
	sentCalls           []uuid.UUID
	failedCalls         []struct {
		id         uuid.UUID
		status     string
		attempts   int32
		nextAttempt time.Time
	}
	upsertGradeYearCalls       int
	upsertSchoolSubjectCalls   int
	upsertSchoolGradingScaleCalls int
	upsertSchoolGradingBandCalls int
	outboxRows                 []*storegen.SchoolSeedingOutbox
	claimErr                   error
}

func (f *fakeStore) ListSchoolsByUser(ctx context.Context, userID uuid.UUID, limit, offset int32) ([]storegen.ListSchoolsByUserRow, error) {
	return nil, nil
}
func (f *fakeStore) GetUserSchoolByID(ctx context.Context, userID, schoolID uuid.UUID) (*storegen.UserSchool, error) {
	return nil, sql.ErrNoRows
}
func (f *fakeStore) GetSchoolByID(ctx context.Context, schoolID uuid.UUID) (*storegen.GetSchoolByIDRow, error) {
	return nil, sql.ErrNoRows
}
func (f *fakeStore) CreateSchool(ctx context.Context, orgID uuid.UUID, name string, countryID, educationSystemID uuid.NullUUID) (*storegen.School, error) {
	return nil, nil
}
func (f *fakeStore) UpdateSchool(ctx context.Context, schoolID uuid.UUID, name, schoolType, languageOfInstruction string) error {
	return nil
}
func (f *fakeStore) DeleteSchool(ctx context.Context, schoolID uuid.UUID) error {
	return nil
}
func (f *fakeStore) GetSchoolGradingScale(ctx context.Context, schoolID uuid.UUID) (*storegen.SchoolGradingScale, error) {
	return nil, sql.ErrNoRows
}
func (f *fakeStore) ListSchoolGradingBands(ctx context.Context, schoolID uuid.UUID) ([]storegen.SchoolGradingBand, error) {
	return nil, nil
}
func (f *fakeStore) UpsertSchoolGradingScale(ctx context.Context, schoolID, educationSystemID uuid.UUID, name string, isDefault, isActive bool) (*storegen.SchoolGradingScale, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.upsertSchoolGradingScaleCalls++
	return &storegen.SchoolGradingScale{ID: uuid.New()}, nil
}
func (f *fakeStore) UpsertSchoolGradingBand(ctx context.Context, scaleID uuid.UUID, grade, scaleType string, rubricLevel sql.NullString, minScore, maxScore string, sortOrder int32) (*storegen.SchoolGradingBand, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.upsertSchoolGradingBandCalls++
	return nil, nil
}
func (f *fakeStore) GetSchoolGradingBandByID(ctx context.Context, id, schoolID uuid.UUID) (*storegen.SchoolGradingBand, error) {
	return nil, sql.ErrNoRows
}
func (f *fakeStore) UpdateSchoolGradingBand(ctx context.Context, id, grade, scaleType string, rubricLevel sql.NullString, minScore, maxScore string, sortOrder int32, schoolID uuid.UUID) error {
	return nil
}
func (f *fakeStore) UpdateSchoolSubjectFlags(ctx context.Context, id, schoolID uuid.UUID, isCompulsory, isActive bool) error {
	return nil
}
func (f *fakeStore) ListSchoolSubjects(ctx context.Context, schoolID uuid.UUID, limit, offset int32) ([]storegen.SchoolSubject, error) {
	return nil, nil
}

func (f *fakeStore) ListSchoolSubjectsWithLevel(ctx context.Context, schoolID uuid.UUID, educationLevelID uuid.NullUUID, limit, offset int32, search string, isCompulsory, isActive string, sortBy, sortOrder string) ([]storegen.ListSchoolSubjectsWithLevelRow, error) {
	return nil, nil
}
func (f *fakeStore) GetSchoolSubjectByID(ctx context.Context, id, schoolID uuid.UUID) (*storegen.SchoolSubject, error) {
	return nil, sql.ErrNoRows
}
func (f *fakeStore) UpsertSchoolSubject(ctx context.Context, schoolID, educationLevelID uuid.UUID, code, name string, isCompulsory, isActive bool) (*storegen.SchoolSubject, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.upsertSchoolSubjectCalls++
	return nil, nil
}
func (f *fakeStore) UpsertGradeYear(ctx context.Context, schoolID, educationLevelID uuid.UUID, gradeName string, gradeNumber int32, isActive bool) (uuid.UUID, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.upsertGradeYearCalls++
	return uuid.New(), nil
}
func (f *fakeStore) UpsertStream(ctx context.Context, schoolID uuid.UUID, name string, sortOrder int32, isActive bool) (*storegen.Stream, error) {
	return nil, nil
}
func (f *fakeStore) UpsertClass(ctx context.Context, schoolID, gradeYearID, streamID uuid.UUID, className string, isActive bool) (*storegen.Class, error) {
	return nil, nil
}
func (f *fakeStore) CreateSchoolSeedingOutbox(ctx context.Context, schoolID uuid.UUID, educationSystemID uuid.NullUUID) (*storegen.SchoolSeedingOutbox, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	row := &storegen.SchoolSeedingOutbox{
		ID:                uuid.New(),
		SchoolID:          schoolID,
		EducationSystemID: educationSystemID,
		Status:            "pending",
		Attempts:          0,
		NextAttemptAt:     time.Now(),
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}
	f.outboxRows = append(f.outboxRows, row)
	return row, nil
}
func (f *fakeStore) ClaimNextPendingSchoolSeedingOutbox(ctx context.Context) (*storegen.SchoolSeedingOutbox, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.claimCalls++
	if f.claimErr != nil {
		return nil, f.claimErr
	}
	if len(f.outboxRows) == 0 {
		return nil, sql.ErrNoRows
	}
	row := f.outboxRows[0]
	f.outboxRows = f.outboxRows[1:]
	return row, nil
}
func (f *fakeStore) MarkSchoolSeedingOutboxSent(ctx context.Context, id uuid.UUID) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sentCalls = append(f.sentCalls, id)
	return nil
}
func (f *fakeStore) MarkSchoolSeedingOutboxFailed(ctx context.Context, id uuid.UUID, status string, attempts int32, nextAttemptAt time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.failedCalls = append(f.failedCalls, struct {
		id         uuid.UUID
		status     string
		attempts   int32
		nextAttempt time.Time
	}{id, status, attempts, nextAttemptAt})
	return nil
}
func (f *fakeStore) WithTx(tx *sql.Tx) store.StoreInterface { return f }
func (f *fakeStore) BeginTx(ctx context.Context) (*sql.Tx, error) { return nil, nil }

// Compile-time checks.
var _ store.StoreInterface = (*fakeStore)(nil)

func TestHandleSeeding_ValidData(t *testing.T) {
	ctx := context.Background()
	schoolID := uuid.New()
	eduSystemID := uuid.New()

	levels := []Level{
		{ID: uuid.New(), LevelName: "Early Years", SortOrder: 1, YearCount: 2},
		{ID: uuid.New(), LevelName: "Lower Primary", SortOrder: 2, YearCount: 3},
	}
	subjects := []Subject{
		{ID: uuid.New(), Code: "MATH", Name: "Mathematics", IsCompulsoryDefault: true, EducationLevelID: levels[0].ID},
		{ID: uuid.New(), Code: "SCI", Name: "Science", IsCompulsoryDefault: true, EducationLevelID: levels[1].ID},
	}
	scale := &GradingScale{ID: uuid.New(), EducationSystemID: eduSystemID, Name: "CBC Default", IsDefault: true}
	bands := []GradingBand{
		{ID: uuid.New(), Grade: "A", ScaleType: "percentage", MinScore: "80", MaxScore: "100", SortOrder: 1},
		{ID: uuid.New(), Grade: "B", ScaleType: "percentage", MinScore: "65", MaxScore: "79", SortOrder: 2},
	}

	curr := &fakeCurriculumReader{levels: levels, subjects: subjects, scale: scale, bands: bands}
	fs := &fakeStore{}

	seeder := NewSchoolSeeder(fs, curr, logger.Default())

	row := &storegen.SchoolSeedingOutbox{
		ID:                uuid.New(),
		SchoolID:          schoolID,
		EducationSystemID: uuid.NullUUID{UUID: eduSystemID, Valid: true},
		Status:            "pending",
		Attempts:          0,
	}

	err := seeder.handleSeeding(ctx, row)
	require.NoError(t, err)

	// Verify curriculum reader was called.
	assert.True(t, curr.scaleCalled, "GetDefaultGradingScale should be called")
	assert.True(t, curr.bandsCalled, "ListGradingBandsByScale should be called")

	// Expected grade years: Early Years(PP1, PP2) + Lower Primary(Grade 1, Grade 2, Grade 3) = 5
	expectedGradeYears := 2 + 3
	assert.Equal(t, expectedGradeYears, fs.upsertGradeYearCalls, "expected %d grade year upserts, got %d", expectedGradeYears, fs.upsertGradeYearCalls)

	// Expected subjects: 2
	assert.Equal(t, len(subjects), fs.upsertSchoolSubjectCalls, "expected %d subject upserts, got %d", len(subjects), fs.upsertSchoolSubjectCalls)

	// Expected grading scale: 1
	assert.Equal(t, 1, fs.upsertSchoolGradingScaleCalls, "expected 1 grading scale upsert, got %d", fs.upsertSchoolGradingScaleCalls)

	// Expected grading bands: 2
	assert.Equal(t, len(bands), fs.upsertSchoolGradingBandCalls, "expected %d band upserts, got %d", len(bands), fs.upsertSchoolGradingBandCalls)
}

func TestHandleSeeding_NoEducationSystem(t *testing.T) {
	ctx := context.Background()
	schoolID := uuid.New()

	curr := &fakeCurriculumReader{}
	fs := &fakeStore{}

	seeder := NewSchoolSeeder(fs, curr, logger.Default())

	row := &storegen.SchoolSeedingOutbox{
		ID:                uuid.New(),
		SchoolID:          schoolID,
		EducationSystemID: uuid.NullUUID{}, // NULL
		Status:            "pending",
		Attempts:          0,
	}

	err := seeder.handleSeeding(ctx, row)
	require.NoError(t, err)

	// Nothing should be written.
	assert.Equal(t, 0, fs.upsertGradeYearCalls)
	assert.Equal(t, 0, fs.upsertSchoolSubjectCalls)
	assert.Equal(t, 0, fs.upsertSchoolGradingScaleCalls)
	assert.Equal(t, 0, fs.upsertSchoolGradingBandCalls)
	assert.False(t, curr.scaleCalled)
	assert.False(t, curr.bandsCalled)
}

func TestHandleSeeding_NoDefaultGradingScale(t *testing.T) {
	ctx := context.Background()
	schoolID := uuid.New()
	eduSystemID := uuid.New()

	levels := []Level{{ID: uuid.New(), LevelName: "Lower Primary", SortOrder: 1, YearCount: 3}}
	subjects := []Subject{{ID: uuid.New(), Code: "MATH", Name: "Mathematics", IsCompulsoryDefault: true, EducationLevelID: levels[0].ID}}

	curr := &fakeCurriculumReader{levels: levels, subjects: subjects, scale: nil, scaleErr: sql.ErrNoRows}
	fs := &fakeStore{}

	seeder := NewSchoolSeeder(fs, curr, logger.Default())

	row := &storegen.SchoolSeedingOutbox{
		ID:                uuid.New(),
		SchoolID:          schoolID,
		EducationSystemID: uuid.NullUUID{UUID: eduSystemID, Valid: true},
		Status:            "pending",
		Attempts:          0,
	}

	err := seeder.handleSeeding(ctx, row)
	require.NoError(t, err)

	// Grade years and subjects should still be seeded.
	assert.Equal(t, 3, fs.upsertGradeYearCalls)
	assert.Equal(t, 1, fs.upsertSchoolSubjectCalls)

	// No grading scale or bands since there's no default scale.
	assert.Equal(t, 0, fs.upsertSchoolGradingScaleCalls)
	assert.Equal(t, 0, fs.upsertSchoolGradingBandCalls)
	assert.True(t, curr.scaleCalled)
	assert.False(t, curr.bandsCalled)
}

func TestHandleSeeding_CurriculumError(t *testing.T) {
	ctx := context.Background()
	schoolID := uuid.New()
	eduSystemID := uuid.New()

	curr := &fakeCurriculumReader{
		levels:   nil,
		subjects: nil,
		scaleErr: errors.New("systems service down"),
	}
	fs := &fakeStore{}

	seeder := NewSchoolSeeder(fs, curr, logger.Default())

	row := &storegen.SchoolSeedingOutbox{
		ID:                uuid.New(),
		SchoolID:          schoolID,
		EducationSystemID: uuid.NullUUID{UUID: eduSystemID, Valid: true},
		Status:            "pending",
		Attempts:          0,
	}

	err := seeder.handleSeeding(ctx, row)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "get default grading scale")
}

func TestProcessOnce_SuccessFlow(t *testing.T) {
	ctx := context.Background()
	schoolID := uuid.New()
	eduSystemID := uuid.New()

	curr := &fakeCurriculumReader{
		levels: []Level{{ID: uuid.New(), LevelName: "Lower Primary", SortOrder: 1, YearCount: 3}},
		subjects: []Subject{{ID: uuid.New(), Code: "MATH", Name: "Mathematics", IsCompulsoryDefault: true, EducationLevelID: uuid.New()}},
		scale:  &GradingScale{ID: uuid.New(), EducationSystemID: eduSystemID, Name: "CBC Default", IsDefault: true},
		bands:  []GradingBand{{ID: uuid.New(), Grade: "A", ScaleType: "percentage", MinScore: "80", MaxScore: "100", SortOrder: 1}},
	}

	rowID := uuid.New()
	fs := &fakeStore{
		outboxRows: []*storegen.SchoolSeedingOutbox{
			{
				ID:                rowID,
				SchoolID:          schoolID,
				EducationSystemID: uuid.NullUUID{UUID: eduSystemID, Valid: true},
				Status:            "pending",
				Attempts:          0,
			},
		},
	}

	seeder := NewSchoolSeeder(fs, curr, logger.Default())

	seeder.processOnce(ctx)

	// Claim was called.
	assert.Equal(t, 1, fs.claimCalls)

	// Row was marked sent.
	assert.Equal(t, 1, len(fs.sentCalls))
	assert.Equal(t, rowID, fs.sentCalls[0])

	// No failed calls.
	assert.Equal(t, 0, len(fs.failedCalls))
}

func TestProcessOnce_NoRows(t *testing.T) {
	ctx := context.Background()

	curr := &fakeCurriculumReader{}
	fs := &fakeStore{}

	seeder := NewSchoolSeeder(fs, curr, logger.Default())

	seeder.processOnce(ctx) // should not panic

	assert.Equal(t, 1, fs.claimCalls)
	assert.Equal(t, 0, len(fs.sentCalls))
	assert.Equal(t, 0, len(fs.failedCalls))
}

func TestProcessOnce_HandleSeedingError(t *testing.T) {
	ctx := context.Background()
	schoolID := uuid.New()
	eduSystemID := uuid.New()

	curr := &fakeCurriculumReader{
		scaleErr: errors.New("grading scale lookup failed"),
	}
	rowID := uuid.New()
	fs := &fakeStore{
		outboxRows: []*storegen.SchoolSeedingOutbox{
			{
				ID:                rowID,
				SchoolID:          schoolID,
				EducationSystemID: uuid.NullUUID{UUID: eduSystemID, Valid: true},
				Status:            "pending",
				Attempts:          0,
				NextAttemptAt:     time.Now(),
			},
		},
	}

	seeder := NewSchoolSeeder(fs, curr, logger.Default())

	seeder.processOnce(ctx)

	// Row was marked failed (or pending with backoff since attempts < max).
	assert.Equal(t, 1, len(fs.failedCalls))
	assert.Equal(t, rowID, fs.failedCalls[0].id)
	assert.Equal(t, int32(1), fs.failedCalls[0].attempts) // 0 + 1
	assert.Equal(t, "pending", fs.failedCalls[0].status)  // not yet at max attempts
}

func TestBackoff(t *testing.T) {
	assert.Equal(t, 10*time.Second, backoff(0))
	assert.Equal(t, 20*time.Second, backoff(1))
	assert.Equal(t, 40*time.Second, backoff(2))
	assert.Equal(t, 80*time.Second, backoff(3))
	assert.Equal(t, 160*time.Second, backoff(4))
	assert.Equal(t, 10*time.Minute, backoff(10)) // capped at 10min
}
