-- Enable UUID extension for PostgreSQL
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- 1. Customers Table (LINE Auth)
CREATE TABLE customers (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    line_user_id VARCHAR(255) UNIQUE NOT NULL,
    full_name VARCHAR(100) NOT NULL,
    phone VARCHAR(20)
);

-- 2. Staff Table (Google Auth)
CREATE TABLE staff (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    google_user_id VARCHAR(255) UNIQUE NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    full_name VARCHAR(100) NOT NULL,
    role VARCHAR(20) NOT NULL CHECK (role IN ('STAFF', 'ADMIN'))
);

-- 3. Room Types Table
CREATE TABLE room_types (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    capacity INT NOT NULL,
    hourly_rate INT NOT NULL
);

-- 4. Rooms Table (Physical Inventory)
CREATE TABLE rooms (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    room_type_id UUID NOT NULL REFERENCES room_types(id) ON DELETE RESTRICT,
    room_number VARCHAR(20) UNIQUE NOT NULL,
    status VARCHAR(20) DEFAULT 'AVAILABLE' CHECK (status IN ('AVAILABLE', 'MAINTENANCE'))
);

-- 5. Operating Hours Table
CREATE TABLE operating_hours (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    day_of_week INT NOT NULL CHECK (day_of_week BETWEEN 0 AND 6), -- 0=Sunday, 1=Monday, ..., 6=Saturday
    open_time TIME,  -- NULL indicates closed on this day
    close_time TIME, -- NULL indicates closed on this day
    is_closed BOOLEAN DEFAULT FALSE NOT NULL
);

-- 6. Time Slots Table
CREATE TABLE time_slots (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    start_time TIME NOT NULL,
    end_time TIME NOT NULL
);

-- 7. Reservations Table
CREATE TABLE reservations (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    customer_id UUID NOT NULL REFERENCES customers(id) ON DELETE CASCADE,
    staff_id UUID REFERENCES staff(id) ON DELETE SET NULL, -- Nullable if booked online
    room_id UUID NOT NULL REFERENCES rooms(id) ON DELETE RESTRICT,
    time_slot_id UUID NOT NULL REFERENCES time_slots(id) ON DELETE RESTRICT,
    reservation_date DATE NOT NULL,
    status VARCHAR(20) DEFAULT 'CONFIRMED' CHECK (status IN ('PENDING', 'CONFIRMED', 'CHECKED_IN', 'COMPLETED', 'CANCELLED')),
    total_price INT NOT NULL,
    original_reservation_id UUID REFERENCES reservations(id) ON DELETE SET NULL, -- Tracks re-booking history
    delete_after DATE NOT NULL
);

-- Automatic PDPA retention trigger: booking date + 5 years
CREATE OR REPLACE FUNCTION set_reservation_retention()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.delete_after IS NULL THEN
        NEW.delete_after := NEW.reservation_date + INTERVAL '5 years';
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_set_reservation_retention ON reservations;
CREATE TRIGGER trg_set_reservation_retention
BEFORE INSERT ON reservations
FOR EACH ROW
EXECUTE FUNCTION set_reservation_retention();

-- 8. Audit Logs Table (Append-Only)
CREATE TABLE audit_logs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID, -- References customer_id or staff_id
    user_type VARCHAR(20) CHECK (user_type IN ('CUSTOMER', 'STAFF')),
    action VARCHAR(100) NOT NULL,
    target_entity VARCHAR(50) DEFAULT '' NOT NULL,
    target_id UUID DEFAULT uuid_generate_v4() NOT NULL,

    -- Immutable audit log engine fields (Issue 3)
    shop_id UUID,
    record VARCHAR(100),
    record_id UUID,
    actor TEXT,
    before JSONB,
    after JSONB,
    source VARCHAR(255),
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP NOT NULL
);

-- Performance Indexes
CREATE INDEX idx_reservations_lookup ON reservations (reservation_date, room_id, status);
CREATE INDEX idx_operating_hours_day ON operating_hours (day_of_week);
CREATE INDEX idx_reservations_delete_after ON reservations (delete_after);

-- Data Dictionary personal data inventory markers (RR_DSG_5_Data_Dictionary §4)
COMMENT ON COLUMN customers.full_name IS 'personal_data: full name';
COMMENT ON COLUMN customers.phone IS 'personal_data: phone number';
COMMENT ON COLUMN customers.line_user_id IS 'personal_data: line provider subject';
COMMENT ON COLUMN staff.full_name IS 'personal_data: staff full name';
COMMENT ON COLUMN staff.email IS 'personal_data: staff email';
COMMENT ON COLUMN staff.google_user_id IS 'personal_data: google provider subject';
COMMENT ON COLUMN reservations.delete_after IS 'retention: booking date plus five years';
