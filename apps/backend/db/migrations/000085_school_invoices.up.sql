BEGIN;

CREATE SEQUENCE school_invoice_number_seq;

CREATE TABLE school_invoices (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    school_id UUID NOT NULL REFERENCES schools(id) ON UPDATE CASCADE ON DELETE RESTRICT,
    invoice_number VARCHAR(32) NOT NULL UNIQUE,
    plan_name VARCHAR(120) NOT NULL,
    student_limit INTEGER NOT NULL CHECK (student_limit >= 0),
    teacher_limit INTEGER NOT NULL CHECK (teacher_limit >= 0),
    amount_idr BIGINT NOT NULL CHECK (amount_idr >= 0),
    period_end TIMESTAMPTZ NOT NULL,
    status VARCHAR(16) NOT NULL CHECK (status IN ('issued', 'paid', 'void')),
    payment_reference VARCHAR(120) NOT NULL DEFAULT '',
    note VARCHAR(500) NOT NULL DEFAULT '',
    issued_by UUID NOT NULL REFERENCES users(id) ON UPDATE CASCADE ON DELETE RESTRICT,
    reconciled_by UUID REFERENCES users(id) ON UPDATE CASCADE ON DELETE RESTRICT,
    issued_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    reconciled_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX school_invoices_one_issued ON school_invoices (school_id) WHERE status = 'issued';
CREATE INDEX school_invoices_school_issued_idx ON school_invoices (school_id, issued_at DESC, id DESC);

COMMIT;
