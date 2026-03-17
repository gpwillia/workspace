-- Food Trailer Inspection System Database Schema
-- PostgreSQL Database Migration

-- Enable UUID extension for better primary keys (optional)
-- CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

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
    action VARCHAR(20) NOT NULL, -- 'create', 'update', 'delete'
    old_values JSONB,
    new_values JSONB,
    user_id INT REFERENCES users(id),
    user_ip VARCHAR(45),
    user_agent TEXT,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Settings table (app configuration)
CREATE TABLE IF NOT EXISTS app_settings (
    id SERIAL PRIMARY KEY,
    key VARCHAR(100) UNIQUE NOT NULL,
    value TEXT,
    data_type VARCHAR(20) DEFAULT 'string', -- string, number, boolean, json
    description TEXT,
    is_system BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Create indexes for performance
CREATE INDEX IF NOT EXISTS idx_inspections_inspector_id ON inspections(inspector_id);
CREATE INDEX IF NOT EXISTS idx_inspections_status ON inspections(status);
CREATE INDEX IF NOT EXISTS idx_inspections_created_at ON inspections(created_at);

CREATE INDEX IF NOT EXISTS idx_trailers_inspection_id ON trailers(inspection_id);
CREATE INDEX IF NOT EXISTS idx_trailers_trailer_number ON trailers(trailer_number);
CREATE INDEX IF NOT EXISTS idx_trailers_area_slot ON trailers(area, slot_number);

CREATE INDEX IF NOT EXISTS idx_temperature_readings_trailer_id ON temperature_readings(trailer_id);
CREATE INDEX IF NOT EXISTS idx_alerts_trailer_id ON alerts(trailer_id);
CREATE INDEX IF NOT EXISTS idx_alerts_inspection_id ON alerts(inspection_id);
CREATE INDEX IF NOT EXISTS idx_alerts_is_resolved ON alerts(is_resolved);

CREATE INDEX IF NOT EXISTS idx_audit_log_table_record ON audit_log(table_name, record_id);
CREATE INDEX IF NOT EXISTS idx_audit_log_user_id ON audit_log(user_id);
CREATE INDEX IF NOT EXISTS idx_audit_log_created_at ON audit_log(created_at);

-- Insert default settings
INSERT INTO app_settings (key, value, data_type, description, is_system) VALUES
    ('temp_variance_threshold', '10.0', 'number', 'Temperature variance threshold for alerts (degrees)', TRUE),
    ('low_gas_threshold', '0.25', 'number', 'Low gas level threshold (0.25 = 1/4 tank)', TRUE),
    ('rover_phone', '+1234567890', 'string', 'Phone number for SMS alerts', FALSE),
    ('sms_enabled', 'true', 'boolean', 'Enable SMS alert notifications', FALSE),
    ('gps_accuracy_threshold', '10.0', 'number', 'Minimum GPS accuracy in meters', TRUE),
    ('photo_max_size_mb', '10', 'number', 'Maximum photo upload size in MB', TRUE)
ON CONFLICT (key) DO NOTHING;

-- Insert test user (test/ShamrocK!)
-- Password hash for "ShamrocK!" using bcrypt cost 12
INSERT INTO users (username, email, password_hash, first_name, last_name, role) VALUES
    ('test', 'test@inspector.local', '$2a$12$LQv3c1yqBWVHxkd0LHAkCOYz6TtxMQJqhN8/LewmBxgxUX5K9gK1y', 'Test', 'Inspector', 'inspector')
ON CONFLICT (username) DO NOTHING;