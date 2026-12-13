-- +goose Up

-- Account recovery audit log: immutable record of account recovery events.
-- Does NOT store the new email address (PII protection per ADR-0026).
CREATE TABLE account_recovery_audit_log (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    admin_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    action TEXT NOT NULL CHECK (action IN ('email_change', 'session_revoke')),
    reason TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_account_recovery_audit_log_user_id ON account_recovery_audit_log (user_id);
CREATE INDEX idx_account_recovery_audit_log_admin_id ON account_recovery_audit_log (admin_id);
CREATE INDEX idx_account_recovery_audit_log_created_at ON account_recovery_audit_log (created_at);

-- +goose Down

DROP INDEX IF EXISTS idx_account_recovery_audit_log_created_at;
DROP INDEX IF EXISTS idx_account_recovery_audit_log_admin_id;
DROP INDEX IF EXISTS idx_account_recovery_audit_log_user_id;

DROP TABLE IF EXISTS account_recovery_audit_log;
