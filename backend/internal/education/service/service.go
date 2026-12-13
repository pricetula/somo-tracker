package service

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	storegen "somotracker/internal/auth/store/gen"
	"somotracker/internal/education/store"
	"somotracker/internal/platform/apperr"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/logger"
)

// Service handles education business logic: countries, education systems.
type Service struct {
	store store.StoreInterface
	cfg   *config.Config
	log   *logger.Logger
}

// New creates an education service.
func New(s store.StoreInterface, cfg *config.Config, log *logger.Logger) *Service {
	return &Service{store: s, cfg: cfg, log: log}
}

// CountryResponse represents a country in the API response.
type CountryResponse struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Code      string    `json:"code"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CountryListResponse is the response for listing countries.
type CountryListResponse struct {
	Countries []CountryResponse `json:"countries"`
}

// EducationSystemLevelResponse represents a level within an education system.
type EducationSystemLevelResponse struct {
	ID        string    `json:"id"`
	LevelName string    `json:"level_name"`
	SortOrder int32     `json:"sort_order"`
	YearCount int32     `json:"year_count"`
	CreatedAt time.Time `json:"created_at"`
}

// EducationSystemGradingBandResponse represents a grading band.
type EducationSystemGradingBandResponse struct {
	ID          string    `json:"id"`
	Grade       string    `json:"grade"`
	ScaleType   string    `json:"scale_type"`
	RubricLevel *string   `json:"rubric_level,omitempty"`
	MinScore    string    `json:"min_score"`
	MaxScore    string    `json:"max_score"`
	SortOrder   int32     `json:"sort_order"`
	ScaleName   string    `json:"scale_name"`
	IsDefault   bool      `json:"is_default"`
	CreatedAt   time.Time `json:"created_at"`
}

// EducationSystemSubjectResponse represents a subject within an education system.
type EducationSystemSubjectResponse struct {
	ID                  string    `json:"id"`
	Code                string    `json:"code"`
	Name                string    `json:"name"`
	IsCompulsoryDefault bool      `json:"is_compulsory_default"`
	LevelName           string    `json:"level_name"`
	LevelSortOrder      int32     `json:"level_sort_order"`
	CreatedAt           time.Time `json:"created_at"`
}

// EducationSystemResponse represents an education system with all its details.
type EducationSystemResponse struct {
	ID           string                               `json:"id"`
	CountryID    string                               `json:"country_id"`
	CountryName  string                               `json:"country_name"`
	CountryCode  string                               `json:"country_code"`
	Name         string                               `json:"name"`
	Levels       []EducationSystemLevelResponse       `json:"levels"`
	GradingBands []EducationSystemGradingBandResponse `json:"grading_bands"`
	Subjects     []EducationSystemSubjectResponse     `json:"subjects"`
	CreatedAt    time.Time                            `json:"created_at"`
	UpdatedAt    time.Time                            `json:"updated_at"`
}

// EducationSystemListResponse is the response for listing education systems.
type EducationSystemListResponse struct {
	Systems []EducationSystemListItemResponse `json:"systems"`
}

// EducationSystemListItemResponse is a list item for education systems.
type EducationSystemListItemResponse struct {
	ID          string    `json:"id"`
	CountryID   string    `json:"country_id"`
	CountryName string    `json:"country_name"`
	CountryCode string    `json:"country_code"`
	Name        string    `json:"name"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ListCountries returns a page of countries.
func (s *Service) ListCountries(ctx context.Context, limit, offset int32) (CountryListResponse, error) {
	countries, err := s.store.ListCountries(ctx, limit, offset)
	if err != nil {
		s.log.Error(ctx, err, "list countries failed")
		return CountryListResponse{}, apperr.New(apperr.INTERNAL_ERROR, "list countries failed")
	}

	resp := CountryListResponse{
		Countries: make([]CountryResponse, len(countries)),
	}
	for i, c := range countries {
		resp.Countries[i] = CountryResponse{
			ID:        c.ID.String(),
			Name:      c.Name,
			Code:      c.Code,
			CreatedAt: c.CreatedAt,
			UpdatedAt: c.UpdatedAt,
		}
	}
	return resp, nil
}

// GetEducationSystem returns a single education system with all its details.
func (s *Service) GetEducationSystem(ctx context.Context, systemID uuid.UUID) (EducationSystemResponse, error) {
	system, err := s.store.GetEducationSystem(ctx, systemID)
	if err != nil {
		s.log.Error(ctx, err, "get education system failed", "id", systemID)
		return EducationSystemResponse{}, apperr.New(apperr.NOT_FOUND, "education system not found")
	}

	levels, err := s.store.ListEducationSystemLevels(ctx, systemID)
	if err != nil {
		s.log.Error(ctx, err, "list education system levels failed", "id", systemID)
		return EducationSystemResponse{}, apperr.New(apperr.INTERNAL_ERROR, "list levels failed")
	}

	bands, err := s.store.ListEducationSystemGradingBands(ctx, systemID)
	if err != nil {
		s.log.Error(ctx, err, "list grading bands failed", "id", systemID)
		return EducationSystemResponse{}, apperr.New(apperr.INTERNAL_ERROR, "list grading bands failed")
	}

	subjects, err := s.store.ListEducationSystemSubjects(ctx, systemID)
	if err != nil {
		s.log.Error(ctx, err, "list subjects failed", "id", systemID)
		return EducationSystemResponse{}, apperr.New(apperr.INTERNAL_ERROR, "list subjects failed")
	}

	resp := EducationSystemResponse{
		ID:           system.ID.String(),
		CountryID:    system.CountryID.String(),
		CountryName:  system.CountryName,
		CountryCode:  system.CountryCode,
		Name:         system.Name,
		Levels:       make([]EducationSystemLevelResponse, len(levels)),
		GradingBands: make([]EducationSystemGradingBandResponse, len(bands)),
		Subjects:     make([]EducationSystemSubjectResponse, len(subjects)),
		CreatedAt:    system.CreatedAt,
		UpdatedAt:    system.UpdatedAt,
	}

	for i, l := range levels {
		resp.Levels[i] = EducationSystemLevelResponse{
			ID:        l.EducationLevelID1.String(),
			LevelName: l.LevelName,
			SortOrder: l.SortOrder,
			YearCount: l.YearCount,
			CreatedAt: l.LevelCreatedAt,
		}
	}

	for i, b := range bands {
		var rubricLevel *string
		if b.RubricLevel.Valid {
			v := b.RubricLevel.String
			rubricLevel = &v
		}
		resp.GradingBands[i] = EducationSystemGradingBandResponse{
			ID:          b.ID.String(),
			Grade:       b.Grade,
			ScaleType:   string(b.ScaleType),
			RubricLevel: rubricLevel,
			MinScore:    b.MinScore,
			MaxScore:    b.MaxScore,
			SortOrder:   b.SortOrder,
			ScaleName:   b.ScaleName,
			IsDefault:   b.IsDefault,
			CreatedAt:   b.CreatedAt,
		}
	}

	for i, subj := range subjects {
		resp.Subjects[i] = EducationSystemSubjectResponse{
			ID:                  subj.ID.String(),
			Code:                subj.Code,
			Name:                subj.Name,
			IsCompulsoryDefault: subj.IsCompulsoryDefault,
			LevelName:           subj.LevelName,
			LevelSortOrder:      subj.SortOrder,
			CreatedAt:           subj.CreatedAt,
		}
	}

	return resp, nil
}

// ListEducationSystems returns a page of education systems.
func (s *Service) ListEducationSystems(ctx context.Context, limit, offset int32) (EducationSystemListResponse, error) {
	systems, err := s.store.ListEducationSystems(ctx, limit, offset)
	if err != nil {
		s.log.Error(ctx, err, "list education systems failed")
		return EducationSystemListResponse{}, apperr.New(apperr.INTERNAL_ERROR, "list education systems failed")
	}

	resp := EducationSystemListResponse{
		Systems: make([]EducationSystemListItemResponse, len(systems)),
	}
	for i, sys := range systems {
		resp.Systems[i] = EducationSystemListItemResponse{
			ID:          sys.ID.String(),
			CountryID:   sys.CountryID.String(),
			CountryName: sys.CountryName,
			CountryCode: sys.CountryCode,
			Name:        sys.Name,
			CreatedAt:   sys.CreatedAt,
			UpdatedAt:   sys.UpdatedAt,
		}
	}
	return resp, nil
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

// AcademicTermResponse represents an academic term.
type AcademicTermResponse struct {
	ID             string    `json:"id"`
	SchoolID       string    `json:"school_id"`
	AcademicYearID string    `json:"academic_year_id"`
	TermName       string    `json:"term_name"`
	StartDate      string    `json:"start_date"`
	EndDate        string    `json:"end_date"`
	SortOrder      int32     `json:"sort_order"`
	CreatedAt      time.Time `json:"created_at"`
}

// GetSchools returns a page of schools for the current user.
func (s *Service) GetSchools(ctx context.Context, userID uuid.UUID, limit, offset int32) (SchoolListResponse, error) {
	schools, err := s.store.ListSchoolsByUser(ctx, userID, limit, offset)
	if err != nil {
		s.log.Error(ctx, err, "get schools by user failed")
		return SchoolListResponse{}, apperr.New(apperr.INTERNAL_ERROR, "get schools failed")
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

	years, err := s.store.ListAcademicYearsPage(ctx, schoolID, configLimit, 0)
	if err != nil {
		return SchoolConfigResponse{}, apperr.New(apperr.INTERNAL_ERROR, "get academic years failed")
	}
	resp.AcademicYears = make([]AcademicYearResponse, len(years))
	for i, year := range years {
		resp.AcademicYears[i] = AcademicYearResponse{
			ID:        year.ID.String(),
			SchoolID:  year.SchoolID.String(),
			YearLabel: year.YearLabel,
			StartDate: year.StartDate.Format("2006-01-02"),
			EndDate:   year.EndDate.Format("2006-01-02"),
			IsActive:  year.IsActive,
			CreatedAt: year.CreatedAt,
			UpdatedAt: year.UpdatedAt,
		}
	}

	return resp, nil
}

// UpdateSchool updates basic school information.
func (s *Service) UpdateSchool(ctx context.Context, schoolID uuid.UUID, name, schoolType, languageOfInstruction string) error {
	return s.store.UpdateSchool(ctx, schoolID, name, schoolType, languageOfInstruction)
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

// AcademicYearInput represents input for creating/updating an academic year.
type AcademicYearInput struct {
	YearLabel string `json:"year_label" validate:"required"`
	StartDate string `json:"start_date" validate:"required"`
	EndDate   string `json:"end_date" validate:"required"`
	IsActive  bool   `json:"is_active"`
}

// AcademicTermInput represents input for creating/updating an academic term.
type AcademicTermInput struct {
	TermName  string `json:"term_name" validate:"required"`
	StartDate string `json:"start_date" validate:"required"`
	EndDate   string `json:"end_date" validate:"required"`
	SortOrder int32  `json:"sort_order"`
}

// nullUUIDString returns the string value of a NullUUID, or empty string if null.
func nullUUIDString(n uuid.NullUUID) string {
	if n.Valid {
		return n.UUID.String()
	}
	return ""
}

// GetSchoolByID returns a school by ID.
func (s *Service) GetSchoolByID(ctx context.Context, schoolID uuid.UUID) (*storegen.GetSchoolByIDRow, error) {
	return s.store.GetSchoolByID(ctx, schoolID)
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

// ListAcademicYears returns a page of academic years for a school.
func (s *Service) ListAcademicYears(ctx context.Context, schoolID uuid.UUID, limit, offset int32) ([]storegen.ListAcademicYearsPageRow, error) {
	return s.store.ListAcademicYearsPage(ctx, schoolID, limit, offset)
}

// CreateAcademicYear creates a new academic year for a school.
func (s *Service) CreateAcademicYear(ctx context.Context, schoolID uuid.UUID, yearLabel string, startDate, endDate time.Time, isActive bool) (*storegen.CreateAcademicYearRow, error) {
	return s.store.CreateAcademicYear(ctx, schoolID, yearLabel, startDate, endDate, isActive)
}

// UpdateAcademicYear updates an academic year, scoped to the given school.
func (s *Service) UpdateAcademicYear(ctx context.Context, yearID, schoolID uuid.UUID, yearLabel string, startDate, endDate time.Time, isActive bool) error {
	return s.store.UpdateAcademicYear(ctx, yearID, schoolID, yearLabel, startDate, endDate, isActive)
}

// GetAcademicYearByID returns an academic year by ID.
func (s *Service) GetAcademicYearByID(ctx context.Context, yearID uuid.UUID) (*storegen.GetAcademicYearByIDRow, error) {
	return s.store.GetAcademicYearByID(ctx, yearID)
}

// CreateAcademicTerm creates a new academic term for a school.
func (s *Service) CreateAcademicTerm(ctx context.Context, schoolID, academicYearID uuid.UUID, termName string, startDate, endDate time.Time, sortOrder int32) (*storegen.AcademicTerm, error) {
	return s.store.CreateAcademicTerm(ctx, schoolID, academicYearID, termName, startDate, endDate, sortOrder)
}

// ListAcademicTerms returns a page of academic terms for a school and year.
func (s *Service) ListAcademicTerms(ctx context.Context, schoolID, academicYearID uuid.UUID, limit, offset int32) ([]storegen.AcademicTerm, error) {
	return s.store.ListAcademicTerms(ctx, schoolID, academicYearID, limit, offset)
}

// UpdateAcademicTerm updates an academic term, scoped to the given school and year.
func (s *Service) UpdateAcademicTerm(ctx context.Context, termID, schoolID, academicYearID uuid.UUID, termName string, startDate, endDate time.Time, sortOrder int32) error {
	return s.store.UpdateAcademicTerm(ctx, termID, schoolID, academicYearID, termName, startDate, endDate, sortOrder)
}
