package service

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"somotracker/internal/platform/apperr"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/logger"
	"somotracker/internal/schools/store"
	storegen "somotracker/internal/schools/store/gen"
	systemsSvc "somotracker/internal/systems/service"
	termsSvc "somotracker/internal/terms/service"
	yearsSvc "somotracker/internal/years/service"
)

// defaultSchoolGradingScaleName is the name of the grading scale created for a
// school when its configuration is seeded from an education system.
const defaultSchoolGradingScaleName = "School Default Grading Scale"

// Service handles school business logic.
type Service struct {
	store      store.StoreInterface
	systemsSvc *systemsSvc.Service
	yearsSvc   *yearsSvc.Service
	termsSvc   *termsSvc.Service
	cfg        *config.Config
	log        *logger.Logger
}

// New creates a schools service.
func New(s store.StoreInterface, systemsSvc *systemsSvc.Service, yearsSvc *yearsSvc.Service, termsSvc *termsSvc.Service, cfg *config.Config, log *logger.Logger) *Service {
	return &Service{
		store:      s,
		systemsSvc: systemsSvc,
		yearsSvc:   yearsSvc,
		termsSvc:   termsSvc,
		cfg:        cfg,
		log:        log,
	}
}

// SchoolResponse represents a school in the API response.
type SchoolResponse struct {
	ID                    string    `json:"id"`
	OrganizationID        string    `json:"organization_id"`
	Name                  string    `json:"name"`
	CountryID             string    `json:"country_id,omitempty"`
	CountryCode           string    `json:"country_code,omitempty"`
	EducationSystemID     string    `json:"education_system_id,omitempty"`
	SchoolType            string    `json:"school_type,omitempty"`
	LanguageOfInstruction string    `json:"language_of_instruction,omitempty"`
	Status                string    `json:"status"`
	CreatedAt             time.Time `json:"created_at"`
	UpdatedAt             time.Time `json:"updated_at"`
}

// SchoolListResponse is the response for listing schools.
type SchoolListResponse struct {
	Schools []SchoolResponse `json:"schools"`
}

// SchoolConfigResponse represents a school with its full configuration.
type SchoolConfigResponse struct {
	School        SchoolResponse          `json:"school"`
	GradingScale  *GradingScaleResponse   `json:"grading_scale,omitempty"`
	GradingBands  []GradingBandResponse   `json:"grading_bands,omitempty"`
	Subjects      []SchoolSubjectResponse `json:"subjects,omitempty"`
	AcademicYears []AcademicYearResponse  `json:"academic_years,omitempty"`
}

// GradingScaleResponse represents a school grading scale.
type GradingScaleResponse struct {
	ID                string    `json:"id"`
	SchoolID          string    `json:"school_id"`
	EducationSystemID string    `json:"education_system_id"`
	Name              string    `json:"name"`
	IsDefault         bool      `json:"is_default"`
	IsActive          bool      `json:"is_active"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// GradingBandResponse represents a grading band.
type GradingBandResponse struct {
	ID                   string    `json:"id"`
	SchoolGradingScaleID string    `json:"school_grading_scale_id"`
	Grade                string    `json:"grade"`
	ScaleType            string    `json:"scale_type"`
	RubricLevel          *string   `json:"rubric_level,omitempty"`
	MinScore             string    `json:"min_score"`
	MaxScore             string    `json:"max_score"`
	SortOrder            int32     `json:"sort_order"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

// SchoolSubjectResponse represents a school subject.
type SchoolSubjectResponse struct {
	ID               string    `json:"id"`
	SchoolID         string    `json:"school_id"`
	EducationLevelID string    `json:"education_level_id"`
	Code             string    `json:"code"`
	Name             string    `json:"name"`
	IsCompulsory     bool      `json:"is_compulsory"`
	IsActive         bool      `json:"is_active"`
	CreatedAt        time.Time `json:"created_at"`
}

// AcademicYearResponse represents an academic year.
type AcademicYearResponse struct {
	ID        string    `json:"id"`
	SchoolID  string    `json:"school_id"`
	YearLabel string    `json:"year_label"`
	StartDate string    `json:"start_date"`
	EndDate   string    `json:"end_date"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// GradingBandInput represents input for creating/updating a grading band.
type GradingBandInput struct {
	ID          string  `json:"id" validate:"omitempty,uuid"`
	Grade       string  `json:"grade" validate:"required,max=64"`
	ScaleType   string  `json:"scale_type" validate:"required,oneof=percentage rubric,max=64"`
	RubricLevel *string `json:"rubric_level,omitempty" validate:"omitempty,max=128"`
	MinScore    string  `json:"min_score" validate:"required,number,max=32"`
	MaxScore    string  `json:"max_score" validate:"required,number,max=32"`
	SortOrder   int32   `json:"sort_order" validate:"gte=0,lte=1000"`
}

// SchoolSubjectInput represents input for creating/updating a school subject.
type SchoolSubjectInput struct {
	ID               string `json:"id" validate:"omitempty,uuid"`
	EducationLevelID string `json:"education_level_id" validate:"required,uuid"`
	Code             string `json:"code" validate:"required,max=64"`
	Name             string `json:"name" validate:"required,max=255"`
	IsCompulsory     bool   `json:"is_compulsory"`
	IsActive         bool   `json:"is_active"`
}

// ListSchools returns a page of schools for the current user.
func (s *Service) ListSchools(ctx context.Context, userID uuid.UUID, limit, offset int32) (SchoolListResponse, error) {
	schools, err := s.store.ListSchoolsByUser(ctx, userID, limit, offset)
	if err != nil {
		s.log.Error(ctx, err, "list schools by user failed")
		return SchoolListResponse{}, apperr.New(apperr.INTERNAL_ERROR, "list schools failed")
	}

	resp := SchoolListResponse{
		Schools: make([]SchoolResponse, len(schools)),
	}
	for i, school := range schools {
		resp.Schools[i] = SchoolResponse{
			ID:             school.ID.String(),
			OrganizationID: school.OrganizationID.String(),
			Name:           school.Name,
			Status:         string(school.Status),
			CreatedAt:      school.CreatedAt,
			UpdatedAt:      school.UpdatedAt,
		}
	}
	return resp, nil
}

// CreateSchool creates a new school within an organization.
func (s *Service) CreateSchool(ctx context.Context, orgID uuid.UUID, name string, countryID, educationSystemID uuid.NullUUID) (*storegen.School, error) {
	school, err := s.store.CreateSchool(ctx, orgID, name, countryID, educationSystemID)
	if err != nil {
		return nil, err
	}

	// Seed per-school configuration if an education system is specified.
	// Done after creation so grading bands, subjects, academic years, etc.
	// are populated from the education system.
	if educationSystemID.Valid {
		if err := s.SeedSchoolConfig(ctx, school.ID, educationSystemID.UUID); err != nil {
			return nil, fmt.Errorf("seed school config: %w", err)
		}
	}

	return school, nil
}

// CreateSchoolWithTx creates a new school within an organization within a transaction.
func (s *Service) CreateSchoolWithTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, name string, countryID, educationSystemID uuid.NullUUID) (*storegen.School, error) {
	store := s.store
	if tx != nil {
		store = s.store.WithTx(tx)
	}
	return store.CreateSchool(ctx, orgID, name, countryID, educationSystemID)
}

// SeedSchoolConfig seeds per-school configuration based on the education system.
// It is called within a transaction during onboarding.
func (s *Service) SeedSchoolConfig(ctx context.Context, schoolID uuid.UUID, educationSystemID uuid.UUID) error {
	return s.SeedSchoolConfigWithTx(ctx, nil, schoolID, educationSystemID)
}

// SeedSchoolConfigWithTx seeds per-school configuration within the given transaction.
// When tx is nil the calls run directly against the store's connection pool.
//
// The seeding is idempotent: every write is an upsert, so it can safely be
// re-run for the same school.
func (s *Service) SeedSchoolConfigWithTx(ctx context.Context, tx *sql.Tx, schoolID uuid.UUID, educationSystemID uuid.UUID) error {
	store := s.store
	if tx != nil {
		store = s.store.WithTx(tx)
	}

	// Get education levels for this system
	levels, err := s.systemsSvc.ListEducationSystemLevels(ctx, educationSystemID)
	if err != nil {
		return fmt.Errorf("list education levels: %w", err)
	}

	// Get subjects for this system
	subjects, err := s.systemsSvc.ListEducationSystemSubjects(ctx, educationSystemID)
	if err != nil {
		return fmt.Errorf("list education system subjects: %w", err)
	}

	// 1. Insert grade years for each education level
	type gradeYear struct {
		id        uuid.UUID
		gradeName string
	}
	var gradeYears []gradeYear

	for _, level := range levels {
		for i := 1; i <= int(level.YearCount); i++ {
			gradeName := fmt.Sprintf("Grade %d", i)
			if level.LevelName == "Early Years" {
				gradeName = fmt.Sprintf("PP%d", i)
			}
			id, err := store.UpsertGradeYear(ctx, schoolID, level.EducationLevelID, gradeName, int32(i), true)
			if err != nil {
				return fmt.Errorf("insert grade year %s: %w", gradeName, err)
			}
			gradeYears = append(gradeYears, gradeYear{id: id, gradeName: gradeName})
		}
	}

	// 2. Insert school subjects from global subjects
	for _, subject := range subjects {
		if _, err := store.UpsertSchoolSubject(ctx, schoolID, subject.EducationLevelID, subject.Code, subject.Name, subject.IsCompulsoryDefault, true); err != nil {
			return fmt.Errorf("insert school subject %s: %w", subject.Code, err)
		}
	}

	// 3. Insert default streams
	type stream struct {
		id   uuid.UUID
		name string
	}
	var streams []stream
	for i, name := range []string{"A", "B"} {
		st, err := store.UpsertStream(ctx, schoolID, name, int32(i+1), true)
		if err != nil {
			return fmt.Errorf("insert stream %s: %w", name, err)
		}
		streams = append(streams, stream{id: st.ID, name: name})
	}

	// 4. Insert classes (grade_year × stream)
	for _, gy := range gradeYears {
		for _, st := range streams {
			if _, err := store.UpsertClass(ctx, schoolID, gy.id, st.id, gy.gradeName+st.name, true); err != nil {
				return fmt.Errorf("insert class %s%s: %w", gy.gradeName, st.name, err)
			}
		}
	}

	// 5. Insert default academic year
	now := time.Now()
	academicYearID, err := s.yearsSvc.EnsureDefaultAcademicYear(ctx, tx, schoolID, now)
	if err != nil {
		return fmt.Errorf("insert academic year: %w", err)
	}

	// 6. Insert default academic terms (3 terms)
	if err := s.termsSvc.EnsureDefaultTerms(ctx, tx, schoolID, academicYearID, now); err != nil {
		return fmt.Errorf("insert academic terms: %w", err)
	}

	// 7. Seed school grading scale from the education system default
	systemScale, err := s.systemsSvc.GetEducationSystemDefaultGradingScale(ctx, educationSystemID)
	if err != nil && err != sql.ErrNoRows {
		return fmt.Errorf("find system grading scale: %w", err)
	}
	if err == nil {
		schoolScale, err := store.UpsertSchoolGradingScale(ctx, schoolID, educationSystemID, defaultSchoolGradingScaleName, true, true)
		if err != nil {
			return fmt.Errorf("insert school grading scale: %w", err)
		}

		// 8. Copy grading bands from the system scale to the school scale
		bands, err := s.systemsSvc.ListGradingBandsByScale(ctx, systemScale.ID)
		if err != nil {
			return fmt.Errorf("query system grading bands: %w", err)
		}
		for _, band := range bands {
			if _, err := store.UpsertSchoolGradingBand(ctx, schoolScale.ID, band.Grade, string(band.ScaleType), band.RubricLevel, band.MinScore, band.MaxScore, band.SortOrder); err != nil {
				return fmt.Errorf("insert school grading band %s: %w", band.Grade, err)
			}
		}
	}

	return nil
}

// GetSchoolByID returns a school by ID (for cross-package use).
func (s *Service) GetSchoolByID(ctx context.Context, schoolID uuid.UUID) (*storegen.GetSchoolByIDRow, error) {
	return s.store.GetSchoolByID(ctx, schoolID)
}

// GetSchoolStatus returns the status of a school by ID. It exists so callers
// that only need the status (e.g. session revalidation) do not depend on the
// generated row type.
func (s *Service) GetSchoolStatus(ctx context.Context, schoolID uuid.UUID) (string, error) {
	school, err := s.store.GetSchoolByID(ctx, schoolID)
	if err != nil {
		return "", err
	}
	return string(school.Status), nil
}

// GetSchoolSubjects returns a page of active subjects for a school.
func (s *Service) GetSchoolSubjects(ctx context.Context, schoolID uuid.UUID, limit, offset int32) ([]storegen.SchoolSubject, error) {
	return s.store.ListSchoolSubjects(ctx, schoolID, limit, offset)
}

// CheckSchoolAccess verifies the authenticated user has an active membership on the active school.
func (s *Service) CheckSchoolAccess(ctx context.Context, userID, schoolID uuid.UUID) error {
	us, err := s.store.GetUserSchoolByID(ctx, userID, schoolID)
	if err != nil {
		return apperr.New(apperr.FORBIDDEN, "no access to this school")
	}
	if us.Status != "ACTIVE" {
		return apperr.New(apperr.FORBIDDEN, "school access is not active")
	}
	return nil
}

// nullUUIDString returns the string value of a NullUUID, or empty string if null.
func nullUUIDString(n uuid.NullUUID) string {
	if n.Valid {
		return n.UUID.String()
	}
	return ""
}

// GetSchoolConfig returns a school with its full configuration.
func (s *Service) GetSchoolConfig(ctx context.Context, schoolID uuid.UUID) (SchoolConfigResponse, error) {
	school, err := s.store.GetSchoolByID(ctx, schoolID)
	if err != nil {
		return SchoolConfigResponse{}, apperr.New(apperr.NOT_FOUND, "school not found")
	}

	resp := SchoolConfigResponse{
		School: SchoolResponse{
			ID:                    school.ID.String(),
			OrganizationID:        school.OrganizationID.String(),
			Name:                  school.Name,
			CountryID:             nullUUIDString(school.CountryID),
			EducationSystemID:     nullUUIDString(school.EducationSystemID),
			SchoolType:            school.SchoolType.String,
			LanguageOfInstruction: school.LanguageOfInstruction.String,
			Status:                string(school.Status),
			CreatedAt:             school.CreatedAt,
			UpdatedAt:             school.UpdatedAt,
		},
	}

	scale, err := s.store.GetSchoolGradingScale(ctx, schoolID)
	if err != nil {
		if err == sql.ErrNoRows {
			// No grading scale for this school — not an error, just skip populating it.
		} else {
			return SchoolConfigResponse{}, apperr.New(apperr.INTERNAL_ERROR, "get grading scale failed")
		}
	}
	if scale != nil {
		resp.GradingScale = &GradingScaleResponse{
			ID:                scale.ID.String(),
			SchoolID:          scale.SchoolID.String(),
			EducationSystemID: scale.EducationSystemID.String(),
			Name:              scale.Name,
			IsDefault:         scale.IsDefault,
			IsActive:          scale.IsActive,
			CreatedAt:         scale.CreatedAt,
			UpdatedAt:         scale.UpdatedAt,
		}

		bands, err := s.store.ListSchoolGradingBands(ctx, schoolID)
		if err != nil {
			return SchoolConfigResponse{}, apperr.New(apperr.INTERNAL_ERROR, "get grading bands failed")
		}
		resp.GradingBands = make([]GradingBandResponse, len(bands))
		for i, b := range bands {
			var rubricLevel *string
			if b.RubricLevel.Valid {
				v := b.RubricLevel.String
				rubricLevel = &v
			}
			resp.GradingBands[i] = GradingBandResponse{
				ID:                   b.ID.String(),
				SchoolGradingScaleID: b.SchoolGradingScaleID.String(),
				Grade:                b.Grade,
				ScaleType:            b.ScaleType,
				RubricLevel:          rubricLevel,
				MinScore:             b.MinScore,
				MaxScore:             b.MaxScore,
				SortOrder:            b.SortOrder,
				CreatedAt:            b.CreatedAt,
				UpdatedAt:            b.UpdatedAt,
			}
		}
	}

	// The composite school-config response is capped by the configured maximum
	// page size so a school with an unbounded number of subjects cannot blow up
	// the response payload.
	configLimit := int32(s.cfg.MaxPageSize)
	subjects, err := s.store.ListSchoolSubjects(ctx, schoolID, configLimit, 0)
	if err != nil {
		return SchoolConfigResponse{}, apperr.New(apperr.INTERNAL_ERROR, "get subjects failed")
	}
	resp.Subjects = make([]SchoolSubjectResponse, len(subjects))
	for i, subj := range subjects {
		resp.Subjects[i] = SchoolSubjectResponse{
			ID:               subj.ID.String(),
			SchoolID:         subj.SchoolID.String(),
			EducationLevelID: subj.EducationLevelID.String(),
			Code:             subj.Code,
			Name:             subj.Name,
			IsCompulsory:     subj.IsCompulsory,
			IsActive:         subj.IsActive,
			CreatedAt:        subj.CreatedAt,
		}
	}

	// Academic years are fetched via a separate endpoint (cross-package reference
	// to the years domain), not embedded in the school config response.
	return resp, nil
}

// UpdateSchool updates basic school information.
func (s *Service) UpdateSchool(ctx context.Context, schoolID uuid.UUID, name, schoolType, languageOfInstruction string) error {
	return s.store.UpdateSchool(ctx, schoolID, name, schoolType, languageOfInstruction)
}

// DeleteSchool soft-deletes a school by setting deleted_at.
func (s *Service) DeleteSchool(ctx context.Context, schoolID uuid.UUID) error {
	return s.store.DeleteSchool(ctx, schoolID)
}

// UpdateSchoolGradingBands updates grading bands for a school's active scale.
func (s *Service) UpdateSchoolGradingBands(ctx context.Context, schoolID uuid.UUID, bands []GradingBandInput) error {
	scale, err := s.store.GetSchoolGradingScale(ctx, schoolID)
	if err != nil {
		if err == sql.ErrNoRows {
			return apperr.New(apperr.NOT_FOUND, "grading scale not found")
		}
		return apperr.New(apperr.INTERNAL_ERROR, "get grading scale failed")
	}

	for _, b := range bands {
		var rubricLevel sql.NullString
		if b.RubricLevel != nil {
			rubricLevel = sql.NullString{String: *b.RubricLevel, Valid: true}
		}
		_, err := s.store.UpsertSchoolGradingBand(ctx, scale.ID, b.Grade, b.ScaleType, rubricLevel, b.MinScore, b.MaxScore, b.SortOrder)
		if err != nil {
			return apperr.New(apperr.INTERNAL_ERROR, "upsert grading band failed")
		}
	}
	return nil
}

// UpdateSchoolSubjects updates school subjects.
func (s *Service) UpdateSchoolSubjects(ctx context.Context, schoolID uuid.UUID, subjects []SchoolSubjectInput) error {
	for _, subj := range subjects {
		var levelID uuid.UUID
		if subj.EducationLevelID != "" {
			var err error
			levelID, err = uuid.Parse(subj.EducationLevelID)
			if err != nil {
				return apperr.New(apperr.INVALID_REQUEST, "invalid education level ID")
			}
		}
		_, err := s.store.UpsertSchoolSubject(ctx, schoolID, levelID, subj.Code, subj.Name, subj.IsCompulsory, subj.IsActive)
		if err != nil {
			return apperr.New(apperr.INTERNAL_ERROR, "upsert subject failed")
		}
	}
	return nil
}

// ServiceInterface defines the methods the auth service needs from schools service.
type ServiceInterface interface {
	CreateSchool(ctx context.Context, orgID uuid.UUID, name string, countryID, educationSystemID uuid.NullUUID) (*storegen.School, error)
	CreateSchoolWithTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, name string, countryID, educationSystemID uuid.NullUUID) (*storegen.School, error)
	SeedSchoolConfig(ctx context.Context, schoolID uuid.UUID, educationSystemID uuid.UUID) error
	SeedSchoolConfigWithTx(ctx context.Context, tx *sql.Tx, schoolID uuid.UUID, educationSystemID uuid.UUID) error
}

// Compile-time check that *Service satisfies ServiceInterface.
var _ ServiceInterface = (*Service)(nil)
