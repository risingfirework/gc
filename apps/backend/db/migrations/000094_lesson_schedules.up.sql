BEGIN;

-- Jadwal Kegiatan Belajar Mengajar (KBM) per kelas: slot hari x jam ke- x
-- mata pelajaran x guru. Satu slot per kelas per hari per jam ke-.
CREATE TABLE lesson_schedules (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    school_id UUID NOT NULL REFERENCES schools(id) ON DELETE CASCADE,
    class_id UUID NOT NULL REFERENCES school_classes(id) ON DELETE CASCADE,
    subject_id UUID NOT NULL REFERENCES school_subjects(id) ON DELETE CASCADE,
    teacher_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    day_of_week SMALLINT NOT NULL CHECK (day_of_week BETWEEN 1 AND 7), -- 1=Senin
    period_start SMALLINT NOT NULL CHECK (period_start BETWEEN 1 AND 20),
    period_count SMALLINT NOT NULL DEFAULT 1 CHECK (period_count BETWEEN 1 AND 12),
    room VARCHAR(60) NOT NULL DEFAULT '',
    note TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT lesson_schedules_slot_unique UNIQUE (class_id, day_of_week, period_start)
);

CREATE INDEX idx_lesson_schedules_school ON lesson_schedules (school_id, day_of_week, period_start);
CREATE INDEX idx_lesson_schedules_teacher ON lesson_schedules (teacher_user_id, day_of_week, period_start);
CREATE INDEX idx_lesson_schedules_class ON lesson_schedules (class_id, day_of_week, period_start);

COMMIT;
