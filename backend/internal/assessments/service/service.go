package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/google/uuid"
	"somotracker/internal/platform/apperr"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/logger"
	"somotracker/internal/assessments/store"
	storegen "somotracker/internal/assessments/store/gen"
)

// Service handles assessment and grading business logic.
type Service struct {
	store store.StoreInterface
	cfg   *config.Config
	log   *logger.Logger
}

// New creates an assessments service.
func New(s store.StoreInterface, cfg *config.Config, log *logger.Logger) *Service {
	return &Service{
		store: s,
		cfg:   cfg,
		log:   log,
	}
}

// AssessmentResponse represents an assessment in the API response.
type AssessmentResponse struct {
	ID                 string    `json:"id"`
	SchoolID           string    `json:"school_id"`
	ClassID            string    `json:"class_id"`
	SubjectID          string    `json:"subject_id"`
	AssessmentTypeID   string    `json:"assessment_type_id"`
	AcademicTermID     string    `json:"academic_term_id"`
	Title              string    `json:"title"`
	MaxScore           string    `json:"max_score"`
	DateAssessed       string    `json:"date_assessed"`
	CreatedByTeacherID string    `json:"created_by_teacher_id"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

// AssessmentListResponse is the response for listing assessments.
type AssessmentListResponse struct {
	Assessments []AssessmentResponse `json:"assessments"`
	Limit       int32                `json:"limit"`
	Offset      int32                `json:"offset"`
}

// AssessmentResultResponse represents an assessment result.
type AssessmentResultResponse struct {
	ID                 string    `json:"id"`
	SchoolID           string    `json:"school_id"`
	AssessmentID       string    `json:"assessment_id"`
	StudentID          string    `json:"student_id"`
	Score              string    `json:"score"`
	Grade              *string   `json:"grade,omitempty"`
	EnteredByTeacherID string    `json:"entered_by_teacher_id"`
	EnteredAt          time.Time `json:"entered_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

// AssessmentResultListResponse is the response for listing results.
type AssessmentResultListResponse struct {
	Results []AssessmentResultResponse `json:"results"`
	Limit   int32                      `json:"limit"`
	Offset  int32                      `json:"offset"`
}

// CreateAssessmentRequest is the request body for POST /api/v1/assessments.
type CreateAssessmentRequest struct {
	ClassID          string `json:"class_id" validate:"required,uuid"`
	SubjectID        string `json:"subject_id" validate:"required,uuid"`
	AssessmentTypeID string `json:"assessment_type_id" validate:"required,uuid"`
	AcademicTermID   string `json:"academic_term_id" validate:"required,uuid"`
	Title            string `json:"title" validate:"required,min=1,max=255"`
	MaxScore         string `json:"max_score" validate:"required"`
	DateAssessed     string `json:"date_assessed" validate:"required,datetime=2006-01-02"`
}

// UpdateAssessmentRequest is the request body for PATCH /api/v1/assessments/:id.
type UpdateAssessmentRequest struct {
	Title       *string `json:"title,omitempty" validate:"omitempty,min=1,max=255"`
	MaxScore    *string `json:"max_score,omitempty"`
	DateAssessed *string `json:"date_assessed,omitempty" validate:"omitempty,datetime=2006-01-02"`
}

// EnterResultRequest is the request body for POST /api/v1/assessment-results.
type EnterResultRequest struct {
	AssessmentID string `json:"assessment_id" validate:"required,uuid"`
	StudentID    string `json:"student_id" validate:"required,uuid"`
	Score        string `json:"score" validate:"required"`
}

// toAssessmentResponse converts a gen Assessment to an API response.
func toAssessmentResponse(a storegen.Assessment) AssessmentResponse {
	return AssessmentResponse{
		ID:                 a.ID.String(),
		SchoolID:           a.SchoolID.String(),
		ClassID:            a.ClassID.String(),
		SubjectID:          a.SubjectID.String(),
		AssessmentTypeID:   a.AssessmentTypeID.String(),
		AcademicTermID:     a.AcademicTermID.String(),
		Title:              a.Title,
		MaxScore:           a.MaxScore,
		DateAssessed:       a.DateAssessed.Format("2006-01-02"),
		CreatedByTeacherID: a.CreatedByTeacherID.String(),
		CreatedAt:          a.CreatedAt,
		UpdatedAt:          a.UpdatedAt,
	}
}

// toAssessmentResultResponse converts a gen AssessmentResult to an API response.
func toAssessmentResultResponse(r storegen.AssessmentResult) AssessmentResultResponse {
	var grade *string
	if r.Grade.Valid {
		grade = &r.Grade.String
	}
	return AssessmentResultResponse{
		ID:                 r.ID.String(),
		SchoolID:           r.SchoolID.String(),
		AssessmentID:       r.AssessmentID.String(),
		StudentID:          r.StudentID.String(),
		Score:              r.Score,
		Grade:              grade,
		EnteredByTeacherID: r.EnteredByTeacherID.String(),
		EnteredAt:          r.EnteredAt,
		UpdatedAt:          r.UpdatedAt,
	}
}

// CreateAssessment creates a new assessment for a class, subject, and term.
// The teacher must be qualified for the subject at the class's level.
func (s *Service) CreateAssessment(ctx context.Context, schoolID, classID, subjectID, assessmentTypeID, academicTermID, createdByTeacherID uuid.UUID, title, maxScoreStr, dateAssessedStr string) (*AssessmentResponse, error) {
	// Validate max_score is a positive decimal.
	maxScore, err := strconv.ParseFloat(maxScoreStr, 64)
	if err != nil || maxScore <= 0 {
		return nil, apperr.New(apperr.INVALID_REQUEST, "max_score must be a positive number")
	}

	// Parse date_assessed.
	assessedDate, err := time.Parse("2006-01-02", dateAssessedStr)
	if err != nil {
		return nil, apperr.New(apperr.INVALID_REQUEST, "date_assessed must be a valid date in YYYY-MM-DD format")
	}

	// Teacher qualification check: the creating teacher must be qualified for
	// the subject at the class's level.
	qualified, err := s.store.CheckTeacherQualified(ctx, createdByTeacherID, subjectID, classID)
	if err != nil {
		s.log.Error(ctx, err, "teacher qualification check failed",
			"teacher_id", createdByTeacherID, "subject_id", subjectID, "class_id", classID)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to validate teacher qualification")
	}
	if !qualified {
		return nil, apperr.New(apperr.FORBIDDEN, "teacher is not qualified to teach this subject at this class level")
	}

	row, err := s.store.CreateAssessment(ctx, schoolID, classID, subjectID, assessmentTypeID, academicTermID, createdByTeacherID, title, maxScoreStr, assessedDate)
	if err != nil {
		s.log.Error(ctx, err, "create assessment failed",
			"school_id", schoolID, "class_id", classID, "subject_id", subjectID)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to create assessment")
	}

	resp := toAssessmentResponse(*row)
	return &resp, nil
}

// ListAssessments returns a page of assessments for a school with optional filters.
// Role-based filtering is applied by the caller (handler) before invoking this method.
// For teachers, only assessments they created or for classes they teach are visible.
func (s *Service) ListAssessments(ctx context.Context, schoolID uuid.UUID, classID, subjectID, assessmentTypeID, academicTermID *uuid.UUID, limit, offset int32) (*AssessmentListResponse, error) {
	rows, err := s.store.ListAssessments(ctx, schoolID, classID, subjectID, assessmentTypeID, academicTermID, limit, offset)
	if err != nil {
		s.log.Error(ctx, err, "list assessments failed", "school_id", schoolID)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to list assessments")
	}

	assessments := make([]AssessmentResponse, 0, len(rows))
	for _, row := range rows {
		assessments = append(assessments, toAssessmentResponse(row))
	}

	return &AssessmentListResponse{
		Assessments: assessments,
		Limit:       limit,
		Offset:      offset,
	}, nil
}

// GetAssessment returns a single assessment by ID within a school.
func (s *Service) GetAssessment(ctx context.Context, id, schoolID uuid.UUID) (*AssessmentResponse, error) {
	row, err := s.store.GetAssessmentByID(ctx, id, schoolID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperr.New(apperr.NOT_FOUND, "assessment not found")
		}
		s.log.Error(ctx, err, "get assessment failed", "assessment_id", id, "school_id", schoolID)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to get assessment")
	}

	resp := toAssessmentResponse(*row)
	return &resp, nil
}

// UpdateAssessment updates an assessment. Cannot update title or max_score
// after results have been entered (to preserve score integrity).
// Only the creating teacher can update.
func (s *Service) UpdateAssessment(ctx context.Context, id, schoolID, teacherID uuid.UUID, title *string, maxScore *string, dateAssessed *string) (*AssessmentResponse, error) {
	// Verify the assessment exists and belongs to the school.
	existing, err := s.store.GetAssessmentByID(ctx, id, schoolID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperr.New(apperr.NOT_FOUND, "assessment not found")
		}
		s.log.Error(ctx, err, "get assessment for update failed", "assessment_id", id, "school_id", schoolID)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to validate assessment")
	}

	if existing.CreatedByTeacherID != teacherID {
		return nil, apperr.New(apperr.FORBIDDEN, "only the creating teacher can update this assessment")
	}

	// Check if results have been entered — if so, title and max_score are immutable.
	hasResults, err := s.store.HasAssessmentResults(ctx, id, schoolID)
	if err != nil {
		s.log.Error(ctx, err, "check assessment results failed", "assessment_id", id)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to check assessment results")
	}
	if hasResults {
		if title != nil && *title != existing.Title {
			return nil, apperr.New(apperr.INVALID_REQUEST, "cannot change title after results have been entered")
		}
		if maxScore != nil && *maxScore != existing.MaxScore {
			return nil, apperr.New(apperr.INVALID_REQUEST, "cannot change max_score after results have been entered")
		}
	}

	// Validate max_score if provided.
	if maxScore != nil {
		if _, err := strconv.ParseFloat(*maxScore, 64); err != nil {
			return nil, apperr.New(apperr.INVALID_REQUEST, "max_score must be a valid number")
		}
	}

	// Resolve date_assessed: use provided value or existing.
	var assessedDate time.Time
	if dateAssessed != nil {
		assessedDate, err = time.Parse("2006-01-02", *dateAssessed)
		if err != nil {
			return nil, apperr.New(apperr.INVALID_REQUEST, "date_assessed must be a valid date in YYYY-MM-DD format")
		}
	} else {
		assessedDate = existing.DateAssessed
	}

	updatedTitle := existing.Title
	if title != nil {
		updatedTitle = *title
	}
	updatedMaxScore := existing.MaxScore
	if maxScore != nil {
		updatedMaxScore = *maxScore
	}

	if err := s.store.UpdateAssessment(ctx, id, schoolID, updatedTitle, updatedMaxScore, assessedDate); err != nil {
		s.log.Error(ctx, err, "update assessment failed", "assessment_id", id)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to update assessment")
	}

	// Return the updated assessment.
	return s.GetAssessment(ctx, id, schoolID)
}

// EnterResult enters or updates an assessment result for a student.
// The score must be >= 0 and <= assessment.max_score. The grade is derived
// from the school's active grading scale bands.
func (s *Service) EnterResult(ctx context.Context, schoolID, assessmentID, studentID, enteredByTeacherID uuid.UUID, scoreStr string) (*AssessmentResultResponse, error) {
	// Verify the assessment exists and belongs to the school.
	assessment, err := s.store.GetAssessmentByID(ctx, assessmentID, schoolID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperr.New(apperr.NOT_FOUND, "assessment not found")
		}
		s.log.Error(ctx, err, "get assessment for result failed", "assessment_id", assessmentID)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to validate assessment")
	}

	// Validate score: must be >= 0 and <= max_score.
	score, err := strconv.ParseFloat(scoreStr, 64)
	if err != nil {
		return nil, apperr.New(apperr.INVALID_REQUEST, "score must be a valid number")
	}
	if score < 0 {
		return nil, apperr.New(apperr.INVALID_REQUEST, "score must be >= 0")
	}

	maxScoreVal, err := strconv.ParseFloat(assessment.MaxScore, 64)
	if err != nil {
		return nil, apperr.New(apperr.INTERNAL_ERROR, "invalid assessment max_score")
	}
	if score > maxScoreVal {
		return nil, apperr.New(apperr.INVALID_REQUEST, fmt.Sprintf("score %.2f exceeds max_score %.2f", score, maxScoreVal))
	}

	// Derive grade from the school's active grading scale bands.
	grade := s.deriveGrade(ctx, score, maxScoreVal, schoolID)

	row, err := s.store.UpsertAssessmentResult(ctx, schoolID, assessmentID, studentID, enteredByTeacherID, scoreStr, grade)
	if err != nil {
		s.log.Error(ctx, err, "enter assessment result failed",
			"assessment_id", assessmentID, "student_id", studentID)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to enter assessment result")
	}

	resp := toAssessmentResultResponse(*row)
	return &resp, nil
}

// DeleteAssessment deletes an assessment if no results have been entered.
func (s *Service) DeleteAssessment(ctx context.Context, id, schoolID, teacherID uuid.UUID) error {
	// Verify the assessment exists and belongs to the school.
	existing, err := s.store.GetAssessmentByID(ctx, id, schoolID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return apperr.New(apperr.NOT_FOUND, "assessment not found")
		}
		s.log.Error(ctx, err, "get assessment for delete failed", "assessment_id", id, "school_id", schoolID)
		return apperr.New(apperr.INTERNAL_ERROR, "failed to validate assessment")
	}

	if existing.CreatedByTeacherID != teacherID {
		return apperr.New(apperr.FORBIDDEN, "only the creating teacher can delete this assessment")
	}

	// Check if results have been entered — if so, the assessment cannot be deleted.
	hasResults, err := s.store.HasAssessmentResults(ctx, id, schoolID)
	if err != nil {
		s.log.Error(ctx, err, "check assessment results failed", "assessment_id", id)
		return apperr.New(apperr.INTERNAL_ERROR, "failed to check assessment results")
	}
	if hasResults {
		return apperr.New(apperr.INVALID_REQUEST, "cannot delete an assessment that has results entered")
	}

	if err := s.store.DeleteAssessment(ctx, id, schoolID); err != nil {
		s.log.Error(ctx, err, "delete assessment failed", "assessment_id", id)
		return apperr.New(apperr.INTERNAL_ERROR, "failed to delete assessment")
	}

	return nil
}

// ListAssessmentResults returns a page of assessment results for a school with optional filters.
func (s *Service) ListAssessmentResults(ctx context.Context, schoolID uuid.UUID, assessmentID, studentID *uuid.UUID, limit, offset int32) (*AssessmentResultListResponse, error) {
	rows, err := s.store.ListAssessmentResults(ctx, schoolID, assessmentID, studentID, limit, offset)
	if err != nil {
		s.log.Error(ctx, err, "list assessment results failed", "school_id", schoolID)
		return nil, apperr.New(apperr.INTERNAL_ERROR, "failed to list assessment results")
	}

	results := make([]AssessmentResultResponse, 0, len(rows))
	for _, row := range rows {
		results = append(results, toAssessmentResultResponse(row))
	}

	return &AssessmentResultListResponse{
		Results: results,
		Limit:   limit,
		Offset:  offset,
	}, nil
}

// deriveGrade computes the grade for a score based on the school's active
// grading scale bands. The score is expressed as a percentage of max_score.
// Returns a NullString with Valid=false if no matching band is found.
func (s *Service) deriveGrade(ctx context.Context, score, maxScore float64, schoolID uuid.UUID) sql.NullString {
	if maxScore == 0 {
		return sql.NullString{}
	}

	percentage := (score / maxScore) * 100

	// Get the school's active grading scale bands.
	bands, err := s.store.GetGradingBands(ctx, schoolID)
	if err != nil {
		s.log.Error(ctx, err, "get grading bands failed", "school_id", schoolID)
		return sql.NullString{}
	}

	for _, band := range bands {
		minScore, err1 := strconv.ParseFloat(band.MinScore, 64)
		maxScoreBand, err2 := strconv.ParseFloat(band.MaxScore, 64)
		if err1 != nil || err2 != nil {
			continue
		}
		if percentage >= minScore && percentage <= maxScoreBand {
			return sql.NullString{String: band.Grade, Valid: true}
		}
	}

	return sql.NullString{}
}
