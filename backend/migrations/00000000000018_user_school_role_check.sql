-- +goose Up

-- Constrain user_schools.role to the valid role set so invalid values
-- cannot be inserted directly in the database (defense in depth alongside
-- the Go-side validation in internal/platform/rbac).
ALTER TABLE user_schools
    ADD CONSTRAINT chk_user_schools_role
    CHECK (role IN ('viewer', 'teacher', 'admin', 'owner'));

-- +goose Down

ALTER TABLE user_schools
    DROP CONSTRAINT IF EXISTS chk_user_schools_role;
