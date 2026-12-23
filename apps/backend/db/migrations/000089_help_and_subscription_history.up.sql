BEGIN;

ALTER TABLE site_settings ADD COLUMN help_content TEXT NOT NULL DEFAULT '';

CREATE TABLE school_subscription_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    school_id UUID NOT NULL REFERENCES schools(id) ON UPDATE CASCADE ON DELETE CASCADE,
    action VARCHAR(24) NOT NULL CHECK (action IN ('configured', 'removed')),
    plan_name VARCHAR(120) NOT NULL DEFAULT '',
    student_limit INTEGER,
    teacher_limit INTEGER,
    expires_at TIMESTAMPTZ,
    changed_by UUID REFERENCES users(id) ON UPDATE CASCADE ON DELETE SET NULL,
    changed_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX school_subscription_events_school_idx
    ON school_subscription_events (school_id, changed_at DESC, id DESC);

COMMIT;
