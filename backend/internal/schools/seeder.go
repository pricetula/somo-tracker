package schools

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"somotracker/internal/platform/logger"
	"somotracker/internal/schools/store"
	storegen "somotracker/internal/schools/store/gen"
)

// CurriculumReader provides read-only access to education system reference data.
// Implemented by the systems service and injected at composition root to avoid
// coupling the schools context directly to the systems package.
type CurriculumReader interface {
	ListEducationSystemLevels(ctx context.Context, educationSystemID uuid.UUID) ([]Level, error)
	ListEducationSystemSubjects(ctx context.Context, educationSystemID uuid.UUID) ([]Subject, error)
	GetDefaultGradingScale(ctx context.Context, educationSystemID uuid.UUID) (*GradingScale, error)
	ListGradingBandsByScale(ctx context.Context, scaleID uuid.UUID) ([]GradingBand, error)
}

// Level represents an education level within an education system.
type Level struct {
	ID        uuid.UUID
	LevelName string
	SortOrder int32
	YearCount int32
}

// Subject represents a subject within an education system.
type Subject struct {
	ID                  uuid.UUID
	Code                string
	Name                string
	IsCompulsoryDefault bool
	EducationLevelID    uuid.UUID
}

// GradingScale represents a grading scale at the education system level.
type GradingScale struct {
	ID                uuid.UUID
	EducationSystemID uuid.UUID
	Name              string
	IsDefault         bool
}

// GradingBand represents a grading band within a grading scale.
type GradingBand struct {
	ID          uuid.UUID
	Grade       string
	ScaleType   string
	RubricLevel *string
	MinScore    string
	MaxScore    string
	SortOrder   int32
}

// defaultSchoolGradingScaleName is the name used when copying the system
// default grading scale to a school.
const defaultSchoolGradingScaleName = "School Default Grading Scale"

// maxSeedingAttempts is the maximum number of delivery attempts before a
// seeding job transitions to terminal 'failed' status.
const maxSeedingAttempts = 5

// seedingPollInterval is how often the seeder polls for pending jobs.
const seedingPollInterval = 2 * time.Second

// SchoolSeeder processes pending school_seeding_outbox rows asynchronously.
// It seeds grade years, school subjects, and school grading scale/bands for
// newly created schools. Streams, classes, academic years, and academic terms
// are intentionally NOT seeded — they are configured by the admin.
type SchoolSeeder struct {
	store      store.StoreInterface
	curriculum CurriculumReader
	log        *logger.Logger
	stop       chan struct{}
}

// NewSchoolSeeder creates a school seeding outbox worker.
func NewSchoolSeeder(s store.StoreInterface, curriculum CurriculumReader, log *logger.Logger) *SchoolSeeder {
	return &SchoolSeeder{
		store:      s,
		curriculum: curriculum,
		log:        log,
		stop:       make(chan struct{}),
	}
}

// Start runs the seeding loop until ctx is canceled or Stop is called.
func (s *SchoolSeeder) Start(ctx context.Context) {
	ticker := time.NewTicker(seedingPollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-s.stop:
			return
		case <-ticker.C:
			s.processOnce(ctx)
		}
	}
}

// Stop signals the seeder to stop after the current iteration completes.
func (s *SchoolSeeder) Stop() {
	close(s.stop)
}

func (s *SchoolSeeder) processOnce(ctx context.Context) {
	row, err := s.store.ClaimNextPendingSchoolSeedingOutbox(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return // nothing due
		}
		s.log.Error(ctx, err, "claim next pending school seeding outbox failed")
		return
	}

	if err := s.handleSeeding(ctx, row); err != nil {
		s.log.Error(ctx, err, "school seeding failed", "school_id", row.SchoolID, "outbox_id", row.ID)

		nextAttempt := time.Now().Add(backoff(row.Attempts))
		status := "pending"
		if int(row.Attempts)+1 >= maxSeedingAttempts {
			status = "failed"
		}
		if markErr := s.store.MarkSchoolSeedingOutboxFailed(ctx, row.ID, status, row.Attempts+1, nextAttempt); markErr != nil {
			s.log.Error(ctx, markErr, "mark school seeding outbox failed", "outbox_id", row.ID)
		}
		return
	}

	if err := s.store.MarkSchoolSeedingOutboxSent(ctx, row.ID); err != nil {
		s.log.Error(ctx, err, "mark school seeding outbox sent failed", "outbox_id", row.ID)
	}
}

// handleSeeding processes a single school seeding outbox row.
// It seeds grade years, school subjects, and school grading scale/bands.
func (s *SchoolSeeder) handleSeeding(ctx context.Context, row *storegen.SchoolSeedingOutbox) error {
	if !row.EducationSystemID.Valid {
		// No education system specified — nothing to seed.
		return nil
	}

	eduSystemID := row.EducationSystemID.UUID

	// Read curriculum reference data from the systems context.
	levels, err := s.curriculum.ListEducationSystemLevels(ctx, eduSystemID)
	if err != nil {
		return fmt.Errorf("list education levels: %w", err)
	}

	subjects, err := s.curriculum.ListEducationSystemSubjects(ctx, eduSystemID)
	if err != nil {
		return fmt.Errorf("list education system subjects: %w", err)
	}

	systemScale, err := s.curriculum.GetDefaultGradingScale(ctx, eduSystemID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("get default grading scale: %w", err)
	}

	var bands []GradingBand
	if systemScale != nil {
		bands, err = s.curriculum.ListGradingBandsByScale(ctx, systemScale.ID)
		if err != nil {
			return fmt.Errorf("list grading bands: %w", err)
		}
	}

	// 1. Seed grade years from education levels.
	for _, level := range levels {
		for i := int32(1); i <= level.YearCount; i++ {
			gradeName := fmt.Sprintf("Grade %d", i)
			if level.LevelName == "Early Years" {
				gradeName = fmt.Sprintf("PP%d", i)
			}
			if _, err := s.store.UpsertGradeYear(ctx, row.SchoolID, level.ID, gradeName, i, true); err != nil {
				return fmt.Errorf("upsert grade year %s: %w", gradeName, err)
			}
		}
	}

	// 2. Seed school subjects from global subjects.
	for _, subject := range subjects {
		if _, err := s.store.UpsertSchoolSubject(ctx, row.SchoolID, subject.EducationLevelID, subject.Code, subject.Name, subject.IsCompulsoryDefault, true); err != nil {
			return fmt.Errorf("upsert school subject %s: %w", subject.Code, err)
		}
	}

	// 3. Seed school grading scale and bands from the system default.
	if systemScale != nil {
		schoolScale, err := s.store.UpsertSchoolGradingScale(ctx, row.SchoolID, eduSystemID, defaultSchoolGradingScaleName, true, true)
		if err != nil {
			return fmt.Errorf("upsert school grading scale: %w", err)
		}

		for _, band := range bands {
			var rubricLevel sql.NullString
			if band.RubricLevel != nil {
				rubricLevel = sql.NullString{String: *band.RubricLevel, Valid: true}
			}
			if _, err := s.store.UpsertSchoolGradingBand(ctx, schoolScale.ID, band.Grade, band.ScaleType, rubricLevel, band.MinScore, band.MaxScore, band.SortOrder); err != nil {
				return fmt.Errorf("upsert school grading band %s: %w", band.Grade, err)
			}
		}
	}

	return nil
}

// backoff returns an exponential backoff delay for the given prior attempt count.
func backoff(attempts int32) time.Duration {
	d := time.Duration(1<<uint(attempts)) * 10 * time.Second
	if d > 10*time.Minute {
		d = 10 * time.Minute
	}
	if d < 10*time.Second {
		d = 10 * time.Second
	}
	return d
}
