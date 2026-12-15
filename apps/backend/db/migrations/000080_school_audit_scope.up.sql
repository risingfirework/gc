BEGIN;

ALTER TABLE audit_logs
    ADD COLUMN school_id UUID REFERENCES schools(id) ON UPDATE CASCADE ON DELETE RESTRICT;

CREATE INDEX idx_audit_logs_school_created_at
    ON audit_logs (school_id, created_at DESC)
    WHERE school_id IS NOT NULL;

COMMIT;
