-- +migrate Up
CREATE TABLE timetable_periods (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    class_id UUID REFERENCES classes(id) ON DELETE CASCADE,
    day_of_week INT NOT NULL CHECK(day_of_week BETWEEN 1 AND 7),
    period_number INT NOT NULL CHECK(period_number BETWEEN 1 AND 8),
    subject_id UUID,
    start_time TIME,
    end_time TIME,
    UNIQUE(class_id, day_of_week, period_number)
);
