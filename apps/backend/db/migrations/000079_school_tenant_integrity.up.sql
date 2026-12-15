BEGIN;

ALTER TABLE academic_years
    ADD CONSTRAINT academic_years_school_id_id_key UNIQUE (school_id, id);
ALTER TABLE school_classes
    ADD CONSTRAINT school_classes_school_id_id_key UNIQUE (school_id, id);
ALTER TABLE school_subjects
    ADD CONSTRAINT school_subjects_school_id_id_key UNIQUE (school_id, id);

ALTER TABLE school_classes
    DROP CONSTRAINT school_classes_academic_year_id_fkey,
    ADD CONSTRAINT school_classes_school_academic_year_fk
        FOREIGN KEY (school_id, academic_year_id)
        REFERENCES academic_years (school_id, id)
        ON UPDATE CASCADE ON DELETE RESTRICT;
CREATE INDEX school_classes_school_academic_year_idx
    ON school_classes (school_id, academic_year_id);

ALTER TABLE report_periods
    DROP CONSTRAINT report_periods_academic_year_id_fkey,
    ADD CONSTRAINT report_periods_school_academic_year_fk
        FOREIGN KEY (school_id, academic_year_id)
        REFERENCES academic_years (school_id, id)
        ON UPDATE CASCADE ON DELETE RESTRICT;
CREATE INDEX report_periods_school_academic_year_idx
    ON report_periods (school_id, academic_year_id);

ALTER TABLE class_subject_teachers ADD COLUMN school_id UUID;
UPDATE class_subject_teachers cst
SET school_id = sc.school_id
FROM school_classes sc
WHERE sc.id = cst.class_id;
ALTER TABLE class_subject_teachers
    ALTER COLUMN school_id SET NOT NULL,
    DROP CONSTRAINT class_subject_teachers_class_id_fkey,
    DROP CONSTRAINT class_subject_teachers_subject_id_fkey,
    ADD CONSTRAINT class_subject_teachers_school_class_fk
        FOREIGN KEY (school_id, class_id)
        REFERENCES school_classes (school_id, id)
        ON UPDATE CASCADE ON DELETE CASCADE,
    ADD CONSTRAINT class_subject_teachers_school_subject_fk
        FOREIGN KEY (school_id, subject_id)
        REFERENCES school_subjects (school_id, id)
        ON UPDATE CASCADE ON DELETE RESTRICT;
CREATE INDEX class_subject_teachers_school_class_idx
    ON class_subject_teachers (school_id, class_id);
CREATE INDEX class_subject_teachers_school_subject_idx
    ON class_subject_teachers (school_id, subject_id);

ALTER TABLE class_students ADD COLUMN school_id UUID;
UPDATE class_students cs
SET school_id = sc.school_id
FROM school_classes sc
WHERE sc.id = cs.class_id;
ALTER TABLE class_students
    ALTER COLUMN school_id SET NOT NULL,
    DROP CONSTRAINT class_students_class_id_fkey,
    ADD CONSTRAINT class_students_school_class_fk
        FOREIGN KEY (school_id, class_id)
        REFERENCES school_classes (school_id, id)
        ON UPDATE CASCADE ON DELETE CASCADE;
CREATE INDEX class_students_school_class_idx
    ON class_students (school_id, class_id);

COMMIT;
