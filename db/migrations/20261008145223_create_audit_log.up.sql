-- Migration: create_audit_log (UP)
-- Created at: 20261008145223

-- Create audit_log table (FR-38, FR-39, ISSUE-3)
CREATE TABLE IF NOT EXISTS audit_log (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    shop_id UUID NOT NULL REFERENCES shops(id),
    record VARCHAR(100) NOT NULL,
    record_id UUID NOT NULL,
    actor TEXT NOT NULL,
    action VARCHAR(50) NOT NULL,
    before JSONB,
    after JSONB,
    source VARCHAR(255),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Index for querying audit entries by tenant and record
CREATE INDEX IF NOT EXISTS idx_audit_log_tenant_record ON audit_log (shop_id, record, record_id);
CREATE INDEX IF NOT EXISTS idx_audit_log_created_at ON audit_log (shop_id, created_at DESC);

-- Enable Row Level Security (RLS) for tenant isolation
ALTER TABLE audit_log ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON audit_log;
CREATE POLICY tenant_isolation ON audit_log
    FOR ALL USING (shop_id = NULLIF(current_setting('app.current_shop_id', true), '')::uuid);

-- Append-only enforcement:
-- 1. Database-level privilege revokes
REVOKE UPDATE, DELETE, TRUNCATE ON audit_log FROM PUBLIC;

-- Ensure app_user role exists and grant standard access while revoking UPDATE/DELETE
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'app_user') THEN
        CREATE ROLE app_user WITH LOGIN PASSWORD 'app_password';
    END IF;
END
$$;

GRANT USAGE ON SCHEMA public TO app_user;
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO app_user;
REVOKE UPDATE, DELETE, TRUNCATE ON audit_log FROM app_user;

-- 2. Database trigger enforcement:
-- Guarantees that ANY connection (even superuser/table owner) fails with SQLSTATE 42501 (insufficient_privilege)
-- if an UPDATE, DELETE, or TRUNCATE is attempted on audit_log
CREATE OR REPLACE FUNCTION enforce_audit_log_append_only()
RETURNS TRIGGER AS $$
BEGIN
    RAISE EXCEPTION 'permission denied for table audit_log: audit_log is append-only'
        USING ERRCODE = 'insufficient_privilege';
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS audit_log_prevent_update_delete ON audit_log;
CREATE TRIGGER audit_log_prevent_update_delete
BEFORE UPDATE OR DELETE ON audit_log
FOR EACH ROW
EXECUTE FUNCTION enforce_audit_log_append_only();

DROP TRIGGER IF EXISTS audit_log_prevent_truncate ON audit_log;
CREATE TRIGGER audit_log_prevent_truncate
BEFORE TRUNCATE ON audit_log
FOR EACH STATEMENT
EXECUTE FUNCTION enforce_audit_log_append_only();
