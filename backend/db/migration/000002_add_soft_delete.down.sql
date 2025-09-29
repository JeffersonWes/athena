ALTER TABLE leave_requests
    DROP COLUMN IF EXISTS is_deleted;

ALTER TABLE on_duty_requests
    DROP COLUMN IF EXISTS is_deleted;

ALTER TABLE substitutions
    DROP COLUMN IF EXISTS is_deleted;

ALTER TABLE periods
    DROP COLUMN IF EXISTS is_deleted;

ALTER TABLE faculty_subjects
    DROP COLUMN IF EXISTS is_deleted;

ALTER TABLE day_orders
    DROP COLUMN IF EXISTS is_deleted;

ALTER TABLE subjects
    DROP COLUMN IF EXISTS is_deleted;

ALTER TABLE sections
    DROP COLUMN IF EXISTS is_deleted;

ALTER TABLE users
    DROP COLUMN IF EXISTS is_deleted;

ALTER TABLE departments
    DROP COLUMN IF EXISTS is_deleted;
