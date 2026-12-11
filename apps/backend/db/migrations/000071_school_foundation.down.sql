BEGIN;

DROP TABLE IF EXISTS class_students;
DROP TABLE IF EXISTS class_subject_teachers;
DROP TABLE IF EXISTS school_subjects;
DROP TABLE IF EXISTS school_classes;
DROP TABLE IF EXISTS academic_years;
DROP TABLE IF EXISTS school_memberships;
DROP TRIGGER IF EXISTS schools_set_updated_at ON schools;
DROP TABLE IF EXISTS schools;

COMMIT;
