-- +goose Up

-- School seeding outbox: tracks asynchronous per-school seeding jobs.
-- Created when a school is created with an education_system_id.
-- Processed by the SchoolSeeder worker asynchronously.
CREATE TABLE school_seeding_outbox (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    school_id UUID NOT NULL REFERENCES schools(id) ON DELETE CASCADE,
    education_system_id UUID,
    status TEXT NOT NULL DEFAULT 'pending', -- pending, sent, failed
    attempts INT NOT NULL DEFAULT 0,
    next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_school_seeding_outbox_pending
    ON school_seeding_outbox (next_attempt_at) WHERE status = 'pending';

CREATE INDEX idx_school_seeding_outbox_school
    ON school_seeding_outbox (school_id);

-- +goose Down

DROP TABLE IF EXISTS school_seeding_outbox;
