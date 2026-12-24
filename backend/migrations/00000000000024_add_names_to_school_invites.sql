-- +goose Up

-- Store the invitee's name details on the invite so they can be applied to
-- the users table when the invite is accepted.
ALTER TABLE school_invites
    ADD COLUMN first_name TEXT,
    ADD COLUMN last_name TEXT;

-- +goose Down

ALTER TABLE school_invites
    DROP COLUMN last_name,
    DROP COLUMN first_name;
