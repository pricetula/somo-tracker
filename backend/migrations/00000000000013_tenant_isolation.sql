-- +goose Up

-- Ensure guardians can be referenced by composite (id, school_id) FK.
ALTER TABLE guardians
    ADD CONSTRAINT uq_guardians_id_school UNIQUE (id, school_id);

-- Ensure teachers can be referenced by composite (id, school_id) FK.
ALTER TABLE teachers
    ADD CONSTRAINT uq_teachers_id_school UNIQUE (id, school_id);

-- Ensure school_subjects can be referenced by composite (id, school_id) FK.
ALTER TABLE school_subjects
    ADD CONSTRAINT uq_school_subjects_id_school UNIQUE (id, school_id);

-- Sessions: constrain organization_id + active_school_id so a session's
-- school must belong to the session's organization.
ALTER TABLE sessions
    ADD CONSTRAINT fk_sessions_user_org
    FOREIGN KEY (user_id, organization_id)
    REFERENCES users (id, organization_id);

ALTER TABLE sessions
    ADD CONSTRAINT fk_sessions_school_org
    FOREIGN KEY (organization_id, active_school_id)
    REFERENCES schools (organization_id, id);

-- Student guardians: add school scope and enforce same-school relationship.
ALTER TABLE student_guardians
    ADD COLUMN school_id UUID NOT NULL REFERENCES schools(id) ON DELETE CASCADE;

ALTER TABLE student_guardians
    ADD CONSTRAINT fk_student_guardians_student_school
    FOREIGN KEY (student_id, school_id)
    REFERENCES students (id, school_id);

ALTER TABLE student_guardians
    ADD CONSTRAINT fk_student_guardians_guardian_school
    FOREIGN KEY (guardian_id, school_id)
    REFERENCES guardians (id, school_id);

ALTER TABLE student_guardians
    DROP CONSTRAINT student_guardians_student_id_guardian_id_key,
    ADD CONSTRAINT uq_student_guardians_student_guardian_school
    UNIQUE (student_id, guardian_id, school_id);

CREATE INDEX idx_student_guardians_school ON student_guardians (school_id);

-- Consent records: add school scope and enforce same-school relationship.
ALTER TABLE consent_records
    ADD COLUMN school_id UUID NOT NULL REFERENCES schools(id) ON DELETE CASCADE;

ALTER TABLE consent_records
    ADD CONSTRAINT fk_consent_records_student_school
    FOREIGN KEY (student_id, school_id)
    REFERENCES students (id, school_id);

ALTER TABLE consent_records
    ADD CONSTRAINT fk_consent_records_guardian_school
    FOREIGN KEY (guardian_id, school_id)
    REFERENCES guardians (id, school_id);

CREATE INDEX idx_consent_records_school ON consent_records (school_id);

-- Teacher qualifications: add school scope and enforce same-school relationship.
ALTER TABLE teacher_qualifications
    ADD COLUMN school_id UUID NOT NULL REFERENCES schools(id) ON DELETE CASCADE;

ALTER TABLE teacher_qualifications
    ADD CONSTRAINT fk_teacher_qualifications_teacher_school
    FOREIGN KEY (teacher_id, school_id)
    REFERENCES teachers (id, school_id);

ALTER TABLE teacher_qualifications
    ADD CONSTRAINT fk_teacher_qualifications_subject_school
    FOREIGN KEY (subject_id, school_id)
    REFERENCES school_subjects (id, school_id);

CREATE INDEX idx_teacher_qualifications_school ON teacher_qualifications (school_id);

-- Assessments: enforce that subject belongs to the same school.
ALTER TABLE assessments
    ADD CONSTRAINT fk_assessments_subject_school
    FOREIGN KEY (subject_id, school_id)
    REFERENCES school_subjects (id, school_id);

-- +goose Down

ALTER TABLE assessments
    DROP CONSTRAINT IF EXISTS fk_assessments_subject_school;

ALTER TABLE teacher_qualifications
    DROP CONSTRAINT IF EXISTS fk_teacher_qualifications_subject_school;
ALTER TABLE teacher_qualifications
    DROP CONSTRAINT IF EXISTS fk_teacher_qualifications_teacher_school;
DROP INDEX IF EXISTS idx_teacher_qualifications_school;
ALTER TABLE teacher_qualifications
    DROP COLUMN school_id;

ALTER TABLE consent_records
    DROP CONSTRAINT IF EXISTS fk_consent_records_guardian_school;
ALTER TABLE consent_records
    DROP CONSTRAINT IF EXISTS fk_consent_records_student_school;
DROP INDEX IF EXISTS idx_consent_records_school;
ALTER TABLE consent_records
    DROP COLUMN school_id;

ALTER TABLE student_guardians
    DROP CONSTRAINT IF EXISTS uq_student_guardians_student_guardian_school;
ALTER TABLE student_guardians
    ADD CONSTRAINT student_guardians_student_id_guardian_id_key
    UNIQUE (student_id, guardian_id);
ALTER TABLE student_guardians
    DROP CONSTRAINT IF EXISTS fk_student_guardians_guardian_school;
ALTER TABLE student_guardians
    DROP CONSTRAINT IF EXISTS fk_student_guardians_student_school;
DROP INDEX IF EXISTS idx_student_guardians_school;
ALTER TABLE student_guardians
    DROP COLUMN school_id;

ALTER TABLE sessions
    DROP CONSTRAINT IF EXISTS fk_sessions_school_org;
ALTER TABLE sessions
    DROP CONSTRAINT IF EXISTS fk_sessions_user_org;

ALTER TABLE teachers
    DROP CONSTRAINT IF EXISTS uq_teachers_id_school;
ALTER TABLE guardians
    DROP CONSTRAINT IF EXISTS uq_guardians_id_school;
ALTER TABLE school_subjects
    DROP CONSTRAINT IF EXISTS uq_school_subjects_id_school;
