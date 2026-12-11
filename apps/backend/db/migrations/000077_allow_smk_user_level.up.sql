BEGIN;

ALTER TABLE users DROP CONSTRAINT users_school_level_check;
ALTER TABLE users ADD CONSTRAINT users_school_level_check
    CHECK (school_level IN ('SD', 'SMP', 'SMA', 'SMK'));

COMMIT;
