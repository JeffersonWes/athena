-- Drop indexes
DROP INDEX IF EXISTS idx_files_search;
DROP INDEX IF EXISTS idx_files_file_type;
DROP INDEX IF EXISTS idx_files_created_at;
DROP INDEX IF EXISTS idx_files_department;
DROP INDEX IF EXISTS idx_files_section;
DROP INDEX IF EXISTS idx_files_category;
DROP INDEX IF EXISTS idx_files_visibility;
DROP INDEX IF EXISTS idx_files_uploaded_by;

-- Drop files table
DROP TABLE IF EXISTS files;
