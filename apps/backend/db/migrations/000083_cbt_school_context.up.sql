BEGIN;

ALTER TABLE class_students
    ADD CONSTRAINT class_students_id_school_student_unique UNIQUE (id, school_id, student_user_id);

ALTER TABLE user_exams
    ADD COLUMN school_id UUID REFERENCES schools(id) ON UPDATE CASCADE ON DELETE RESTRICT,
    ADD COLUMN class_student_id UUID,
    ADD CONSTRAINT user_exams_class_requires_school CHECK (class_student_id IS NULL OR school_id IS NOT NULL),
    ADD CONSTRAINT user_exams_class_student_school_fk
        FOREIGN KEY (class_student_id, school_id, user_id)
        REFERENCES class_students (id, school_id, student_user_id)
        ON UPDATE CASCADE ON DELETE RESTRICT;

CREATE INDEX user_exams_school_submitted_idx
    ON user_exams (school_id, started_at, exam_id)
    WHERE school_id IS NOT NULL AND status = 'submitted';

COMMIT;
