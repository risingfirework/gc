BEGIN;

DROP INDEX packages_tenant_visibility_idx;
ALTER TABLE packages DROP COLUMN tenant_school_id;
ALTER TABLE packages DROP COLUMN visibility;
ALTER TABLE schools DROP COLUMN branding_locked;
ALTER TABLE schools DROP COLUMN question_bank_tenant_only;

COMMIT;
