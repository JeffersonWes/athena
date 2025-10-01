-- Create notifications table
CREATE TABLE "notifications" (
  "id" uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  "user_id" uuid NOT NULL,
  "title" varchar NOT NULL,
  "message" text NOT NULL,
  "type" varchar NOT NULL DEFAULT 'info',
  "priority" varchar NOT NULL DEFAULT 'normal',
  "is_read" boolean NOT NULL DEFAULT false,
  "is_archived" boolean NOT NULL DEFAULT false,
  "data" jsonb,
  "created_at" timestamptz NOT NULL DEFAULT (now()),
  "updated_at" timestamptz NOT NULL DEFAULT (now()),
  "read_at" timestamptz,
  "archived_at" timestamptz
);

-- Add foreign key constraints
ALTER TABLE "notifications" ADD FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON DELETE CASCADE;

-- Add indexes for performance
CREATE INDEX idx_notifications_user_id ON notifications(user_id);
CREATE INDEX idx_notifications_type ON notifications(type);
CREATE INDEX idx_notifications_priority ON notifications(priority);
CREATE INDEX idx_notifications_is_read ON notifications(is_read);
CREATE INDEX idx_notifications_is_archived ON notifications(is_archived);
CREATE INDEX idx_notifications_created_at ON notifications(created_at);

-- Add comments for clarity
COMMENT ON COLUMN "notifications"."type" IS 'info | success | warning | error | substitution | request | system';
COMMENT ON COLUMN "notifications"."priority" IS 'low | normal | high | urgent';
COMMENT ON COLUMN "notifications"."data" IS 'Additional JSON data for the notification';
