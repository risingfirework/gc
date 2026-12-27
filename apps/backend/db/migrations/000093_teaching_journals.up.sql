BEGIN;

-- Jurnal mengajar guru: catatan kegiatan belajar per pertemuan
-- (satu baris per guru + kelas + mapel + tanggal + jam ke-).
CREATE TABLE teaching_journals (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    school_id UUID NOT NULL REFERENCES schools(id) ON DELETE CASCADE,
    class_id UUID NOT NULL REFERENCES school_classes(id) ON DELETE CASCADE,
    subject_id UUID NOT NULL REFERENCES school_subjects(id) ON DELETE CASCADE,
    teacher_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    lesson_date DATE NOT NULL,
    period_start SMALLINT NOT NULL DEFAULT 1 CHECK (period_start BETWEEN 1 AND 20),
    period_count SMALLINT NOT NULL DEFAULT 1 CHECK (period_count BETWEEN 1 AND 12),
    material TEXT NOT NULL DEFAULT '',
    activity TEXT NOT NULL DEFAULT '',
    note TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT teaching_journals_unique UNIQUE (class_id, subject_id, teacher_user_id, lesson_date, period_start)
);

CREATE INDEX idx_teaching_journals_school_date ON teaching_journals (school_id, lesson_date DESC);
CREATE INDEX idx_teaching_journals_class ON teaching_journals (class_id, lesson_date DESC);

COMMIT;
