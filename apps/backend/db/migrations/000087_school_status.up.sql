BEGIN;

ALTER TABLE schools ADD COLUMN status VARCHAR(16) NOT NULL DEFAULT 'active'
    CHECK (status IN ('active', 'suspended', 'archived'));

COMMIT;
