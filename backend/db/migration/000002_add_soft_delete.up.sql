ALTER TABLE departments
    ADD COLUMN is_deleted boolean NOT NULL DEFAULT false;

ALTER TABLE users
    ADD COLUMN is_deleted boolean NOT NULL DEFAULT false;

ALTER TABLE sections
    ADD COLUMN is_deleted boolean NOT NULL DEFAULT false;

ALTER TABLE subjects
    ADD COLUMN is_deleted boolean NOT NULL DEFAULT false;

ALTER TABLE day_orders
    ADD COLUMN is_deleted boolean NOT NULL DEFAULT false;

ALTER TABLE faculty_subjects
    ADD COLUMN is_deleted boolean NOT NULL DEFAULT false;

ALTER TABLE periods
    ADD COLUMN is_deleted boolean NOT NULL DEFAULT false;

ALTER TABLE substitutions
    ADD COLUMN is_deleted boolean NOT NULL DEFAULT false;

ALTER TABLE on_duty_requests
    ADD COLUMN is_deleted boolean NOT NULL DEFAULT false;

ALTER TABLE leave_requests
    ADD COLUMN is_deleted boolean NOT NULL DEFAULT false;
