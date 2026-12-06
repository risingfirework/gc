BEGIN;

ALTER TABLE cbt_access_packages
    ADD COLUMN package_kind VARCHAR(10) NOT NULL DEFAULT 'base'
        CHECK (package_kind IN ('base', 'addon')),
    ADD COLUMN daily_student_limit INTEGER NOT NULL DEFAULT 100
        CHECK (daily_student_limit >= 0),
    ADD COLUMN total_student_limit INTEGER NOT NULL DEFAULT 3000
        CHECK (total_student_limit >= 0),
    ADD COLUMN active_cbt_limit INTEGER NOT NULL DEFAULT 5
        CHECK (active_cbt_limit >= 0),
    ADD COLUMN daily_creation_limit INTEGER NOT NULL DEFAULT 5
        CHECK (daily_creation_limit >= 0);

UPDATE cbt_access_packages
SET package_kind='base',
    daily_student_limit=100,
    total_student_limit=3000,
    active_cbt_limit=5,
    daily_creation_limit=5;

ALTER TABLE teacher_cbt_entitlements
    ADD COLUMN daily_student_limit INTEGER NOT NULL DEFAULT 0
        CHECK (daily_student_limit >= 0),
    ADD COLUMN total_student_limit INTEGER NOT NULL DEFAULT 0
        CHECK (total_student_limit >= 0),
    ADD COLUMN active_cbt_limit INTEGER NOT NULL DEFAULT 0
        CHECK (active_cbt_limit >= 0),
    ADD COLUMN daily_creation_limit INTEGER NOT NULL DEFAULT 0
        CHECK (daily_creation_limit >= 0);

UPDATE teacher_cbt_entitlements
SET daily_student_limit=100,
    total_student_limit=3000,
    active_cbt_limit=5,
    daily_creation_limit=5
WHERE status='active'
  AND daily_student_limit=0;

CREATE TABLE teacher_cbt_student_usage (
    teacher_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    student_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    usage_date DATE NOT NULL,
    first_started_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (teacher_id, student_id, usage_date)
);

CREATE INDEX teacher_cbt_student_usage_teacher_date_idx
    ON teacher_cbt_student_usage (teacher_id, usage_date);

CREATE INDEX teacher_cbt_student_usage_teacher_started_idx
    ON teacher_cbt_student_usage (teacher_id, first_started_at);

COMMIT;
