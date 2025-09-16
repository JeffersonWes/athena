-- Add start_date and end_date fields to on_duty_requests table
ALTER TABLE "on_duty_requests" 
ADD COLUMN "start_date" date NOT NULL DEFAULT CURRENT_DATE,
ADD COLUMN "end_date" date NOT NULL DEFAULT CURRENT_DATE;

-- Add start_date and end_date fields to leave_requests table
ALTER TABLE "leave_requests" 
ADD COLUMN "start_date" date NOT NULL DEFAULT CURRENT_DATE,
ADD COLUMN "end_date" date NOT NULL DEFAULT CURRENT_DATE;

-- Update existing records to have meaningful default dates
-- For on_duty_requests: set start_date to created_at date, end_date to same day
UPDATE "on_duty_requests" 
SET "start_date" = DATE("created_at"), 
    "end_date" = DATE("created_at");

-- For leave_requests: set start_date to created_at date, end_date to same day
UPDATE "leave_requests" 
SET "start_date" = DATE("created_at"), 
    "end_date" = DATE("created_at");

-- Add comments for clarity
COMMENT ON COLUMN "on_duty_requests"."start_date" IS 'Start date of the on-duty period';
COMMENT ON COLUMN "on_duty_requests"."end_date" IS 'End date of the on-duty period';
COMMENT ON COLUMN "leave_requests"."start_date" IS 'Start date of the leave period';
COMMENT ON COLUMN "leave_requests"."end_date" IS 'End date of the leave period';
