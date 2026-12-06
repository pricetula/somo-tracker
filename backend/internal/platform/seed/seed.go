// Package seed provides idempotent seeding of global/reference tables.
// It is safe to re-run on an existing database (uses ON CONFLICT DO NOTHING/UPDATE).
package seed

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"somotracker/internal/platform/logger"
)

// seedDir resolves the backend/seed/global directory relative to this source
// file so seeding works regardless of the current working directory (important
// for integration tests, which run from their package directory).
func seedDir() string {
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		return "./seed/global"
	}
	dir := filepath.Dir(filename)
	// backend/internal/platform/seed -> backend/seed/global
	candidate := filepath.Join(dir, "..", "..", "..", "seed", "global")
	if info, err := os.Stat(candidate); err == nil && info.IsDir() {
		return candidate
	}
	return "./seed/global"
}

type countrySeed struct {
	Name string `json:"name"`
	Code string `json:"code"`
}

type educationSystemSeed struct {
	CountryCode string `json:"country_code"`
	Name        string `json:"name"`
}

type educationLevelSeed struct {
	EducationSystemName string `json:"education_system_name"`
	Name                string `json:"name"`
	SortOrder           int    `json:"sort_order"`
	YearCount           int    `json:"year_count"`
}

type gradingScaleSeed struct {
	EducationSystemName string `json:"education_system_name"`
	Name                string `json:"name"`
	IsDefault           bool   `json:"is_default"`
}

type gradingBandSeed struct {
	EducationSystemName string  `json:"education_system_name"`
	GradingScaleName    string  `json:"grading_scale_name"`
	Grade               string  `json:"grade"`
	ScaleType           string  `json:"scale_type"`
	RubricLevel         *string `json:"rubric_level"`
	MinScore            float64 `json:"min_score"`
	MaxScore            float64 `json:"max_score"`
	SortOrder           int     `json:"sort_order"`
}

type subjectSeed struct {
	EducationLevelName  string `json:"education_level_name"`
	Code                string `json:"code"`
	Name                string `json:"name"`
	IsCompulsoryDefault bool   `json:"is_compulsory_default"`
}

type topicSeed struct {
	SubjectCode string `json:"subject_code"`
	Name        string `json:"name"`
	SortOrder   int    `json:"sort_order"`
}

type subTopicSeed struct {
	SubjectCode string `json:"subject_code"`
	TopicName   string `json:"topic_name"`
	Name        string `json:"name"`
	SortOrder   int    `json:"sort_order"`
}

type ids struct {
	countryIDs      map[string]string // code -> id
	eduSystemIDs    map[string]string // name -> id
	eduLevelIDs     map[string]string // "systemName:levelName" -> id
	gradingScaleIDs map[string]string // "systemName:scaleName" -> id
	subjectIDs      map[string]string // code -> id
	topicIDs        map[string]string // "subjectCode:topicName" -> id
}

func newIDs() *ids {
	return &ids{
		countryIDs:      make(map[string]string),
		eduSystemIDs:    make(map[string]string),
		eduLevelIDs:     make(map[string]string),
		gradingScaleIDs: make(map[string]string),
		subjectIDs:      make(map[string]string),
		topicIDs:        make(map[string]string),
	}
}

// Run executes the full seed pipeline against the given database.
func Run(ctx context.Context, db *sql.DB, log *logger.Logger) error {
	ids := newIDs()

	if err := seedCountries(ctx, db, ids, log); err != nil {
		return fmt.Errorf("seed countries: %w", err)
	}
	if err := seedEducationSystems(ctx, db, ids, log); err != nil {
		return fmt.Errorf("seed education systems: %w", err)
	}
	if err := seedEducationLevels(ctx, db, ids, log); err != nil {
		return fmt.Errorf("seed education levels: %w", err)
	}
	if err := seedGradingScales(ctx, db, ids, log); err != nil {
		return fmt.Errorf("seed grading scales: %w", err)
	}
	if err := seedGradingBands(ctx, db, ids, log); err != nil {
		return fmt.Errorf("seed grading bands: %w", err)
	}
	if err := seedSubjects(ctx, db, ids, log); err != nil {
		return fmt.Errorf("seed subjects: %w", err)
	}
	if err := seedTopics(ctx, db, ids, log); err != nil {
		return fmt.Errorf("seed topics: %w", err)
	}
	if err := seedSubTopics(ctx, db, ids, log); err != nil {
		return fmt.Errorf("seed sub-topics: %w", err)
	}
	return nil
}

func loadJSON[T any](path string) ([]T, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	var items []T
	if err := json.Unmarshal(data, &items); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	return items, nil
}

func seedCountries(ctx context.Context, db *sql.DB, ids *ids, log *logger.Logger) error {
	items, err := loadJSON[countrySeed](seedDir() + "/countries.json")
	if err != nil {
		return err
	}
	for _, item := range items {
		var id string
		err := db.QueryRowContext(ctx,
			`INSERT INTO countries (name, code) VALUES ($1, $2)
			 ON CONFLICT (code) DO UPDATE SET name = EXCLUDED.name
			 RETURNING id`,
			item.Name, item.Code,
		).Scan(&id)
		if err != nil {
			return fmt.Errorf("insert country %s: %w", item.Code, err)
		}
		ids.countryIDs[item.Code] = id
		log.Info(ctx, "seeded country", "code", item.Code, "name", item.Name)
	}
	return nil
}

func seedEducationSystems(ctx context.Context, db *sql.DB, ids *ids, log *logger.Logger) error {
	items, err := loadJSON[educationSystemSeed](seedDir() + "/education_systems.json")
	if err != nil {
		return err
	}
	for _, item := range items {
		countryID, ok := ids.countryIDs[item.CountryCode]
		if !ok {
			return fmt.Errorf("country %s not found for education system %s", item.CountryCode, item.Name)
		}
		var id string
		err := db.QueryRowContext(ctx,
			`INSERT INTO education_systems (country_id, name) VALUES ($1, $2)
			 ON CONFLICT (country_id, name) DO UPDATE SET name = EXCLUDED.name
			 RETURNING id`,
			countryID, item.Name,
		).Scan(&id)
		if err != nil {
			return fmt.Errorf("insert education system %s: %w", item.Name, err)
		}
		ids.eduSystemIDs[item.Name] = id
		log.Info(ctx, "seeded education system", "name", item.Name)
	}
	return nil
}

func seedEducationLevels(ctx context.Context, db *sql.DB, ids *ids, log *logger.Logger) error {
	items, err := loadJSON[educationLevelSeed](seedDir() + "/education_levels.json")
	if err != nil {
		return err
	}
	for _, item := range items {
		systemID, ok := ids.eduSystemIDs[item.EducationSystemName]
		if !ok {
			return fmt.Errorf("education system %s not found", item.EducationSystemName)
		}
		var id string
		err := db.QueryRowContext(ctx,
			`INSERT INTO education_levels (education_system_id, name, sort_order, year_count)
			 VALUES ($1, $2, $3, $4)
			 ON CONFLICT (education_system_id, name) DO UPDATE SET sort_order = EXCLUDED.sort_order, year_count = EXCLUDED.year_count
			 RETURNING id`,
			systemID, item.Name, item.SortOrder, item.YearCount,
		).Scan(&id)
		if err != nil {
			return fmt.Errorf("insert education level %s: %w", item.Name, err)
		}
		key := item.EducationSystemName + ":" + item.Name
		ids.eduLevelIDs[key] = id
		log.Info(ctx, "seeded education level", "system", item.EducationSystemName, "level", item.Name)
	}
	return nil
}

func seedGradingScales(ctx context.Context, db *sql.DB, ids *ids, log *logger.Logger) error {
	items, err := loadJSON[gradingScaleSeed](seedDir() + "/grading_scales.json")
	if err != nil {
		return err
	}
	for _, item := range items {
		systemID, ok := ids.eduSystemIDs[item.EducationSystemName]
		if !ok {
			return fmt.Errorf("education system %s not found", item.EducationSystemName)
		}
		var id string
		err := db.QueryRowContext(ctx,
			`INSERT INTO grading_scales (education_system_id, school_id, name, is_default)
			 VALUES ($1, NULL, $2, $3)
			 ON CONFLICT (education_system_id, name, school_id) DO UPDATE SET is_default = EXCLUDED.is_default
			 RETURNING id`,
			systemID, item.Name, item.IsDefault,
		).Scan(&id)
		if err != nil {
			return fmt.Errorf("insert grading scale %s: %w", item.Name, err)
		}
		key := item.EducationSystemName + ":" + item.Name
		ids.gradingScaleIDs[key] = id
		log.Info(ctx, "seeded grading scale", "system", item.EducationSystemName, "name", item.Name)
	}
	return nil
}

func seedGradingBands(ctx context.Context, db *sql.DB, ids *ids, log *logger.Logger) error {
	items, err := loadJSON[gradingBandSeed](seedDir() + "/grading_bands.json")
	if err != nil {
		return err
	}
	for _, item := range items {
		scaleKey := item.EducationSystemName + ":" + item.GradingScaleName
		scaleID, ok := ids.gradingScaleIDs[scaleKey]
		if !ok {
			return fmt.Errorf("grading scale %s not found for education system %s", item.GradingScaleName, item.EducationSystemName)
		}
		var rubricLevel interface{}
		if item.RubricLevel != nil {
			rubricLevel = *item.RubricLevel
		}
		_, err := db.ExecContext(ctx,
			`INSERT INTO grading_bands (grading_scale_id, grade, scale_type, rubric_level, min_score, max_score, sort_order)
			 VALUES ($1, $2, $3, $4, $5, $6, $7)
			 ON CONFLICT (grading_scale_id, grade) DO UPDATE SET
			 scale_type = EXCLUDED.scale_type,
			 rubric_level = EXCLUDED.rubric_level,
			 min_score = EXCLUDED.min_score,
			 max_score = EXCLUDED.max_score,
			 sort_order = EXCLUDED.sort_order`,
			scaleID, item.Grade, item.ScaleType, rubricLevel, item.MinScore, item.MaxScore, item.SortOrder,
		)
		if err != nil {
			return fmt.Errorf("insert grading band %s: %w", item.Grade, err)
		}
		log.Info(ctx, "seeded grading band", "scale", item.GradingScaleName, "grade", item.Grade)
	}
	return nil
}

func seedSubjects(ctx context.Context, db *sql.DB, ids *ids, log *logger.Logger) error {
	items, err := loadJSON[subjectSeed](seedDir() + "/subjects.json")
	if err != nil {
		return err
	}
	for _, item := range items {
		levelKey := findEducationLevelKey(ids.eduLevelIDs, item.EducationLevelName)
		if levelKey == "" {
			return fmt.Errorf("education level %s not found", item.EducationLevelName)
		}
		levelID, ok := ids.eduLevelIDs[levelKey]
		if !ok {
			return fmt.Errorf("education level id not found for %s", levelKey)
		}
		systemID := findSystemIDForLevel(levelKey, ids.eduSystemIDs)
		var id string
		err := db.QueryRowContext(ctx,
			`INSERT INTO subjects (education_system_id, education_level_id, code, name, is_compulsory_default)
			 VALUES ($1, $2, $3, $4, $5)
			 ON CONFLICT (education_system_id, education_level_id, code) DO UPDATE SET
			 name = EXCLUDED.name,
			 is_compulsory_default = EXCLUDED.is_compulsory_default
			 RETURNING id`,
			systemID, levelID, item.Code, item.Name, item.IsCompulsoryDefault,
		).Scan(&id)
		if err != nil {
			return fmt.Errorf("insert subject %s: %w", item.Code, err)
		}
		ids.subjectIDs[item.Code] = id
		log.Info(ctx, "seeded subject", "code", item.Code, "name", item.Name)
	}
	return nil
}

func seedTopics(ctx context.Context, db *sql.DB, ids *ids, log *logger.Logger) error {
	items, err := loadJSON[topicSeed](seedDir() + "/topics.json")
	if err != nil {
		return err
	}
	for _, item := range items {
		subjectID, ok := ids.subjectIDs[item.SubjectCode]
		if !ok {
			return fmt.Errorf("subject %s not found", item.SubjectCode)
		}
		var id string
		err := db.QueryRowContext(ctx,
			`INSERT INTO topics (subject_id, name, sort_order)
			 VALUES ($1, $2, $3)
			 ON CONFLICT (subject_id, name) DO UPDATE SET sort_order = EXCLUDED.sort_order
			 RETURNING id`,
			subjectID, item.Name, item.SortOrder,
		).Scan(&id)
		if err != nil {
			return fmt.Errorf("insert topic %s: %w", item.Name, err)
		}
		key := item.SubjectCode + ":" + item.Name
		ids.topicIDs[key] = id
		log.Info(ctx, "seeded topic", "subject", item.SubjectCode, "name", item.Name)
	}
	return nil
}

func seedSubTopics(ctx context.Context, db *sql.DB, ids *ids, log *logger.Logger) error {
	items, err := loadJSON[subTopicSeed](seedDir() + "/sub_topics.json")
	if err != nil {
		return err
	}
	for _, item := range items {
		topicKey := item.SubjectCode + ":" + item.TopicName
		topicID, ok := ids.topicIDs[topicKey]
		if !ok {
			return fmt.Errorf("topic %s not found for subject %s", item.TopicName, item.SubjectCode)
		}
		_, err := db.ExecContext(ctx,
			`INSERT INTO sub_topics (topic_id, name, sort_order)
			 VALUES ($1, $2, $3)
			 ON CONFLICT (topic_id, name) DO UPDATE SET sort_order = EXCLUDED.sort_order`,
			topicID, item.Name, item.SortOrder,
		)
		if err != nil {
			return fmt.Errorf("insert sub-topic %s: %w", item.Name, err)
		}
		log.Info(ctx, "seeded sub-topic", "subject", item.SubjectCode, "topic", item.TopicName, "name", item.Name)
	}
	return nil
}

func findEducationLevelKey(eduLevelIDs map[string]string, levelName string) string {
	for key := range eduLevelIDs {
		for i := len(key) - 1; i >= 0; i-- {
			if key[i] == ':' {
				if key[i+1:] == levelName {
					return key
				}
				break
			}
		}
	}
	return ""
}

func findSystemIDForLevel(levelKey string, eduSystemIDs map[string]string) string {
	for i := len(levelKey) - 1; i >= 0; i-- {
		if levelKey[i] == ':' {
			systemName := levelKey[:i]
			return eduSystemIDs[systemName]
		}
	}
	return ""
}
