CREATE EXTENSION IF NOT EXISTS btree_gist;

DROP TABLE IF EXISTS reservations CASCADE;
DROP TABLE IF EXISTS customers CASCADE;
DROP TABLE IF EXISTS rooms CASCADE;
DROP TABLE IF EXISTS room_types CASCADE;
DROP TABLE IF EXISTS shops CASCADE;

CREATE TABLE shops (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    slug VARCHAR(100) UNIQUE NOT NULL,
    name VARCHAR(255) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE room_types (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    shop_id UUID NOT NULL REFERENCES shops(id),
    name VARCHAR(100) NOT NULL,
    capacity INT NOT NULL DEFAULT 1,
    turnaround_minutes INT NOT NULL DEFAULT 15,
    hourly_rate_satang INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE rooms (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    shop_id UUID NOT NULL REFERENCES shops(id),
    room_type_id UUID NOT NULL REFERENCES room_types(id),
    name VARCHAR(100) NOT NULL,
    sort_order INT NOT NULL DEFAULT 0,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE customers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    shop_id UUID NOT NULL REFERENCES shops(id),
    line_user_id VARCHAR(255),
    name VARCHAR(255) NOT NULL,
    phone VARCHAR(50),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE reservations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    shop_id UUID NOT NULL REFERENCES shops(id),
    room_id UUID NOT NULL REFERENCES rooms(id),
    customer_id UUID REFERENCES customers(id),
    status VARCHAR(20) NOT NULL CHECK (status IN ('locked', 'confirmed', 'in_session', 'complete', 'cancelled')),
    
    slot_range TSRANGE NOT NULL,
    booked_start_time TIMESTAMPTZ NOT NULL,
    booked_end_time TIMESTAMPTZ NOT NULL,
    
    deposit_amount_satang INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT no_overlapping_reservations EXCLUDE USING gist (
        room_id WITH =,
        slot_range WITH &&
    ) WHERE (status IN ('locked', 'confirmed', 'in_session'))
);

ALTER TABLE reservations ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON reservations;
CREATE POLICY tenant_isolation ON reservations
    FOR ALL USING (shop_id = NULLIF(current_setting('app.current_shop_id', true), '')::uuid);
