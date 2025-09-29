-- Create file_shares table for tracking shared files
CREATE TABLE IF NOT EXISTS file_shares (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    file_key VARCHAR(500) NOT NULL,
    owner_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    shared_with_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    permission VARCHAR(20) NOT NULL DEFAULT 'read',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    is_deleted BOOLEAN NOT NULL DEFAULT false,
    CONSTRAINT valid_permission CHECK (permission IN ('read', 'write')),
    CONSTRAINT no_self_share CHECK (owner_id != shared_with_id)
);

-- Create indexes for better query performance
CREATE INDEX idx_file_shares_owner ON file_shares(owner_id) WHERE is_deleted = false;
CREATE INDEX idx_file_shares_shared_with ON file_shares(shared_with_id) WHERE is_deleted = false;
CREATE INDEX idx_file_shares_file_key ON file_shares(file_key) WHERE is_deleted = false;

-- Create unique constraint to prevent duplicate shares
CREATE UNIQUE INDEX idx_file_shares_unique ON file_shares(file_key, owner_id, shared_with_id) WHERE is_deleted = false;
