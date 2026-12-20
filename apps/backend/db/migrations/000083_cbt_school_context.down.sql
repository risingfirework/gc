BEGIN;

DROP INDEX user_exams_school_submitted_idx;
ALTER TABLE user_exams
    DROP CONSTRAINT user_exams_class_student_school_fk,
    DROP CONSTRAINT user_exams_class_requires_school,
    DROP COLUMN class_student_id,
    DROP COLUMN school_id;
ALTER TABLE class_students DROP CONSTRAINT class_students_id_school_student_unique;

COMMIT;
