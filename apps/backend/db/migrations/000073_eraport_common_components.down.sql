BEGIN;

DROP TABLE IF EXISTS report_card_notes;
DROP TABLE IF EXISTS report_card_extracurriculars;
DROP TABLE IF EXISTS report_card_attendance;
DROP TRIGGER IF EXISTS school_curriculum_settings_set_updated_at ON school_curriculum_settings;
DROP TABLE IF EXISTS school_curriculum_settings;

COMMIT;
