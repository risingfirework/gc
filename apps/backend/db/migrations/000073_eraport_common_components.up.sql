BEGIN;

CREATE TABLE school_curriculum_settings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    school_id UUID NOT NULL REFERENCES schools(id) ON UPDATE CASCADE ON DELETE CASCADE,
    academic_year_id UUID NOT NULL REFERENCES academic_years(id) ON UPDATE CASCADE ON DELETE RESTRICT,
    level VARCHAR(8) NOT NULL
        CONSTRAINT school_curriculum_settings_level_check CHECK (level IN ('SD', 'SMP', 'SMA', 'SMK')),
    curriculum VARCHAR(32) NOT NULL,
    assessment_model VARCHAR(32) NOT NULL DEFAULT 'profil_lulusan',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT school_curriculum_settings_unique UNIQUE (school_id, academic_year_id, level)
);

CREATE TRIGGER school_curriculum_settings_set_updated_at
    BEFORE UPDATE ON school_curriculum_settings
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE report_card_attendance (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    report_card_id UUID NOT NULL REFERENCES report_cards(id) ON UPDATE CASCADE ON DELETE CASCADE,
    sick_days INTEGER NOT NULL DEFAULT 0 CHECK (sick_days >= 0),
    permission_days INTEGER NOT NULL DEFAULT 0 CHECK (permission_days >= 0),
    absent_days INTEGER NOT NULL DEFAULT 0 CHECK (absent_days >= 0),
    note TEXT NOT NULL DEFAULT '',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT report_card_attendance_unique UNIQUE (report_card_id)
);

CREATE TABLE report_card_extracurriculars (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    report_card_id UUID NOT NULL REFERENCES report_cards(id) ON UPDATE CASCADE ON DELETE CASCADE,
    name VARCHAR(120) NOT NULL,
    predicate VARCHAR(8) NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT report_card_extracurricular_unique UNIQUE (report_card_id, name)
);

CREATE TABLE report_card_notes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    report_card_id UUID NOT NULL REFERENCES report_cards(id) ON UPDATE CASCADE ON DELETE CASCADE,
    note_type VARCHAR(24) NOT NULL
        CONSTRAINT report_card_notes_type_check CHECK (note_type IN ('homeroom', 'attitude', 'promotion')),
    content TEXT NOT NULL,
    author_user_id UUID NOT NULL REFERENCES users(id) ON UPDATE CASCADE ON DELETE RESTRICT,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT report_card_notes_type_unique UNIQUE (report_card_id, note_type)
);

COMMIT;
