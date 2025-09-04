-- +migrate Up
CREATE TABLE substitution_requests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    period_assignment_id UUID REFERENCES period_assignments(id) ON DELETE CASCADE,
    substitute_teacher_id UUID REFERENCES users(id),
    reason TEXT,
    status TEXT CHECK (status IN ('pending','approved','rejected')) DEFAULT 'pending',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);
