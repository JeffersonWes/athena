-- Enable UUID extension
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE "departments" (
  "id" uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  "name" varchar UNIQUE NOT NULL,
  "created_at" timestamptz DEFAULT (now())
);

CREATE TABLE "users" (
  "id" uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  "email" varchar UNIQUE NOT NULL,
  "password_hash" varchar NOT NULL,
  "full_name" varchar NOT NULL,
  "role" varchar NOT NULL,
  "department_id" uuid,
  "section_id" uuid,
  "year" int,
  "created_at" timestamptz NOT NULL DEFAULT (now()),
  "updated_at" timestamptz NOT NULL DEFAULT (now())
);

CREATE TABLE "sections" (
  "id" uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  "name" varchar NOT NULL,
  "department_id" uuid NOT NULL,
  "year" int NOT NULL,
  "created_at" timestamptz DEFAULT (now())
);

CREATE TABLE "subjects" (
  "id" uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  "name" varchar NOT NULL,
  "code" varchar UNIQUE NOT NULL,
  "department_id" uuid NOT NULL,
  "year" int NOT NULL,
  "semester" int NOT NULL,
  "credits" int NOT NULL,
  "created_at" timestamptz DEFAULT (now())
);

CREATE TABLE "day_orders" (
  "id" uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  "name" varchar UNIQUE NOT NULL,
  "created_at" timestamptz DEFAULT (now())
);

CREATE TABLE "faculty_subjects" (
  "id" uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  "subject_id" uuid NOT NULL,
  "faculty_id" uuid NOT NULL,
  "created_at" timestamptz DEFAULT (now())
);

CREATE TABLE "periods" (
  "id" uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  "section_id" uuid NOT NULL,
  "subject_id" uuid NOT NULL,
  "day_order_id" uuid NOT NULL,
  "period_number" int NOT NULL,
  "start_time" time NOT NULL,
  "end_time" time NOT NULL,
  "created_at" timestamptz DEFAULT (now())
);

CREATE TABLE "substitutions" (
  "id" uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  "period_id" uuid NOT NULL,
  "absent_teacher_id" uuid NOT NULL,
  "substitute_teacher_id" uuid NOT NULL,
  "substitution_date" date NOT NULL,
  "reason" text,
  "status" varchar DEFAULT 'pending',
  "created_at" timestamptz DEFAULT (now()),
  "updated_at" timestamptz DEFAULT (now())
);

CREATE TABLE "on_duty_requests" (
  "id" uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  "student_id" uuid NOT NULL,
  "tutor_id" uuid NOT NULL,
  "hod_id" uuid NOT NULL,
  "document_url" text,
  "reason" text,
  "status" text DEFAULT 'pending',
  "start_date" date NOT NULL,
  "end_date" date NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT (now()),
  "updated_at" timestamptz NOT NULL DEFAULT (now())
);

CREATE TABLE "leave_requests" (
  "id" uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  "student_id" uuid NOT NULL,
  "tutor_id" uuid NOT NULL,
  "parent_contact" varchar NOT NULL,
  "reason" text,
  "document_url" text,
  "status" text DEFAULT 'pending',
  "start_date" date NOT NULL,
  "end_date" date NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT (now()),
  "updated_at" timestamptz NOT NULL DEFAULT (now())
);

-- Add foreign key constraints
ALTER TABLE "users" ADD FOREIGN KEY ("department_id") REFERENCES "departments" ("id");
ALTER TABLE "users" ADD FOREIGN KEY ("section_id") REFERENCES "sections" ("id");
ALTER TABLE "sections" ADD FOREIGN KEY ("department_id") REFERENCES "departments" ("id");
ALTER TABLE "subjects" ADD FOREIGN KEY ("department_id") REFERENCES "departments" ("id");
ALTER TABLE "faculty_subjects" ADD FOREIGN KEY ("subject_id") REFERENCES "subjects" ("id");
ALTER TABLE "faculty_subjects" ADD FOREIGN KEY ("faculty_id") REFERENCES "users" ("id");
ALTER TABLE "periods" ADD FOREIGN KEY ("section_id") REFERENCES "sections" ("id");
ALTER TABLE "periods" ADD FOREIGN KEY ("subject_id") REFERENCES "subjects" ("id");
ALTER TABLE "periods" ADD FOREIGN KEY ("day_order_id") REFERENCES "day_orders" ("id");
ALTER TABLE "substitutions" ADD FOREIGN KEY ("period_id") REFERENCES "periods" ("id");
ALTER TABLE "substitutions" ADD FOREIGN KEY ("absent_teacher_id") REFERENCES "users" ("id");
ALTER TABLE "substitutions" ADD FOREIGN KEY ("substitute_teacher_id") REFERENCES "users" ("id");
ALTER TABLE "on_duty_requests" ADD FOREIGN KEY ("student_id") REFERENCES "users" ("id");
ALTER TABLE "on_duty_requests" ADD FOREIGN KEY ("tutor_id") REFERENCES "users" ("id");
ALTER TABLE "on_duty_requests" ADD FOREIGN KEY ("hod_id") REFERENCES "users" ("id");
ALTER TABLE "leave_requests" ADD FOREIGN KEY ("student_id") REFERENCES "users" ("id");
ALTER TABLE "leave_requests" ADD FOREIGN KEY ("tutor_id") REFERENCES "users" ("id");

-- Add indexes for performance
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_role ON users(role);
CREATE INDEX idx_users_department_id ON users(department_id);
CREATE INDEX idx_sections_department_id ON sections(department_id);
CREATE INDEX idx_subjects_department_id ON subjects(department_id);
CREATE INDEX idx_subjects_code ON subjects(code);
CREATE INDEX idx_periods_section_id ON periods(section_id);
CREATE INDEX idx_periods_day_order_id ON periods(day_order_id);
CREATE INDEX idx_substitutions_date ON substitutions(substitution_date);
CREATE INDEX idx_on_duty_requests_student_id ON on_duty_requests(student_id);
CREATE INDEX idx_leave_requests_student_id ON leave_requests(student_id);

-- Add unique constraints
CREATE UNIQUE INDEX ON "faculty_subjects" ("subject_id", "faculty_id");
CREATE UNIQUE INDEX ON "periods" ("section_id", "day_order_id", "period_number");
CREATE UNIQUE INDEX ON "substitutions" ("period_id", "substitution_date");

-- Add comments for clarity
COMMENT ON COLUMN "users"."role" IS 'admin | teacher | student';
COMMENT ON COLUMN "users"."section_id" IS 'Nullable for teachers/admins';
COMMENT ON COLUMN "users"."year" IS 'For students, year of study';
COMMENT ON COLUMN "periods"."period_number" IS '1-8 representing class periods';
COMMENT ON COLUMN "periods"."start_time" IS 'Start time of the period';
COMMENT ON COLUMN "periods"."end_time" IS 'End time of the period';
COMMENT ON COLUMN "substitutions"."status" IS 'pending | approved | rejected';
COMMENT ON COLUMN "on_duty_requests"."status" IS 'pending | approved | rejected';
COMMENT ON COLUMN "on_duty_requests"."start_date" IS 'Start date of the on-duty period';
COMMENT ON COLUMN "on_duty_requests"."end_date" IS 'End date of the on-duty period';
COMMENT ON COLUMN "leave_requests"."status" IS 'pending | approved | rejected';
COMMENT ON COLUMN "leave_requests"."start_date" IS 'Start date of the leave period';
COMMENT ON COLUMN "leave_requests"."end_date" IS 'End date of the leave period';
