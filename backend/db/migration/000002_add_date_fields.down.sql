-- Remove start_date and end_date fields from on_duty_requests table
ALTER TABLE "on_duty_requests" 
DROP COLUMN "start_date",
DROP COLUMN "end_date";

-- Remove start_date and end_date fields from leave_requests table
ALTER TABLE "leave_requests" 
DROP COLUMN "start_date",
DROP COLUMN "end_date";
