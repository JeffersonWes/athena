-- Add status tracking fields to substitutions table
ALTER TABLE substitutions 
ADD COLUMN IF NOT EXISTS status VARCHAR(20) NOT NULL DEFAULT 'pending',
ADD COLUMN IF NOT EXISTS approved_by UUID REFERENCES users(id),
ADD COLUMN IF NOT EXISTS rejected_by UUID REFERENCES users(id),
ADD COLUMN IF NOT EXISTS rejection_reason TEXT,
ADD COLUMN IF NOT EXISTS status_updated_at TIMESTAMPTZ;

-- Add constraint to ensure valid status values
ALTER TABLE substitutions 
ADD CONSTRAINT valid_substitution_status CHECK (status IN ('pending', 'approved', 'rejected'));

-- Create index for status queries
CREATE INDEX idx_substitutions_status ON substitutions(status) WHERE is_deleted = false;

-- Add constraint: only one of approved_by or rejected_by can be set
ALTER TABLE substitutions
ADD CONSTRAINT status_consistency CHECK (
    (status = 'approved' AND approved_by IS NOT NULL AND rejected_by IS NULL) OR
    (status = 'rejected' AND rejected_by IS NOT NULL AND approved_by IS NULL) OR
    (status = 'pending' AND approved_by IS NULL AND rejected_by IS NULL)
);
