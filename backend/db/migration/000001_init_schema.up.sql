CREATE TABLE "users" (
  "id" bigserial PRIMARY KEY,
  "email" varchar UNIQUE NOT NULL,
  "password_hash" varchar NOT NULL,
  "full_name" varchar NOT NULL,
  "role" varchar NOT NULL,
  "department_id" bigint,
  "section_id" bigint,
  "year" int,
  "created_at" timestamptz NOT NULL DEFAULT (now())
);

CREATE TABLE "departments" (
  "id" bigserial PRIMARY KEY,
  "name" varchar UNIQUE NOT NULL,
  "created_at" timestamptz DEFAULT (now())
);

CREATE TABLE "sections" (
  "id" bigserial PRIMARY KEY,
  "department_id" bigint NOT NULL,
  "name" varchar NOT NULL,
  "year" int NOT NULL,
  "created_at" timestamptz DEFAULT (now())
);

CREATE TABLE "subjects" (
  "id" bigserial PRIMARY KEY,
  "code" varchar UNIQUE NOT NULL,
  "name" varchar NOT NULL,
  "department_id" bigint NOT NULL,
  "year" int NOT NULL,
  "created_at" timestamptz DEFAULT (now())
);

CREATE TABLE "faculty_subjects" (
  "id" bigserial PRIMARY KEY,
  "subject_id" bigint NOT NULL,
  "teacher_id" bigint NOT NULL,
  "semester" int NOT NULL,
  "created_at" timestamptz DEFAULT (now())
);

CREATE TABLE "day_orders" (
  "id" serial PRIMARY KEY,
  "order_number" integer UNIQUE NOT NULL,
  "name" varchar,
  "created_at" timestamptz DEFAULT (now()),
  "updated_at" timestamptz DEFAULT (now())
);

CREATE TABLE "periods" (
  "id" bigserial PRIMARY KEY,
  "section_id" bigint NOT NULL,
  "day_order_id" int NOT NULL,
  "period_number" int NOT NULL,
  "subject_id" bigint NOT NULL,
  "teacher_id" bigint NOT NULL,
  "venue" varchar NOT NULL,
  "created_at" timestamptz DEFAULT (now())
);

CREATE TABLE "substitutions" (
  "id" bigserial PRIMARY KEY,
  "period_id" bigint NOT NULL,
  "absent_teacher_id" bigint NOT NULL,
  "substitute_teacher_id" bigint NOT NULL,
  "substitution_date" date NOT NULL,
  "created_at" timestamptz DEFAULT (now())
);

CREATE TABLE "on_duty_requests" (
  "id" bigserial PRIMARY KEY,
  "student_id" bigint NOT NULL,
  "tutor_id" bigint NOT NULL,
  "hod_id" bigint NOT NULL,
  "document_url" varchar,
  "reason" text,
  "status" varchar DEFAULT 'pending',
  "created_at" timestamptz DEFAULT (now())
);

CREATE TABLE "leave_requests" (
  "id" bigserial PRIMARY KEY,
  "student_id" bigint NOT NULL,
  "tutor_id" bigint NOT NULL,
  "parent_contact" varchar NOT NULL,
  "reason" text,
  "document_url" varchar,
  "status" varchar DEFAULT 'pending',
  "created_at" timestamptz DEFAULT (now())
);

CREATE UNIQUE INDEX ON "faculty_subjects" ("subject_id", "teacher_id", "semester");

CREATE UNIQUE INDEX ON "periods" ("section_id", "day_order_id", "period_number");

CREATE UNIQUE INDEX ON "substitutions" ("period_id", "substitution_date");

CREATE INDEX ON "on_duty_requests" ("student_id");

CREATE INDEX ON "leave_requests" ("student_id");

COMMENT ON COLUMN "users"."role" IS 'student | teacher | admin';

COMMENT ON COLUMN "users"."section_id" IS 'Nullable for teachers/admins';

COMMENT ON COLUMN "users"."year" IS 'For students, year of study';

COMMENT ON COLUMN "periods"."period_number" IS '1-8';

COMMENT ON COLUMN "on_duty_requests"."status" IS 'pending | tutor_approved | hod_approved | rejected';

COMMENT ON COLUMN "leave_requests"."status" IS 'pending | approved | rejected';

ALTER TABLE "users" ADD FOREIGN KEY ("department_id") REFERENCES "departments" ("id");

ALTER TABLE "users" ADD FOREIGN KEY ("section_id") REFERENCES "sections" ("id");

ALTER TABLE "sections" ADD FOREIGN KEY ("department_id") REFERENCES "departments" ("id");

ALTER TABLE "subjects" ADD FOREIGN KEY ("department_id") REFERENCES "departments" ("id");

ALTER TABLE "faculty_subjects" ADD FOREIGN KEY ("subject_id") REFERENCES "subjects" ("id");

ALTER TABLE "faculty_subjects" ADD FOREIGN KEY ("teacher_id") REFERENCES "users" ("id");

ALTER TABLE "periods" ADD FOREIGN KEY ("section_id") REFERENCES "sections" ("id");

ALTER TABLE "periods" ADD FOREIGN KEY ("day_order_id") REFERENCES "day_orders" ("id");

ALTER TABLE "periods" ADD FOREIGN KEY ("subject_id") REFERENCES "subjects" ("id");

ALTER TABLE "periods" ADD FOREIGN KEY ("teacher_id") REFERENCES "users" ("id");

ALTER TABLE "substitutions" ADD FOREIGN KEY ("period_id") REFERENCES "periods" ("id");

ALTER TABLE "substitutions" ADD FOREIGN KEY ("absent_teacher_id") REFERENCES "users" ("id");

ALTER TABLE "substitutions" ADD FOREIGN KEY ("substitute_teacher_id") REFERENCES "users" ("id");

ALTER TABLE "on_duty_requests" ADD FOREIGN KEY ("student_id") REFERENCES "users" ("id");

ALTER TABLE "on_duty_requests" ADD FOREIGN KEY ("tutor_id") REFERENCES "users" ("id");

ALTER TABLE "on_duty_requests" ADD FOREIGN KEY ("hod_id") REFERENCES "users" ("id");

ALTER TABLE "leave_requests" ADD FOREIGN KEY ("student_id") REFERENCES "users" ("id");

ALTER TABLE "leave_requests" ADD FOREIGN KEY ("tutor_id") REFERENCES "users" ("id");
