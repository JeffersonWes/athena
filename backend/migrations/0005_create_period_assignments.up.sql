-- +migrate Up
CREATE TABLE period_assignments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    timetable_id UUID REFERENCES timetable_periods(id) ON DELETE CASCADE,
    teacher_id UUID REFERENCES users(id),
    venue TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);
