-- +goose Up

CREATE TYPE invite_status AS ENUM ('pending', 'accepted', 'rescinded', 'expired');

CREATE TABLE school_invites (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    school_id UUID NOT NULL REFERENCES schools(id) ON DELETE CASCADE,
    email TEXT NOT NULL,
    invited_by UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role TEXT NOT NULL,
    token TEXT NOT NULL UNIQUE,
    status invite_status NOT NULL DEFAULT 'pending',
    expires_at TIMESTAMPTZ NOT NULL,
    accepted_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_school_invites_school ON school_invites (school_id);
CREATE INDEX idx_school_invites_email ON school_invites (email);
CREATE INDEX idx_school_invites_token ON school_invites (token);
CREATE INDEX idx_school_invites_status ON school_invites (status);

-- Prevent duplicate pending invites for the same email+school.
CREATE UNIQUE INDEX idx_school_invites_unique_pending
    ON school_invites (email, school_id)
    WHERE status = 'pending';

-- +goose Down

DROP INDEX IF EXISTS idx_school_invites_unique_pending;
DROP INDEX IF EXISTS idx_school_invites_status;
DROP INDEX IF EXISTS idx_school_invites_token;
DROP INDEX IF EXISTS idx_school_invites_email;
DROP INDEX IF EXISTS idx_school_invites_school;

DROP TABLE IF EXISTS school_invites;
DROP TYPE IF EXISTS invite_status;
