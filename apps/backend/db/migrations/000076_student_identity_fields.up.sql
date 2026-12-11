BEGIN;

ALTER TABLE users ADD COLUMN nisn VARCHAR(10);
CREATE UNIQUE INDEX users_nisn_uidx ON users (nisn) WHERE nisn IS NOT NULL AND nisn <> '';

COMMIT;
