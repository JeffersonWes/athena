-- +migrate Up
CREATE TABLE leave_requests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    student_id UUID REFERENCES users(id),
    document_url TEXT,
    parent_contact TEXT,
    status TEXT CHECK (status IN ('pending_tutor','pending_hod','approved','rejected')) DEFAULT 'pending_tutor',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);
