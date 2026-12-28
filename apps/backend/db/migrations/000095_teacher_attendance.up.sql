BEGIN;

-- Absensi harian guru: satu baris per guru per tanggal per sekolah.
CREATE TABLE teacher_attendance (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    school_id UUID NOT NULL REFERENCES schools(id) ON DELETE CASCADE,
    teacher_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    attendance_date DATE NOT NULL,
    status VARCHAR(12) NOT NULL DEFAULT 'present'
        CHECK (status IN ('present', 'sick', 'permission', 'absent')),
    note TEXT NOT NULL DEFAULT '',
    recorded_by UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT teacher_attendance_unique UNIQUE (school_id, teacher_user_id, attendance_date)
);

CREATE INDEX idx_teacher_attendance_school_date ON teacher_attendance (school_id, attendance_date DESC);

COMMIT;
