BEGIN;

ALTER TABLE class_students
    DROP CONSTRAINT class_students_school_class_fk,
    ADD CONSTRAINT class_students_class_id_fkey
        FOREIGN KEY (class_id)
        REFERENCES school_classes (id)
        ON UPDATE CASCADE ON DELETE CASCADE;
DROP INDEX class_students_school_class_idx;
ALTER TABLE class_students DROP COLUMN school_id;

ALTER TABLE class_subject_teachers
    DROP CONSTRAINT class_subject_teachers_school_class_fk,
    DROP CONSTRAINT class_subject_teachers_school_subject_fk,
    ADD CONSTRAINT class_subject_teachers_class_id_fkey
        FOREIGN KEY (class_id)
        REFERENCES school_classes (id)
        ON UPDATE CASCADE ON DELETE CASCADE,
    ADD CONSTRAINT class_subject_teachers_subject_id_fkey
        FOREIGN KEY (subject_id)
        REFERENCES school_subjects (id)
        ON UPDATE CASCADE ON DELETE RESTRICT;
DROP INDEX class_subject_teachers_school_class_idx;
DROP INDEX class_subject_teachers_school_subject_idx;
ALTER TABLE class_subject_teachers DROP COLUMN school_id;

ALTER TABLE report_periods
    DROP CONSTRAINT report_periods_school_academic_year_fk,
    ADD CONSTRAINT report_periods_academic_year_id_fkey
        FOREIGN KEY (academic_year_id)
        REFERENCES academic_years (id)
        ON UPDATE CASCADE ON DELETE RESTRICT;
DROP INDEX report_periods_school_academic_year_idx;

ALTER TABLE school_classes
    DROP CONSTRAINT school_classes_school_academic_year_fk,
    ADD CONSTRAINT school_classes_academic_year_id_fkey
        FOREIGN KEY (academic_year_id)
        REFERENCES academic_years (id)
        ON UPDATE CASCADE ON DELETE RESTRICT;
DROP INDEX school_classes_school_academic_year_idx;

ALTER TABLE school_subjects DROP CONSTRAINT school_subjects_school_id_id_key;
ALTER TABLE school_classes DROP CONSTRAINT school_classes_school_id_id_key;
ALTER TABLE academic_years DROP CONSTRAINT academic_years_school_id_id_key;

COMMIT;
