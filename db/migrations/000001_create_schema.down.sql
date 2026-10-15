-- Drop indexes
DROP INDEX IF EXISTS idx_reservations_delete_after;
DROP INDEX IF EXISTS idx_operating_hours_day;
DROP INDEX IF EXISTS idx_reservations_lookup;

-- Drop triggers & functions
DROP TRIGGER IF EXISTS trg_set_reservation_retention ON reservations;
DROP FUNCTION IF EXISTS set_reservation_retention();

-- Drop tables in reverse dependency order
DROP TABLE IF EXISTS audit_logs CASCADE;
DROP TABLE IF EXISTS reservations CASCADE;
DROP TABLE IF EXISTS time_slots CASCADE;
DROP TABLE IF EXISTS operating_hours CASCADE;
DROP TABLE IF EXISTS rooms CASCADE;
DROP TABLE IF EXISTS room_types CASCADE;
DROP TABLE IF EXISTS staff CASCADE;
DROP TABLE IF EXISTS customers CASCADE;
