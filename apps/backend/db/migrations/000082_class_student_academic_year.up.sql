BEGIN;

ALTER TABLE school_classes ADD CONSTRAINT school_classes_id_academic_year_key UNIQUE (id, academic_year_id);
ALTER TABLE class_students ADD COLUMN academic_year_id UUID;
UPDATE class_students cs SET academic_year_id = sc.academic_year_id
FROM school_classes sc WHERE sc.id = cs.class_id;
ALTER TABLE class_students
    ALTER COLUMN academic_year_id SET NOT NULL,
    ADD CONSTRAINT class_students_class_year_fk FOREIGN KEY (class_id, academic_year_id)
        REFERENCES school_classes (id, academic_year_id) ON UPDATE CASCADE ON DELETE CASCADE;

CREATE UNIQUE INDEX class_students_one_active_per_year_uidx
    ON class_students (academic_year_id, student_user_id) WHERE status = 'active';

CREATE FUNCTION class_students_set_academic_year() RETURNS trigger AS $$
BEGIN
    SELECT academic_year_id INTO NEW.academic_year_id FROM school_classes WHERE id = NEW.class_id;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
CREATE TRIGGER class_students_derive_academic_year
    BEFORE INSERT OR UPDATE OF class_id ON class_students
    FOR EACH ROW EXECUTE FUNCTION class_students_set_academic_year();

COMMIT;
