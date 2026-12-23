BEGIN;

ALTER TABLE schools DROP CONSTRAINT schools_status_check;
ALTER TABLE schools DROP COLUMN status;

COMMIT;
