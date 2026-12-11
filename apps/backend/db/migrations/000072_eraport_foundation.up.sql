BEGIN;

CREATE TABLE report_periods (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    school_id UUID NOT NULL REFERENCES schools(id) ON UPDATE CASCADE ON DELETE CASCADE,
    academic_year_id UUID NOT NULL REFERENCES academic_years(id) ON UPDATE CASCADE ON DELETE RESTRICT,
    name VARCHAR(80) NOT NULL,
    semester VARCHAR(16) NOT NULL
        CONSTRAINT report_periods_semester_check CHECK (semester IN ('ganjil', 'genap')),
    status VARCHAR(24) NOT NULL DEFAULT 'draft'
        CONSTRAINT report_periods_status_check
        CHECK (status IN ('draft', 'teacher_review', 'principal_review', 'approved', 'published')),
    starts_on DATE,
    ends_on DATE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT report_periods_school_name_unique UNIQUE (school_id, name),
    CONSTRAINT report_periods_date_range_check CHECK (ends_on IS NULL OR starts_on IS NULL OR ends_on >= starts_on)
);

CREATE INDEX report_periods_school_status_idx
    ON report_periods (school_id, status);

CREATE TRIGGER report_periods_set_updated_at
    BEFORE UPDATE ON report_periods
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE report_cards (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    report_period_id UUID NOT NULL REFERENCES report_periods(id) ON UPDATE CASCADE ON DELETE CASCADE,
    class_student_id UUID NOT NULL REFERENCES class_students(id) ON UPDATE CASCADE ON DELETE RESTRICT,
    status VARCHAR(24) NOT NULL DEFAULT 'draft'
        CONSTRAINT report_cards_status_check
        CHECK (status IN ('draft', 'teacher_review', 'principal_review', 'approved', 'published')),
    notes TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT report_cards_period_student_unique UNIQUE (report_period_id, class_student_id)
);

CREATE INDEX report_cards_period_status_idx
    ON report_cards (report_period_id, status);

CREATE TRIGGER report_cards_set_updated_at
    BEFORE UPDATE ON report_cards
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE report_card_grades (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    report_card_id UUID NOT NULL REFERENCES report_cards(id) ON UPDATE CASCADE ON DELETE CASCADE,
    subject_id UUID NOT NULL REFERENCES school_subjects(id) ON UPDATE CASCADE ON DELETE RESTRICT,
    teacher_user_id UUID NOT NULL REFERENCES users(id) ON UPDATE CASCADE ON DELETE RESTRICT,
    score NUMERIC(6, 2)
        CONSTRAINT report_card_grades_score_check CHECK (score IS NULL OR (score >= 0 AND score <= 100)),
    predicate VARCHAR(8) NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT report_card_grades_card_subject_unique UNIQUE (report_card_id, subject_id)
);

CREATE INDEX report_card_grades_teacher_idx
    ON report_card_grades (teacher_user_id);

CREATE TRIGGER report_card_grades_set_updated_at
    BEFORE UPDATE ON report_card_grades
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE report_card_approvals (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    report_card_id UUID NOT NULL REFERENCES report_cards(id) ON UPDATE CASCADE ON DELETE CASCADE,
    approver_user_id UUID NOT NULL REFERENCES users(id) ON UPDATE CASCADE ON DELETE RESTRICT,
    role VARCHAR(16) NOT NULL
        CONSTRAINT report_card_approvals_role_check CHECK (role IN ('teacher', 'principal')),
    status VARCHAR(16) NOT NULL DEFAULT 'pending'
        CONSTRAINT report_card_approvals_status_check CHECK (status IN ('pending', 'approved', 'rejected')),
    comment TEXT NOT NULL DEFAULT '',
    approved_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT report_card_approvals_role_unique UNIQUE (report_card_id, role)
);

CREATE INDEX report_card_approvals_approver_idx
    ON report_card_approvals (approver_user_id, status);

CREATE TABLE issued_documents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    school_id UUID NOT NULL REFERENCES schools(id) ON UPDATE CASCADE ON DELETE RESTRICT,
    report_card_id UUID REFERENCES report_cards(id) ON UPDATE CASCADE ON DELETE RESTRICT,
    document_type VARCHAR(24) NOT NULL
        CONSTRAINT issued_documents_type_check CHECK (document_type IN ('report_card', 'official_letter')),
    document_number VARCHAR(80) NOT NULL DEFAULT '',
    title VARCHAR(200) NOT NULL DEFAULT '',
    barcode_token VARCHAR(128) NOT NULL,
    content_hash VARCHAR(128) NOT NULL,
    issued_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    revoked_at TIMESTAMPTZ,
    CONSTRAINT issued_documents_barcode_unique UNIQUE (barcode_token)
);

CREATE INDEX issued_documents_report_card_idx
    ON issued_documents (report_card_id, issued_at DESC);
CREATE INDEX issued_documents_school_idx
    ON issued_documents (school_id, issued_at DESC);

COMMIT;
