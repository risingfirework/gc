BEGIN;
DROP TRIGGER class_students_derive_academic_year ON class_students;
DROP FUNCTION class_students_set_academic_year();
DROP INDEX class_students_one_active_per_year_uidx;
ALTER TABLE class_students DROP CONSTRAINT class_students_class_year_fk, DROP COLUMN academic_year_id;
ALTER TABLE school_classes DROP CONSTRAINT school_classes_id_academic_year_key;
COMMIT;
