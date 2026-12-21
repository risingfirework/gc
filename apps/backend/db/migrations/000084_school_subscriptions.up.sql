BEGIN;

CREATE TABLE school_subscriptions (
    school_id UUID PRIMARY KEY REFERENCES schools(id) ON UPDATE CASCADE ON DELETE CASCADE,
    plan_name VARCHAR(120) NOT NULL,
    student_limit INTEGER NOT NULL CHECK (student_limit >= 0),
    teacher_limit INTEGER NOT NULL CHECK (teacher_limit >= 0),
    expires_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

COMMIT;
