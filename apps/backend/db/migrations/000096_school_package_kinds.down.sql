BEGIN;

DELETE FROM school_packages WHERE name LIKE '%Guru%';

ALTER TABLE school_orders DROP COLUMN IF EXISTS package_kind;
ALTER TABLE school_packages DROP COLUMN IF EXISTS package_kind;

COMMIT;
