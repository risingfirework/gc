BEGIN;

-- Absensi siswa harian per kelas. Satu baris per siswa per tanggal;
-- rekap bulanan dihitung lewat agregasi, dan dapat dipadatkan ke
-- report_card_attendance saat periode rapor dibuat (manual oleh wali kelas).
CREATE TABLE student_attendance (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    school_id UUID NOT NULL REFERENCES schools(id) ON DELETE CASCADE,
    class_id UUID NOT NULL REFERENCES school_classes(id) ON DELETE CASCADE,
    student_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    attendance_date DATE NOT NULL,
    status VARCHAR(12) NOT NULL DEFAULT 'present'
        CHECK (status IN ('present', 'sick', 'permission', 'absent')),
    note TEXT NOT NULL DEFAULT '',
    recorded_by UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT student_attendance_unique UNIQUE (class_id, student_user_id, attendance_date)
);

CREATE INDEX idx_student_attendance_school_date ON student_attendance (school_id, attendance_date DESC);
CREATE INDEX idx_student_attendance_class_date ON student_attendance (class_id, attendance_date DESC);

COMMIT;
