ALTER TABLE notifications
  DROP COLUMN IF EXISTS is_deleted,
  DROP COLUMN IF EXISTS deleted_at;

DROP INDEX IF EXISTS idx_notifications_is_deleted;
