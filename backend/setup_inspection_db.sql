-- Food Trailer Inspection System Database Setup
-- Run this to create all necessary tables

-- Users table (for inspector authentication)
CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL,
    email VARCHAR(255) UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    first_name VARCHAR(100),
    last_name VARCHAR(100),
    phone VARCHAR(20),
    role VARCHAR(20) DEFAULT 'inspector', -- inspector, admin, supervisor
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Inspections table (main inspection sessions)
CREATE TABLE IF NOT EXISTS inspections (
    id SERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    inspector_id INT REFERENCES users(id) ON DELETE CASCADE,
    status VARCHAR(20) DEFAULT 'draft', -- draft, submitted, reviewed, approved
    route_type VARCHAR(50), -- morning_route, evening_route, special_inspection
    total_trailers INT DEFAULT 0,
    alert_count INT DEFAULT 0,
    notes TEXT,
    created_at TIMESTAMP DEFAULT NOW(),
    submitted_at TIMESTAMP,
    reviewed_at TIMESTAMP,
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Trailers table (trailer inspection records)
CREATE TABLE IF NOT EXISTS trailers (
    id SERIAL PRIMARY KEY,
    inspection_id INT REFERENCES inspections(id) ON DELETE CASCADE,
    trailer_number VARCHAR(50) NOT NULL,
    area VARCHAR(50) NOT NULL, -- PAD, MP, etc.
    slot_number INT,
    gas_level VARCHAR(20) NOT NULL, -- Full, 3/4, 1/2, 1/4, Empty
    gas_level_numeric DECIMAL(3,2), -- 1.00, 0.75, 0.50, 0.25, 0.00
    notes TEXT,
    photo_url VARCHAR(500),
    photo_filename VARCHAR(255),
    gps_latitude DECIMAL(10, 8),
    gps_longitude DECIMAL(11, 8),
    gps_accuracy DECIMAL(8, 2),
    maps_link VARCHAR(500),
    capture_method VARCHAR(20) DEFAULT 'manual', -- manual, gps, fallback
    has_alerts BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    
    -- Ensure trailer number is unique within an inspection
    UNIQUE(inspection_id, trailer_number)
);

-- Temperature readings table (compartment data)
CREATE TABLE IF NOT EXISTS temperature_readings (
    id SERIAL PRIMARY KEY,
    trailer_id INT REFERENCES trailers(id) ON DELETE CASCADE,
    compartment_number INT NOT NULL DEFAULT 1,
    setpoint_temp DECIMAL(5, 2), -- Target temperature
    actual_temp DECIMAL(5, 2),   -- Measured temperature
    temp_variance DECIMAL(5, 2), -- Calculated variance (actual - setpoint)
    is_within_range BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Alerts table (business rule violations)
CREATE TABLE IF NOT EXISTS alerts (
    id SERIAL PRIMARY KEY,
    trailer_id INT REFERENCES trailers(id) ON DELETE CASCADE,
    inspection_id INT REFERENCES inspections(id) ON DELETE CASCADE,
    alert_type VARCHAR(50) NOT NULL, -- 'high_temp', 'low_temp', 'low_gas', 'missing_data'
    severity VARCHAR(20) NOT NULL,   -- 'high', 'medium', 'low'
    title VARCHAR(255) NOT NULL,     -- "High Temp", "Low Gas"
    message TEXT NOT NULL,           -- "Trailer TR-101 Comp 1"
    compartment_number INT,          -- NULL for gas alerts
    trigger_value DECIMAL(8, 2),     -- The value that triggered the alert
    threshold_value DECIMAL(8, 2),   -- The threshold that was exceeded
    is_resolved BOOLEAN DEFAULT FALSE,
    is_acknowledged BOOLEAN DEFAULT FALSE,
    resolved_at TIMESTAMP,
    acknowledged_at TIMESTAMP,
    sms_sent BOOLEAN DEFAULT FALSE,
    sms_sent_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Audit log table (track all data changes)
CREATE TABLE IF NOT EXISTS audit_log (
    id SERIAL PRIMARY KEY,
    table_name VARCHAR(50) NOT NULL,
    record_id INT NOT NULL,
    action VARCHAR(20) NOT NULL, -- INSERT, UPDATE, DELETE
    old_values JSONB,
    new_values JSONB,
    user_id INT REFERENCES users(id),
    created_at TIMESTAMP DEFAULT NOW()
);

-- Insert test user for development
INSERT INTO users (username, email, password_hash, first_name, last_name, role) VALUES 
('test', 'test@foodtrailer.com', '$2a$10$8K1p/a0dURXAMCGRVOqN4OJ3V5V5xvyqq6x5V5V5V5V5V5V5V5V5V5', 'Test', 'Inspector', 'inspector')
ON CONFLICT (username) DO NOTHING;

-- Create indexes for better performance
CREATE INDEX IF NOT EXISTS idx_inspections_inspector ON inspections(inspector_id);
CREATE INDEX IF NOT EXISTS idx_inspections_status ON inspections(status);
CREATE INDEX IF NOT EXISTS idx_trailers_inspection ON trailers(inspection_id);
CREATE INDEX IF NOT EXISTS idx_alerts_trailer ON alerts(trailer_id);
CREATE INDEX IF NOT EXISTS idx_alerts_inspection ON alerts(inspection_id);
CREATE INDEX IF NOT EXISTS idx_temperature_readings_trailer ON temperature_readings(trailer_id);

COMMIT;