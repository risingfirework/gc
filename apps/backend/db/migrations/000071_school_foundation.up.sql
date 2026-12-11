BEGIN;

CREATE TABLE schools (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(200) NOT NULL,
    npsn VARCHAR(32),
    address TEXT NOT NULL DEFAULT '',
    phone VARCHAR(32) NOT NULL DEFAULT '',
    email VARCHAR(320) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX schools_npsn_uidx
    ON schools (npsn)
    WHERE npsn IS NOT NULL AND npsn <> '';

CREATE TRIGGER schools_set_updated_at
    BEFORE UPDATE ON schools
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE school_memberships (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    school_id UUID NOT NULL REFERENCES schools(id) ON UPDATE CASCADE ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON UPDATE CASCADE ON DELETE CASCADE,
    role VARCHAR(16) NOT NULL
        CONSTRAINT school_memberships_role_check
        CHECK (role IN ('operator', 'teacher', 'principal', 'student')),
    status VARCHAR(16) NOT NULL DEFAULT 'active'
        CONSTRAINT school_memberships_status_check
        CHECK (status IN ('active', 'suspended', 'archived')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT school_memberships_school_user_role_unique UNIQUE (school_id, user_id, role)
);

CREATE INDEX school_memberships_user_status_idx
    ON school_memberships (user_id, status);
CREATE INDEX school_memberships_school_role_status_idx
    ON school_memberships (school_id, role, status);

CREATE TRIGGER school_memberships_set_updated_at
    BEFORE UPDATE ON school_memberships
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE academic_years (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    school_id UUID NOT NULL REFERENCES schools(id) ON UPDATE CASCADE ON DELETE CASCADE,
    name VARCHAR(32) NOT NULL,
    starts_on DATE NOT NULL,
    ends_on DATE NOT NULL,
    is_current BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT academic_years_date_range_check CHECK (ends_on > starts_on),
    CONSTRAINT academic_years_school_name_unique UNIQUE (school_id, name)
);

CREATE UNIQUE INDEX academic_years_one_current_uidx
    ON academic_years (school_id)
    WHERE is_current;

CREATE TABLE school_classes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    school_id UUID NOT NULL REFERENCES schools(id) ON UPDATE CASCADE ON DELETE CASCADE,
    academic_year_id UUID NOT NULL REFERENCES academic_years(id) ON UPDATE CASCADE ON DELETE RESTRICT,
    name VARCHAR(80) NOT NULL,
    grade_level VARCHAR(16) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT school_classes_school_year_name_unique UNIQUE (school_id, academic_year_id, name)
);

CREATE INDEX school_classes_year_idx
    ON school_classes (academic_year_id);

CREATE TABLE school_subjects (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    school_id UUID NOT NULL REFERENCES schools(id) ON UPDATE CASCADE ON DELETE CASCADE,
    code VARCHAR(32) NOT NULL,
    name VARCHAR(120) NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT school_subjects_school_code_unique UNIQUE (school_id, code)
);

CREATE TABLE class_subject_teachers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    class_id UUID NOT NULL REFERENCES school_classes(id) ON UPDATE CASCADE ON DELETE CASCADE,
    subject_id UUID NOT NULL REFERENCES school_subjects(id) ON UPDATE CASCADE ON DELETE RESTRICT,
    teacher_user_id UUID NOT NULL REFERENCES users(id) ON UPDATE CASCADE ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT class_subject_teacher_unique UNIQUE (class_id, subject_id, teacher_user_id)
);

CREATE INDEX class_subject_teachers_teacher_idx
    ON class_subject_teachers (teacher_user_id);

CREATE TABLE class_students (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    class_id UUID NOT NULL REFERENCES school_classes(id) ON UPDATE CASCADE ON DELETE CASCADE,
    student_user_id UUID NOT NULL REFERENCES users(id) ON UPDATE CASCADE ON DELETE RESTRICT,
    status VARCHAR(16) NOT NULL DEFAULT 'active'
        CONSTRAINT class_students_status_check
        CHECK (status IN ('active', 'transferred', 'graduated')),
    enrolled_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT class_students_student_unique UNIQUE (class_id, student_user_id)
);

CREATE INDEX class_students_student_idx
    ON class_students (student_user_id, status);

COMMIT;
