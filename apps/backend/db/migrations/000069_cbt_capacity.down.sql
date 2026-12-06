BEGIN;

DROP TABLE IF EXISTS teacher_cbt_student_usage;

ALTER TABLE teacher_cbt_entitlements
    DROP COLUMN IF EXISTS daily_student_limit,
    DROP COLUMN IF EXISTS total_student_limit,
    DROP COLUMN IF EXISTS active_cbt_limit,
    DROP COLUMN IF EXISTS daily_creation_limit;

ALTER TABLE cbt_access_packages
    DROP COLUMN IF EXISTS package_kind,
    DROP COLUMN IF EXISTS daily_student_limit,
    DROP COLUMN IF EXISTS total_student_limit,
    DROP COLUMN IF EXISTS active_cbt_limit,
    DROP COLUMN IF EXISTS daily_creation_limit;

COMMIT;
