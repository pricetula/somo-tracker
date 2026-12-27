-- name: ListAssessmentTypes :many
SELECT id, name, created_at, updated_at
FROM assessment_types
ORDER BY name;

-- name: GetAssessmentTypeByID :one
SELECT id, name, created_at, updated_at
FROM assessment_types
WHERE id = $1;

-- name: ListAssessments :many
SELECT a.id, a.school_id, a.class_id, a.subject_id, a.assessment_type_id,
       a.academic_term_id, a.title, a.max_score, a.date_assessed,
       a.created_by_teacher_id, a.created_at, a.updated_at
FROM assessments a
WHERE a.school_id = $1
  AND ($2::uuid IS NULL OR a.class_id = $2)
  AND ($3::uuid IS NULL OR a.subject_id = $3)
  AND ($4::uuid IS NULL OR a.assessment_type_id = $4)
  AND ($5::uuid IS NULL OR a.academic_term_id = $5)
ORDER BY a.date_assessed DESC, a.created_at DESC
LIMIT $6 OFFSET $7;

-- name: GetAssessmentByID :one
SELECT a.id, a.school_id, a.class_id, a.subject_id, a.assessment_type_id,
       a.academic_term_id, a.title, a.max_score, a.date_assessed,
       a.created_by_teacher_id, a.created_at, a.updated_at
FROM assessments a
WHERE a.id = $1 AND a.school_id = $2;

-- name: CreateAssessment :one
INSERT INTO assessments (school_id, class_id, subject_id, assessment_type_id,
                         academic_term_id, title, max_score, date_assessed,
                         created_by_teacher_id)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING id, school_id, class_id, subject_id, assessment_type_id,
          academic_term_id, title, max_score, date_assessed,
          created_by_teacher_id, created_at, updated_at;

-- name: UpdateAssessment :exec
UPDATE assessments
SET title = $2,
    max_score = $3,
    date_assessed = $4,
    updated_at = NOW()
WHERE id = $1 AND school_id = $5;

-- name: DeleteAssessment :exec
DELETE FROM assessments
WHERE id = $1 AND school_id = $2;

-- name: HasAssessmentResults :one
SELECT EXISTS (
    SELECT 1 FROM assessment_results ar
    WHERE ar.assessment_id = $1 AND ar.school_id = $2
);

-- name: ListAssessmentResults :many
SELECT ar.id, ar.school_id, ar.assessment_id, ar.student_id, ar.score,
       ar.grade, ar.entered_by_teacher_id, ar.entered_at, ar.updated_at
FROM assessment_results ar
WHERE ar.school_id = $1
  AND ($2::uuid IS NULL OR ar.assessment_id = $2)
  AND ($3::uuid IS NULL OR ar.student_id = $3)
ORDER BY ar.entered_at DESC
LIMIT $4 OFFSET $5;

-- name: GetAssessmentResultByID :one
SELECT ar.id, ar.school_id, ar.assessment_id, ar.student_id, ar.score,
       ar.grade, ar.entered_by_teacher_id, ar.entered_at, ar.updated_at
FROM assessment_results ar
WHERE ar.id = $1 AND ar.school_id = $2;

-- name: UpsertAssessmentResult :one
INSERT INTO assessment_results (school_id, assessment_id, student_id, score,
                                grade, entered_by_teacher_id)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (assessment_id, student_id) DO UPDATE SET
    score = EXCLUDED.score,
    grade = EXCLUDED.grade,
    entered_by_teacher_id = EXCLUDED.entered_by_teacher_id,
    updated_at = NOW()
RETURNING id, school_id, assessment_id, student_id, score, grade,
          entered_by_teacher_id, entered_at, updated_at;

-- name: GetActiveGradingScale :one
SELECT sgs.id, sgs.school_id, sgs.education_system_id, sgs.name,
       sgs.is_default, sgs.is_active, sgs.created_at, sgs.updated_at
FROM school_grading_scales sgs
WHERE sgs.school_id = $1 AND sgs.is_active = TRUE
ORDER BY sgs.is_default DESC, sgs.created_at DESC
LIMIT 1;

-- name: GetGradingBands :many
SELECT sgb.id, sgb.school_grading_scale_id, sgb.grade, sgb.scale_type,
       sgb.rubric_level, sgb.min_score, sgb.max_score, sgb.sort_order,
       sgb.created_at, sgb.updated_at
FROM school_grading_bands sgb
JOIN school_grading_scales sgs ON sgb.school_grading_scale_id = sgs.id
WHERE sgs.school_id = $1 AND sgs.is_active = TRUE
ORDER BY sgb.sort_order;

-- name: CheckTeacherQualified :one
SELECT EXISTS (
    SELECT 1 FROM teacher_qualifications tq
    JOIN school_subjects ss ON tq.subject_id = ss.id
    JOIN classes c ON ss.education_level_id = c.grade_year_id
    WHERE tq.teacher_id = $1
      AND tq.subject_id = $2
      AND c.id = $3
);

-- name: GetUserSchoolByID :one
SELECT us.id, us.organization_id, us.user_id, us.school_id, us.role, us.status,
       us.created_at, us.revoked_at
FROM user_schools us
WHERE us.user_id = $1 AND us.school_id = $2 AND us.status = 'ACTIVE' AND us.revoked_at IS NULL;
