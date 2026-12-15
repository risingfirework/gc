BEGIN;

ALTER TABLE schools
    ADD COLUMN logo_url TEXT NOT NULL DEFAULT '',
    ADD COLUMN primary_color VARCHAR(7) NOT NULL DEFAULT '#00a894'
        CONSTRAINT schools_primary_color_check
        CHECK (primary_color ~ '^#[0-9A-Fa-f]{6}$');

COMMIT;
