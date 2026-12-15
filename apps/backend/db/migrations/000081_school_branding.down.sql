BEGIN;

ALTER TABLE schools
    DROP CONSTRAINT schools_primary_color_check,
    DROP COLUMN primary_color,
    DROP COLUMN logo_url;

COMMIT;
