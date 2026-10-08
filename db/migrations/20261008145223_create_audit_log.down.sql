-- Migration: create_audit_log (DOWN)
-- Created at: 20261008145223

DROP TRIGGER IF EXISTS audit_log_prevent_truncate ON audit_log;
DROP TRIGGER IF EXISTS audit_log_prevent_update_delete ON audit_log;
DROP FUNCTION IF EXISTS enforce_audit_log_append_only();
DROP POLICY IF EXISTS tenant_isolation ON audit_log;
DROP TABLE IF EXISTS audit_log CASCADE;
