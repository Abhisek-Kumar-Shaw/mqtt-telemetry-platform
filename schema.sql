-- ============================================
-- Next Gen IoT Platform - Multi-Tenant Schema
-- Author: Abhisek Kumar Shaw
-- Date: 2025-12-08
-- Purpose: Hierarchical HVAC Climate Control System
-- Hierarchy: Customer → State → Location → Gateway → Optimizer
-- ============================================

CREATE EXTENSION IF NOT EXISTS timescaledb CASCADE;

-- ============================================
-- STEP 1: DROP EXISTING TABLES
-- ============================================
DROP TABLE IF EXISTS optimizer_telemetry CASCADE;
DROP TABLE IF EXISTS gateway_telemetry CASCADE;
DROP TABLE IF EXISTS optimizers CASCADE;
DROP TABLE IF EXISTS gateways CASCADE;
DROP TABLE IF EXISTS locations CASCADE;
DROP TABLE IF EXISTS states CASCADE;
DROP TABLE IF EXISTS customers CASCADE;

-- ============================================
-- STEP 2: HIERARCHY TABLES (Top to Bottom)
-- ============================================

-- Level 1: CUSTOMERS (Tenants)
-- Examples: SBI, CCD, Dominos, McDonald's
CREATE TABLE customers (
    customer_id SERIAL PRIMARY KEY,
    customer_code VARCHAR(50) UNIQUE NOT NULL,      -- e.g., "SBI", "CCD", "DOMINOS"
    customer_name VARCHAR(255) NOT NULL,            -- e.g., "State Bank of India"
    industry VARCHAR(100),                          -- e.g., "Banking", "Food & Beverage"
    contact_person VARCHAR(255),
    contact_email VARCHAR(255),
    contact_phone VARCHAR(20),
    status VARCHAR(20) DEFAULT 'active' CHECK (status IN ('active', 'inactive', 'suspended')),
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_customers_code ON customers(customer_code);
CREATE INDEX idx_customers_status ON customers(status);

COMMENT ON TABLE customers IS 'Top-level tenants (SBI, CCD, Dominos, etc.)';

-- Level 2: STATES
-- Examples: Haryana, Maharashtra, Bihar
CREATE TABLE states (
    state_id SERIAL PRIMARY KEY,
    customer_id INTEGER NOT NULL,
    state_code VARCHAR(10) NOT NULL,                -- e.g., "HR", "MH", "BR"
    state_name VARCHAR(100) NOT NULL,               -- e.g., "Haryana", "Maharashtra"
    country VARCHAR(100) DEFAULT 'India',
    timezone VARCHAR(50) DEFAULT 'Asia/Kolkata',
    status VARCHAR(20) DEFAULT 'active',
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    
    CONSTRAINT fk_state_customer FOREIGN KEY (customer_id) 
        REFERENCES customers(customer_id) ON DELETE CASCADE,
    
    UNIQUE(customer_id, state_code)                 -- Same state can exist for different customers
);

CREATE INDEX idx_states_customer ON states(customer_id);
CREATE INDEX idx_states_code ON states(state_code);

COMMENT ON TABLE states IS 'States/Regions within each customer';

-- Level 3: LOCATIONS (Cities/Sites)
-- Examples: Gurugram, Mahendergarh, Sonipat
CREATE TABLE locations (
    location_id SERIAL PRIMARY KEY,
    state_id INTEGER NOT NULL,
    location_code VARCHAR(50) NOT NULL,             -- e.g., "GGN", "MNDG", "SNP"
    location_name VARCHAR(255) NOT NULL,            -- e.g., "Gurugram", "Mahendergarh"
    address TEXT,
    city VARCHAR(100),
    postal_code VARCHAR(20),
    latitude DECIMAL(10, 8),                        -- e.g., 28.4594965
    longitude DECIMAL(11, 8),                       -- e.g., 77. 0266383
    site_type VARCHAR(50),                          -- e.g., "Branch", "ATM", "Restaurant"
    status VARCHAR(20) DEFAULT 'active',
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    
    CONSTRAINT fk_location_state FOREIGN KEY (state_id) 
        REFERENCES states(state_id) ON DELETE CASCADE,
    
    UNIQUE(state_id, location_code)
);

CREATE INDEX idx_locations_state ON locations(state_id);
CREATE INDEX idx_locations_code ON locations(location_code);
CREATE INDEX idx_locations_coordinates ON locations(latitude, longitude);

COMMENT ON TABLE locations IS 'Physical sites/branches with GPS coordinates';

-- Level 4: GATEWAYS (Main Devices)
-- Examples: 860503071584405
CREATE TABLE gateways (
    gateway_id VARCHAR(50) PRIMARY KEY,
    location_id INTEGER NOT NULL,
    meter_id VARCHAR(50),
    firmware_version VARCHAR(50),
    installation_date DATE,
    status VARCHAR(20) DEFAULT 'active' 
        CHECK (status IN ('active', 'inactive', 'offline', 'error', 'maintenance')),
    last_seen TIMESTAMPTZ,
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    
    CONSTRAINT fk_gateway_location FOREIGN KEY (location_id) 
        REFERENCES locations(location_id) ON DELETE CASCADE
);

CREATE INDEX idx_gateways_location ON gateways(location_id);
CREATE INDEX idx_gateways_status ON gateways(status);
CREATE INDEX idx_gateways_meter_id ON gateways(meter_id);
CREATE INDEX idx_gateways_last_seen ON gateways(last_seen DESC);

COMMENT ON TABLE gateways IS 'Main HVAC gateway devices at each location';

-- Level 5: OPTIMIZERS (Sub-Devices)
-- Examples: NGCSE6F7A9F8C0
CREATE TABLE optimizers (
    optimizer_id VARCHAR(50) PRIMARY KEY,
    gateway_id VARCHAR(50) NOT NULL,
    firmware_version VARCHAR(50),
    zone VARCHAR(50),                               -- e.g., "Lobby", "Floor-1", "Meeting Room-A"
    status VARCHAR(20) DEFAULT 'active',
    last_seen TIMESTAMPTZ,
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    
    CONSTRAINT fk_optimizer_gateway FOREIGN KEY (gateway_id) 
        REFERENCES gateways(gateway_id) ON DELETE CASCADE
);

CREATE INDEX idx_optimizers_gateway ON optimizers(gateway_id);
CREATE INDEX idx_optimizers_status ON optimizers(status);
CREATE INDEX idx_optimizers_zone ON optimizers(zone);
CREATE INDEX idx_optimizers_last_seen ON optimizers(last_seen DESC);

COMMENT ON TABLE optimizers IS 'Climate optimizer sub-devices (9-10 per gateway)';

-- ============================================
-- STEP 3: TIME-SERIES TELEMETRY TABLES
-- ============================================

-- GATEWAY TELEMETRY (Power & Energy Metrics)
CREATE TABLE gateway_telemetry (
    time TIMESTAMPTZ NOT NULL,
    gateway_id VARCHAR(50) NOT NULL,
    
    -- Energy metrics
    kvah NUMERIC(10,2),
    kwh NUMERIC(10,2),
    power_factor NUMERIC(5,2),
    
    -- Phase 1
    ph1_voltage NUMERIC(10,2),
    ph1_current NUMERIC(10,2),
    ph1_active_power NUMERIC(10,2),
    ph1_apparent_power NUMERIC(10,2),
    ph1_power_factor NUMERIC(5,2),
    
    -- Phase 2
    ph2_voltage NUMERIC(10,2),
    ph2_current NUMERIC(10,2),
    ph2_active_power NUMERIC(10,2),
    ph2_apparent_power NUMERIC(10,2),
    ph2_power_factor NUMERIC(5,2),
    
    -- Phase 3
    ph3_voltage NUMERIC(10,2),
    ph3_current NUMERIC(10,2),
    ph3_active_power NUMERIC(10,2),
    ph3_apparent_power NUMERIC(10,2),
    ph3_power_factor NUMERIC(5,2),
    
    raw_data JSONB,
    
    CONSTRAINT fk_gateway_telemetry 
        FOREIGN KEY (gateway_id) 
        REFERENCES gateways(gateway_id) 
        ON DELETE CASCADE
);

SELECT create_hypertable('gateway_telemetry', 'time', 
    if_not_exists => TRUE,
    chunk_time_interval => INTERVAL '1 day'
);

CREATE INDEX idx_gt_gateway_time ON gateway_telemetry (gateway_id, time DESC);
CREATE INDEX idx_gt_time ON gateway_telemetry (time DESC);

-- OPTIMIZER TELEMETRY (Climate Metrics)
CREATE TABLE optimizer_telemetry (
    time TIMESTAMPTZ NOT NULL,
    optimizer_id VARCHAR(50) NOT NULL,
    
    -- Temperature
    room_temperature NUMERIC(5,2),
    room_temp_voltage NUMERIC(10,6),
    coil_temperature NUMERIC(5,2),
    coil_temp_voltage NUMERIC(10,6),
    
    -- Environmental
    humidity NUMERIC(5,2),
    
    -- Status
    ac_status VARCHAR(10),
    optimizer_mode VARCHAR(50),
    comp_status VARCHAR(20),
    
    raw_data JSONB,
    
    CONSTRAINT fk_optimizer_telemetry 
        FOREIGN KEY (optimizer_id) 
        REFERENCES optimizers(optimizer_id) 
        ON DELETE CASCADE
);

SELECT create_hypertable('optimizer_telemetry', 'time', 
    if_not_exists => TRUE,
    chunk_time_interval => INTERVAL '1 day'
);

CREATE INDEX idx_ot_optimizer_time ON optimizer_telemetry (optimizer_id, time DESC);
CREATE INDEX idx_ot_time ON optimizer_telemetry (time DESC);

-- ============================================
-- STEP 4: AUTO-UPDATE TRIGGERS
-- ============================================

CREATE OR REPLACE FUNCTION update_gateway_last_seen()
RETURNS TRIGGER AS $$
BEGIN
    UPDATE gateways 
    SET last_seen = NEW.time, updated_at = NOW()
    WHERE gateway_id = NEW.gateway_id;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_gateway_last_seen
    AFTER INSERT ON gateway_telemetry
    FOR EACH ROW
    EXECUTE FUNCTION update_gateway_last_seen();

CREATE OR REPLACE FUNCTION update_optimizer_last_seen()
RETURNS TRIGGER AS $$
BEGIN
    UPDATE optimizers 
    SET last_seen = NEW.time, updated_at = NOW()
    WHERE optimizer_id = NEW.optimizer_id;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_optimizer_last_seen
    AFTER INSERT ON optimizer_telemetry
    FOR EACH ROW
    EXECUTE FUNCTION update_optimizer_last_seen();

CREATE OR REPLACE FUNCTION update_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_customers_updated BEFORE UPDATE ON customers FOR EACH ROW EXECUTE FUNCTION update_updated_at();
CREATE TRIGGER trigger_states_updated BEFORE UPDATE ON states FOR EACH ROW EXECUTE FUNCTION update_updated_at();
CREATE TRIGGER trigger_locations_updated BEFORE UPDATE ON locations FOR EACH ROW EXECUTE FUNCTION update_updated_at();
CREATE TRIGGER trigger_gateways_updated BEFORE UPDATE ON gateways FOR EACH ROW EXECUTE FUNCTION update_updated_at();
CREATE TRIGGER trigger_optimizers_updated BEFORE UPDATE ON optimizers FOR EACH ROW EXECUTE FUNCTION update_updated_at();

-- ============================================
-- STEP 5: COMPRESSION & RETENTION
-- ============================================

ALTER TABLE gateway_telemetry SET (
    timescaledb.compress,
    timescaledb.compress_segmentby = 'gateway_id',
    timescaledb.compress_orderby = 'time DESC'
);

ALTER TABLE optimizer_telemetry SET (
    timescaledb.compress,
    timescaledb.compress_segmentby = 'optimizer_id',
    timescaledb.compress_orderby = 'time DESC'
);

SELECT add_compression_policy('gateway_telemetry', INTERVAL '7 days', if_not_exists => TRUE);
SELECT add_compression_policy('optimizer_telemetry', INTERVAL '7 days', if_not_exists => TRUE);
SELECT add_retention_policy('gateway_telemetry', INTERVAL '180 days', if_not_exists => TRUE);
SELECT add_retention_policy('optimizer_telemetry', INTERVAL '180 days', if_not_exists => TRUE);

-- ============================================
-- STEP 6: SAMPLE DATA
-- ============================================

-- Customer 1: SBI
INSERT INTO customers (customer_code, customer_name, industry, contact_email)
VALUES ('SBI', 'State Bank of India', 'Banking', 'contact@sbi.co.in')
ON CONFLICT (customer_code) DO NOTHING;

-- Customer 2: CCD
INSERT INTO customers (customer_code, customer_name, industry, contact_email)
VALUES ('CCD', 'Cafe Coffee Day', 'Food & Beverage', 'info@cafecoffeeday.com')
ON CONFLICT (customer_code) DO NOTHING;

-- Customer 3: Dominos
INSERT INTO customers (customer_code, customer_name, industry, contact_email)
VALUES ('DOMINOS', 'Dominos Pizza India', 'Food & Beverage', 'support@dominos.co.in')
ON CONFLICT (customer_code) DO NOTHING;

-- States for SBI
INSERT INTO states (customer_id, state_code, state_name)
SELECT customer_id, 'HR', 'Haryana' FROM customers WHERE customer_code = 'SBI'
ON CONFLICT DO NOTHING;

INSERT INTO states (customer_id, state_code, state_name)
SELECT customer_id, 'MH', 'Maharashtra' FROM customers WHERE customer_code = 'SBI'
ON CONFLICT DO NOTHING;

INSERT INTO states (customer_id, state_code, state_name)
SELECT customer_id, 'BR', 'Bihar' FROM customers WHERE customer_code = 'SBI'
ON CONFLICT DO NOTHING;

-- Locations in Haryana (for SBI)
INSERT INTO locations (state_id, location_code, location_name, city, latitude, longitude, site_type)
SELECT s.state_id, 'GGN', 'Gurugram Branch', 'Gurugram', 28.4594965, 77.0266383, 'Branch'
FROM states s
JOIN customers c ON s.customer_id = c.customer_id
WHERE c.customer_code = 'SBI' AND s.state_code = 'HR'
ON CONFLICT DO NOTHING;

INSERT INTO locations (state_id, location_code, location_name, city, latitude, longitude, site_type)
SELECT s.state_id, 'MNDG', 'Mahendergarh Branch', 'Mahendergarh', 28.2833, 76.1500, 'Branch'
FROM states s
JOIN customers c ON s. customer_id = c.customer_id
WHERE c.customer_code = 'SBI' AND s.state_code = 'HR'
ON CONFLICT DO NOTHING;

INSERT INTO locations (state_id, location_code, location_name, city, latitude, longitude, site_type)
SELECT s. state_id, 'SNP', 'Sonipat Branch', 'Sonipat', 28.9945, 77.0150, 'Branch'
FROM states s
JOIN customers c ON s. customer_id = c.customer_id
WHERE c.customer_code = 'SBI' AND s.state_code = 'HR'
ON CONFLICT DO NOTHING;

-- Gateway in Gurugram
INSERT INTO gateways (gateway_id, location_id, meter_id, firmware_version)
SELECT '860503071584405', l.location_id, '540640004996', 'NG.1.4G.2.4.0'
FROM locations l
WHERE l.location_code = 'GGN'
ON CONFLICT (gateway_id) DO NOTHING;

-- Optimizer for Gateway
INSERT INTO optimizers (optimizer_id, gateway_id, firmware_version, zone)
VALUES ('NGCSE6F7A9F8C0', '860503071584405', 'N.I.S.2.2.4', 'Main Hall')
ON CONFLICT (optimizer_id) DO NOTHING;

-- Sample Telemetry
INSERT INTO gateway_telemetry (time, gateway_id, kvah, kwh, power_factor, ph1_voltage, ph1_current)
VALUES (NOW(), '860503071584405', 218.80, 201.99, 0.92, 242.25, 5.5);

INSERT INTO optimizer_telemetry (time, optimizer_id, room_temperature, humidity, ac_status, optimizer_mode)
VALUES (NOW(), 'NGCSE6F7A9F8C0', 18.7, 52.70, 'OFF', 'NON-OPTIMIZATION');

-- ============================================
-- STEP 7: USEFUL VIEWS
-- ============================================

-- Complete Hierarchy View
CREATE OR REPLACE VIEW v_device_hierarchy AS
SELECT 
    c.customer_code,
    c.customer_name,
    s.state_name,
    l.location_name,
    l.city,
    l.latitude,
    l.longitude,
    g.gateway_id,
    g.meter_id,
    g.status as gateway_status,
    g. last_seen as gateway_last_seen,
    COUNT(o.optimizer_id) as optimizer_count
FROM customers c
JOIN states s ON c.customer_id = s. customer_id
JOIN locations l ON s.state_id = l.state_id
JOIN gateways g ON l.location_id = g.location_id
LEFT JOIN optimizers o ON g.gateway_id = o.gateway_id
GROUP BY c.customer_code, c.customer_name, s.state_name, l.location_name, 
         l.city, l. latitude, l.longitude, g. gateway_id, g.meter_id, 
         g.status, g. last_seen;

-- Latest Telemetry with Full Context
CREATE OR REPLACE VIEW v_latest_telemetry_full AS
SELECT DISTINCT ON (o.optimizer_id)
    c.customer_code,
    c.customer_name,
    s.state_name,
    l.location_name,
    l.city,
    g.gateway_id,
    o.optimizer_id,
    o.zone,
    ot.room_temperature,
    ot. humidity,
    ot.ac_status,
    ot. optimizer_mode,
    gt.kvah,
    gt.kwh,
    gt.ph1_voltage,
    ot.time as last_reading_time
FROM customers c
JOIN states s ON c.customer_id = s. customer_id
JOIN locations l ON s.state_id = l. state_id
JOIN gateways g ON l.location_id = g.location_id
JOIN optimizers o ON g.gateway_id = o.gateway_id
LEFT JOIN optimizer_telemetry ot ON o.optimizer_id = ot.optimizer_id
LEFT JOIN gateway_telemetry gt ON g.gateway_id = gt. gateway_id
ORDER BY o. optimizer_id, ot.time DESC NULLS LAST;

-- Customer Dashboard Summary
CREATE OR REPLACE VIEW v_customer_dashboard AS
SELECT 
    c.customer_code,
    c.customer_name,
    COUNT(DISTINCT s.state_id) as total_states,
    COUNT(DISTINCT l.location_id) as total_locations,
    COUNT(DISTINCT g.gateway_id) as total_gateways,
    COUNT(DISTINCT o.optimizer_id) as total_optimizers,
    COUNT(DISTINCT CASE WHEN g.status = 'active' THEN g.gateway_id END) as active_gateways,
    MAX(g.last_seen) as last_device_activity
FROM customers c
LEFT JOIN states s ON c.customer_id = s.customer_id
LEFT JOIN locations l ON s.state_id = l.state_id
LEFT JOIN gateways g ON l.location_id = g. location_id
LEFT JOIN optimizers o ON g.gateway_id = o.gateway_id
GROUP BY c.customer_code, c. customer_name;

COMMENT ON VIEW v_device_hierarchy IS 'Complete device hierarchy from customer to optimizer';
COMMENT ON VIEW v_latest_telemetry_full IS 'Latest telemetry with full context (customer, state, location)';
COMMENT ON VIEW v_customer_dashboard IS 'Summary metrics per customer';

