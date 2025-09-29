-- Drop file_shares table and related indexes
DROP INDEX IF EXISTS idx_file_shares_unique;
DROP INDEX IF EXISTS idx_file_shares_file_key;
DROP INDEX IF EXISTS idx_file_shares_shared_with;
DROP INDEX IF EXISTS idx_file_shares_owner;
DROP TABLE IF EXISTS file_shares;
