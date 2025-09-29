-- Remove status tracking fields from substitutions table
DROP INDEX IF EXISTS idx_substitutions_status;

ALTER TABLE substitutions
DROP CONSTRAINT IF EXISTS status_consistency,
DROP CONSTRAINT IF EXISTS valid_substitution_status,
DROP COLUMN IF EXISTS status_updated_at,
DROP COLUMN IF EXISTS rejection_reason,
DROP COLUMN IF EXISTS rejected_by,
DROP COLUMN IF EXISTS approved_by,
DROP COLUMN IF EXISTS status;
