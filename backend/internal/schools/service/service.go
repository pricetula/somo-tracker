package service

import (
	"context"
	"database/sql"
	"strconv"
	"time"

	"github.com/google/uuid"
	"somotracker/internal/platform/apperr"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/logger"
	"somotracker/internal/schools/store"
	storegen "somotracker/internal/schools/store/gen"
)

// Service handles school business logic.
type Service struct {
	store store.StoreInterface
	cfg   *config.Config
	log   *logger.Logger
}

// New creates a schools service.
func New(s store.StoreInterface, cfg *config.Config, log *logger.Logger) *Service {
	return &Service{
		store: s,
		cfg:   cfg,
		log:   log,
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
// Per-school seeding is enqueued asynchronously via the school_seeding_outbox
// table instead of running synchronously in the request path.
func (s *Service) CreateSchool(ctx context.Context, orgID uuid.UUID, name string, countryID, educationSystemID uuid.NullUUID) (*storegen.School, error) {
	school, err := s.store.CreateSchool(ctx, orgID, name, countryID, educationSystemID)
	if err != nil {
		return nil, err
	}

	// Enqueue per-school seeding asynchronously if an education system is specified.
	// The SchoolSeeder worker processes this outbox row outside the request path.
	if educationSystemID.Valid {
		if _, err := s.store.CreateSchoolSeedingOutbox(ctx, school.ID, educationSystemID); err != nil {
			s.log.Error(ctx, err, "create school seeding outbox failed", "school_id", school.ID)
			// Do not fail school creation if outbox enqueue fails; the seeder
			// will not have a job to process, but the school exists.
		}
	}

	return school, nil
}

// CreateSchoolWithTx creates a new school within an organization within a transaction.
// Per-school seeding is enqueued asynchronously via the school_seeding_outbox
// table instead of running synchronously in the request path.
func (s *Service) CreateSchoolWithTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, name string, countryID, educationSystemID uuid.NullUUID) (*storegen.School, error) {
	store := s.store
	if tx != nil {
		store = s.store.WithTx(tx)
	}
	school, err := store.CreateSchool(ctx, orgID, name, countryID, educationSystemID)
	if err != nil {
		return nil, err
	}

	// Enqueue per-school seeding asynchronously within the same transaction.
	if educationSystemID.Valid {
		if _, err := store.CreateSchoolSeedingOutbox(ctx, school.ID, educationSystemID); err != nil {
			s.log.Error(ctx, err, "create school seeding outbox failed", "school_id", school.ID)
		}
	}

	return school, nil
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

// GetSchoolResponse returns a SchoolResponse for a school by ID.
func (s *Service) GetSchoolResponse(ctx context.Context, schoolID uuid.UUID) (*SchoolResponse, error) {
	school, err := s.store.GetSchoolByID(ctx, schoolID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, apperr.New(apperr.NOT_FOUND, "school not found")
		}
		s.log.Error(ctx, err, "get school failed", "school_id", schoolID)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to get school")
	}

	return &SchoolResponse{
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
	}, nil
}

// CreateSchoolSubject creates a single school subject.
func (s *Service) CreateSchoolSubject(ctx context.Context, schoolID uuid.UUID, input SchoolSubjectInput) (*SchoolSubjectResponse, error) {
	var levelID uuid.UUID
	if input.EducationLevelID != "" {
		var err error
		levelID, err = uuid.Parse(input.EducationLevelID)
		if err != nil {
			return nil, apperr.New(apperr.INVALID_REQUEST, "invalid education level ID")
		}
	}
	subj, err := s.store.UpsertSchoolSubject(ctx, schoolID, levelID, input.Code, input.Name, input.IsCompulsory, input.IsActive)
	if err != nil {
		s.log.Error(ctx, err, "upsert school subject failed", "school_id", schoolID)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to create subject")
	}

	return &SchoolSubjectResponse{
		ID:               subj.ID.String(),
		SchoolID:         subj.SchoolID.String(),
		EducationLevelID: subj.EducationLevelID.String(),
		Code:             subj.Code,
		Name:             subj.Name,
		IsCompulsory:     subj.IsCompulsory,
		IsActive:         subj.IsActive,
		CreatedAt:        subj.CreatedAt,
	}, nil
}

// UpdateSchoolSubjectFlags updates the compulsory/active flags of a subject.
func (s *Service) UpdateSchoolSubjectFlags(ctx context.Context, subjectID, schoolID uuid.UUID, isCompulsory, isActive bool) error {
	if err := s.store.UpdateSchoolSubjectFlags(ctx, subjectID, schoolID, isCompulsory, isActive); err != nil {
		if err == sql.ErrNoRows {
			return apperr.New(apperr.NOT_FOUND, "subject not found")
		}
		s.log.Error(ctx, err, "update subject flags failed", "subject_id", subjectID)
		return apperr.New(apperr.INTERNAL_ERROR, "failed to update subject flags")
	}
	return nil
}

// GetSchoolGradingBands returns all grading bands for a school's active scale.
func (s *Service) GetSchoolGradingBands(ctx context.Context, schoolID uuid.UUID) (*GradingScaleResponse, []GradingBandResponse, error) {
	scale, err := s.store.GetSchoolGradingScale(ctx, schoolID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil, apperr.New(apperr.NOT_FOUND, "grading scale not found")
		}
		return nil, nil, apperr.New(apperr.INTERNAL_ERROR, "get grading scale failed")
	}

	bands, err := s.store.ListSchoolGradingBands(ctx, schoolID)
	if err != nil {
		return nil, nil, apperr.New(apperr.INTERNAL_ERROR, "get grading bands failed")
	}

	scaleResp := &GradingScaleResponse{
		ID:                scale.ID.String(),
		SchoolID:          scale.SchoolID.String(),
		EducationSystemID: scale.EducationSystemID.String(),
		Name:              scale.Name,
		IsDefault:         scale.IsDefault,
		IsActive:          scale.IsActive,
		CreatedAt:         scale.CreatedAt,
		UpdatedAt:         scale.UpdatedAt,
	}

	bandResps := make([]GradingBandResponse, len(bands))
	for i, b := range bands {
		var rubricLevel *string
		if b.RubricLevel.Valid {
			v := b.RubricLevel.String
			rubricLevel = &v
		}
		bandResps[i] = GradingBandResponse{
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

	return scaleResp, bandResps, nil
}

// CreateSchoolGradingBand creates a grading band for the school's active scale.
func (s *Service) CreateSchoolGradingBand(ctx context.Context, schoolID uuid.UUID, input GradingBandInput) (*GradingBandResponse, error) {
	scale, err := s.store.GetSchoolGradingScale(ctx, schoolID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, apperr.New(apperr.NOT_FOUND, "grading scale not found")
		}
		return nil, apperr.New(apperr.INTERNAL_ERROR, "get grading scale failed")
	}

	// Validate min_score <= max_score
	minScore, err1 := strconv.ParseFloat(input.MinScore, 64)
	maxScore, err2 := strconv.ParseFloat(input.MaxScore, 64)
	if err1 != nil || err2 != nil || minScore > maxScore {
		return nil, apperr.New(apperr.INVALID_REQUEST, "min_score must be <= max_score")
	}

	var rubricLevel sql.NullString
	if input.RubricLevel != nil {
		rubricLevel = sql.NullString{String: *input.RubricLevel, Valid: true}
	}

	band, err := s.store.UpsertSchoolGradingBand(ctx, scale.ID, input.Grade, input.ScaleType, rubricLevel, input.MinScore, input.MaxScore, input.SortOrder)
	if err != nil {
		s.log.Error(ctx, err, "upsert grading band failed", "school_id", schoolID)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to create grading band")
	}

	var rubricLevelResp *string
	if band.RubricLevel.Valid {
		v := band.RubricLevel.String
		rubricLevelResp = &v
	}

	return &GradingBandResponse{
		ID:                   band.ID.String(),
		SchoolGradingScaleID: band.SchoolGradingScaleID.String(),
		Grade:                band.Grade,
		ScaleType:            band.ScaleType,
		RubricLevel:          rubricLevelResp,
		MinScore:             band.MinScore,
		MaxScore:             band.MaxScore,
		SortOrder:            band.SortOrder,
		CreatedAt:            band.CreatedAt,
		UpdatedAt:            band.UpdatedAt,
	}, nil
}

// UpdateSchoolGradingBand updates a grading band by ID.
func (s *Service) UpdateSchoolGradingBand(ctx context.Context, bandID, schoolID uuid.UUID, input GradingBandInput) (*GradingBandResponse, error) {
	band, err := s.store.GetSchoolGradingBandByID(ctx, bandID, schoolID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, apperr.New(apperr.NOT_FOUND, "grading band not found")
		}
		return nil, apperr.New(apperr.INTERNAL_ERROR, "get grading band failed")
	}

	// Validate min_score <= max_score
	minScore, err1 := strconv.ParseFloat(input.MinScore, 64)
	maxScore, err2 := strconv.ParseFloat(input.MaxScore, 64)
	if err1 != nil || err2 != nil || minScore > maxScore {
		return nil, apperr.New(apperr.INVALID_REQUEST, "min_score must be <= max_score")
	}

	var rubricLevel sql.NullString
	if input.RubricLevel != nil {
		rubricLevel = sql.NullString{String: *input.RubricLevel, Valid: true}
	}

	if err := s.store.UpdateSchoolGradingBand(ctx, band.ID.String(), input.Grade, input.ScaleType, rubricLevel, input.MinScore, input.MaxScore, input.SortOrder, schoolID); err != nil {
		s.log.Error(ctx, err, "update grading band failed", "band_id", bandID)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to update grading band")
	}

	var rubricLevelResp *string
	if band.RubricLevel.Valid {
		v := band.RubricLevel.String
		rubricLevelResp = &v
	}

	return &GradingBandResponse{
		ID:                   band.ID.String(),
		SchoolGradingScaleID: band.SchoolGradingScaleID.String(),
		Grade:                input.Grade,
		ScaleType:            input.ScaleType,
		RubricLevel:          rubricLevelResp,
		MinScore:             input.MinScore,
		MaxScore:             input.MaxScore,
		SortOrder:            input.SortOrder,
		CreatedAt:            band.CreatedAt,
		UpdatedAt:            time.Now(),
	}, nil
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
}

// Compile-time check that *Service satisfies ServiceInterface.
var _ ServiceInterface = (*Service)(nil)

// GetSchoolSubjectsWithLevel returns a page of subjects for a school with
// education level info, supporting search, is_compulsory, is_active filters
// and dynamic sorting. Fetches limit+1 rows to determine hasMore.
func (s *Service) GetSchoolSubjectsWithLevel(ctx context.Context, schoolID uuid.UUID, educationLevelID uuid.NullUUID, limit, offset int32, search string, isCompulsory, isActive string, sortBy, sortOrder string) ([]storegen.ListSchoolSubjectsWithLevelRow, bool, string) {
	// Fetch one extra row to determine whether more pages exist.
	fetchLimit := limit + 1
	rows, err := s.store.ListSchoolSubjectsWithLevel(ctx, schoolID, educationLevelID, fetchLimit, offset, search, isCompulsory, isActive, sortBy, sortOrder)
	if err != nil {
		s.log.Error(ctx, err, "list school subjects failed", "school_id", schoolID)
		return nil, false, ""
	}

	hasMore := int32(len(rows)) > fetchLimit - 1 // len(rows) > limit
	if hasMore {
		rows = rows[:limit]
	}

	nextCursor := ""
	if hasMore {
		nextCursor = strconv.Itoa(int(offset) + int(limit))
	}

	return rows, hasMore, nextCursor
}

// GetSchoolSubjectByID returns a single school subject by ID.
func (s *Service) GetSchoolSubjectByID(ctx context.Context, subjectID, schoolID uuid.UUID) (*SchoolSubjectResponse, error) {
	subj, err := s.store.GetSchoolSubjectByID(ctx, subjectID, schoolID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, apperr.New(apperr.NOT_FOUND, "subject not found")
		}
		s.log.Error(ctx, err, "get subject failed", "subject_id", subjectID)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to get subject")
	}
	return &SchoolSubjectResponse{
		ID:               subj.ID.String(),
		SchoolID:         subj.SchoolID.String(),
		EducationLevelID: subj.EducationLevelID.String(),
		Code:             subj.Code,
		Name:             subj.Name,
		IsCompulsory:     subj.IsCompulsory,
		IsActive:         subj.IsActive,
		CreatedAt:        subj.CreatedAt,
	}, nil
}
