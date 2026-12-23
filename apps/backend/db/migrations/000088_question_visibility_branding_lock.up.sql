BEGIN;

ALTER TABLE schools ADD COLUMN question_bank_tenant_only BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE schools ADD COLUMN branding_locked BOOLEAN NOT NULL DEFAULT FALSE;

ALTER TABLE packages ADD COLUMN visibility VARCHAR(16) NOT NULL DEFAULT 'platform'
    CHECK (visibility IN ('platform', 'tenant'));
ALTER TABLE packages ADD COLUMN tenant_school_id UUID REFERENCES schools(id) ON UPDATE CASCADE ON DELETE SET NULL;

CREATE INDEX packages_tenant_visibility_idx ON packages (tenant_school_id) WHERE visibility = 'tenant';

COMMIT;
