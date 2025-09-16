-- Drop all tables in correct order (respecting foreign keys)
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