BEGIN;

DROP INDEX idx_audit_logs_school_created_at;
ALTER TABLE audit_logs DROP COLUMN school_id;

COMMIT;
