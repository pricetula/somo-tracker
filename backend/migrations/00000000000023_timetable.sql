-- +goose Up

-- Periods: defines the periods in a school day (e.g., Period 1: 08:00-08:45)
CREATE TABLE periods (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    school_id UUID NOT NULL REFERENCES schools(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    start_time TIME NOT NULL,
    end_time TIME NOT NULL,
    sort_order INT NOT NULL DEFAULT 0,
    is_break BOOL NOT NULL DEFAULT FALSE,
    is_active BOOL NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (school_id, name),
    UNIQUE (id, school_id)
);

CREATE INDEX idx_periods_school ON periods (school_id);

-- Rooms: physical classrooms or venues
CREATE TABLE rooms (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    school_id UUID NOT NULL REFERENCES schools(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    capacity INT,
    room_type TEXT,
    is_active BOOL NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (school_id, name),
    UNIQUE (id, school_id)
);

CREATE INDEX idx_rooms_school ON rooms (school_id);

-- Timetable entries: the core scheduling entity
CREATE TABLE timetable_entries (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    school_id UUID NOT NULL REFERENCES schools(id) ON DELETE CASCADE,
    academic_term_id UUID NOT NULL REFERENCES academic_terms(id) ON DELETE CASCADE,
    class_id UUID NOT NULL REFERENCES classes(id) ON DELETE CASCADE,
    subject_id UUID NOT NULL REFERENCES school_subjects(id) ON DELETE CASCADE,
    teacher_id UUID NOT NULL REFERENCES teachers(id) ON DELETE CASCADE,
    period_id UUID NOT NULL REFERENCES periods(id) ON DELETE CASCADE,
    room_id UUID NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
    day_of_week INT NOT NULL CHECK (day_of_week BETWEEN 1 AND 7),
    is_active BOOL NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    -- A class cannot have two entries in the same period on the same day
    UNIQUE (school_id, academic_term_id, class_id, period_id, day_of_week),
    -- A teacher cannot be scheduled in two places at once
    UNIQUE (school_id, academic_term_id, teacher_id, period_id, day_of_week),
    -- A room cannot host two classes at once
    UNIQUE (school_id, academic_term_id, room_id, period_id, day_of_week),
    -- Composite FKs ensuring same-school tenancy
    FOREIGN KEY (class_id, school_id) REFERENCES classes(id, school_id),
    FOREIGN KEY (subject_id, school_id) REFERENCES school_subjects(id, school_id),
    FOREIGN KEY (teacher_id, school_id) REFERENCES teachers(id, school_id),
    FOREIGN KEY (period_id, school_id) REFERENCES periods(id, school_id),
    FOREIGN KEY (room_id, school_id) REFERENCES rooms(id, school_id)
);

CREATE INDEX idx_timetable_entries_class_day ON timetable_entries (class_id, day_of_week);
CREATE INDEX idx_timetable_entries_teacher_day ON timetable_entries (teacher_id, day_of_week);
CREATE INDEX idx_timetable_entries_term ON timetable_entries (academic_term_id, school_id);
CREATE INDEX idx_timetable_entries_school ON timetable_entries (school_id);

-- +goose Down

DROP TABLE IF EXISTS timetable_entries;
DROP TABLE IF EXISTS rooms;
DROP TABLE IF EXISTS periods;
