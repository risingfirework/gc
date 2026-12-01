BEGIN;

DROP INDEX IF EXISTS exams_passing_mode_idx;

ALTER TABLE exams DROP COLUMN IF EXISTS passing_mode;

DROP TABLE IF EXISTS score_categories;

COMMIT;
