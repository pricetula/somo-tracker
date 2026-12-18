package schools

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"
	systemsSvc "somotracker/internal/systems/service"
)

// systemsCurriculumReader adapts the systems service to the CurriculumReader
// interface. It is the anti-corruption layer that keeps the schools context
// from depending on systems package types directly.
type systemsCurriculumReader struct {
	svc *systemsSvc.Service
}

// NewSystemsCurriculumReader returns a CurriculumReader backed by the systems
// service.
func NewSystemsCurriculumReader(svc *systemsSvc.Service) CurriculumReader {
	return &systemsCurriculumReader{svc: svc}
}

// ListEducationSystemLevels returns the levels of an education system.
func (r *systemsCurriculumReader) ListEducationSystemLevels(ctx context.Context, educationSystemID uuid.UUID) ([]Level, error) {
	rows, err := r.svc.ListEducationSystemLevels(ctx, educationSystemID)
	if err != nil {
		return nil, err
	}

	levels := make([]Level, 0, len(rows))
	for _, row := range rows {
		levels = append(levels, Level{
			ID:        row.EducationLevelID1,
			LevelName: row.LevelName,
			SortOrder: row.SortOrder,
			YearCount: row.YearCount,
		})
	}
	return levels, nil
}

// ListEducationSystemSubjects returns the subjects of an education system.
func (r *systemsCurriculumReader) ListEducationSystemSubjects(ctx context.Context, educationSystemID uuid.UUID) ([]Subject, error) {
	rows, err := r.svc.ListEducationSystemSubjects(ctx, educationSystemID)
	if err != nil {
		return nil, err
	}

	subjects := make([]Subject, 0, len(rows))
	for _, row := range rows {
		subjects = append(subjects, Subject{
			ID:                  row.ID,
			Code:                row.Code,
			Name:                row.Name,
			IsCompulsoryDefault: row.IsCompulsoryDefault,
			EducationLevelID:    row.EducationLevelID,
		})
	}
	return subjects, nil
}

// GetDefaultGradingScale returns the default grading scale of an education
// system. It returns (nil, nil) when the system has no default scale, which is
// not an error condition for the seeder.
func (r *systemsCurriculumReader) GetDefaultGradingScale(ctx context.Context, educationSystemID uuid.UUID) (*GradingScale, error) {
	row, err := r.svc.GetEducationSystemDefaultGradingScale(ctx, educationSystemID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return &GradingScale{
		ID:                row.ID,
		EducationSystemID: row.EducationSystemID,
		Name:              row.Name,
		IsDefault:         row.IsDefault,
	}, nil
}

// ListGradingBandsByScale returns the bands belonging to a grading scale.
func (r *systemsCurriculumReader) ListGradingBandsByScale(ctx context.Context, scaleID uuid.UUID) ([]GradingBand, error) {
	rows, err := r.svc.ListGradingBandsByScale(ctx, scaleID)
	if err != nil {
		return nil, err
	}

	bands := make([]GradingBand, 0, len(rows))
	for _, row := range rows {
		var rubricLevel *string
		if row.RubricLevel.Valid {
			v := row.RubricLevel.String
			rubricLevel = &v
		}
		bands = append(bands, GradingBand{
			ID:          row.ID,
			Grade:       row.Grade,
			ScaleType:   string(row.ScaleType),
			RubricLevel: rubricLevel,
			MinScore:    row.MinScore,
			MaxScore:    row.MaxScore,
			SortOrder:   row.SortOrder,
		})
	}
	return bands, nil
}

// Compile-time check that *systemsCurriculumReader satisfies CurriculumReader.
var _ CurriculumReader = (*systemsCurriculumReader)(nil)
