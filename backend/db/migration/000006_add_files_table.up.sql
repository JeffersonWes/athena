-- Create files table for tracking file metadata
CREATE TABLE IF NOT EXISTS files (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    original_name VARCHAR(500) NOT NULL,
    file_key VARCHAR(500) NOT NULL UNIQUE,
    file_type VARCHAR(100),
    file_size BIGINT,
    uploaded_by_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    uploaded_by_name VARCHAR(255),
    visibility VARCHAR(20) NOT NULL DEFAULT 'private',
    category VARCHAR(50) NOT NULL DEFAULT 'documents',
    section_id UUID REFERENCES sections(id) ON DELETE SET NULL,
    department_id UUID REFERENCES departments(id) ON DELETE SET NULL,
    description TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    is_deleted BOOLEAN NOT NULL DEFAULT false,
    CONSTRAINT valid_visibility CHECK (visibility IN ('public', 'private', 'section', 'department')),
    CONSTRAINT valid_category CHECK (category IN ('documents', 'on_duty', 'substitution', 'profile', 'media'))
);

-- Create indexes for better query performance
CREATE INDEX idx_files_uploaded_by ON files(uploaded_by_id) WHERE is_deleted = false;
CREATE INDEX idx_files_visibility ON files(visibility) WHERE is_deleted = false;
CREATE INDEX idx_files_category ON files(category) WHERE is_deleted = false;
CREATE INDEX idx_files_section ON files(section_id) WHERE is_deleted = false;
CREATE INDEX idx_files_department ON files(department_id) WHERE is_deleted = false;
CREATE INDEX idx_files_created_at ON files(created_at DESC) WHERE is_deleted = false;
CREATE INDEX idx_files_file_type ON files(file_type) WHERE is_deleted = false;

-- Full text search index for file names and descriptions
CREATE INDEX idx_files_search ON files USING gin(to_tsvector('english', original_name || ' ' || COALESCE(description, ''))) WHERE is_deleted = false;
