-- Drop all foreign key constraints first
ALTER TABLE "users" DROP CONSTRAINT IF EXISTS "users_department_id_fkey";
ALTER TABLE "users" DROP CONSTRAINT IF EXISTS "users_section_id_fkey";
ALTER TABLE "sections" DROP CONSTRAINT IF EXISTS "sections_department_id_fkey";
ALTER TABLE "subjects" DROP CONSTRAINT IF EXISTS "subjects_department_id_fkey";
ALTER TABLE "faculty_subjects" DROP CONSTRAINT IF EXISTS "faculty_subjects_subject_id_fkey";
ALTER TABLE "faculty_subjects" DROP CONSTRAINT IF EXISTS "faculty_subjects_faculty_id_fkey";
ALTER TABLE "periods" DROP CONSTRAINT IF EXISTS "periods_section_id_fkey";
ALTER TABLE "periods" DROP CONSTRAINT IF EXISTS "periods_subject_id_fkey";
ALTER TABLE "periods" DROP CONSTRAINT IF EXISTS "periods_day_order_id_fkey";
ALTER TABLE "substitutions" DROP CONSTRAINT IF EXISTS "substitutions_period_id_fkey";
ALTER TABLE "substitutions" DROP CONSTRAINT IF EXISTS "substitutions_absent_teacher_id_fkey";
ALTER TABLE "substitutions" DROP CONSTRAINT IF EXISTS "substitutions_substitute_teacher_id_fkey";
ALTER TABLE "on_duty_requests" DROP CONSTRAINT IF EXISTS "on_duty_requests_student_id_fkey";
ALTER TABLE "on_duty_requests" DROP CONSTRAINT IF EXISTS "on_duty_requests_tutor_id_fkey";
ALTER TABLE "on_duty_requests" DROP CONSTRAINT IF EXISTS "on_duty_requests_hod_id_fkey";
ALTER TABLE "leave_requests" DROP CONSTRAINT IF EXISTS "leave_requests_student_id_fkey";
ALTER TABLE "leave_requests" DROP CONSTRAINT IF EXISTS "leave_requests_tutor_id_fkey";

-- Drop all tables in correct order
DROP TABLE IF EXISTS "leave_requests";
DROP TABLE IF EXISTS "on_duty_requests";
DROP TABLE IF EXISTS "substitutions";
DROP TABLE IF EXISTS "periods";
DROP TABLE IF EXISTS "faculty_subjects";
DROP TABLE IF EXISTS "day_orders";
DROP TABLE IF EXISTS "subjects";
DROP TABLE IF EXISTS "sections";
DROP TABLE IF EXISTS "users";
DROP TABLE IF EXISTS "departments";

-- Drop UUID extension
DROP EXTENSION IF EXISTS "uuid-ossp";