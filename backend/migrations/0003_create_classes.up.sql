-- +migrate Up
CREATE TABLE classes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    department_id UUID REFERENCES departments(id) ON DELETE CASCADE,
    year INT NOT NULL,
    section TEXT,
    name TEXT,
    UNIQUE(department_id, year, section)
);
