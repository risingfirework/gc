BEGIN;

DROP TABLE school_domains;
ALTER TABLE schools DROP COLUMN slug;

COMMIT;
