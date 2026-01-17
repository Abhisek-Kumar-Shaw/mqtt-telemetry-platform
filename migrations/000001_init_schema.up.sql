-- ============================================
-- Next Gen IoT Platform - Multi-Tenant Schema
-- Author: Abhisek Kumar Shaw
-- Date: 2025-12-08
-- Purpose: Hierarchical HVAC Climate Control System
-- Hierarchy: Customer → State → Location → Gateway → Optimizer
-- ============================================

CREATE EXTENSION IF NOT EXISTS timescaledb CASCADE;

-- ============================================
-- STEP 1: HIERARCHY TABLES (Top to Bottom)
-- ============================================

-- Level 1: CUSTOMERS (Tenants)
CREATE TABLE customers (
    customer_id SERIAL PRIMARY KEY,
    customer_code VARCHAR(50) UNIQUE NOT NULL,
    customer_name VARCHAR(255) NOT NULL,
    industry VARCHAR(100),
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

-- Level 2: STATES
CREATE TABLE states (
    state_id SERIAL PRIMARY KEY,
    customer_id INTEGER NOT NULL,
    state_code VARCHAR(10) NOT NULL,
    state_name VARCHAR(100) NOT NULL,
    country VARCHAR(100) DEFAULT 'India',
    timezone VARCHAR(50) DEFAULT 'Asia/Kolkata',
    status VARCHAR(20) DEFAULT 'active',
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    
    CONSTRAINT fk_state_customer FOREIGN KEY (customer_id) 
        REFERENCES customers(customer_id) ON DELETE CASCADE,
    
    UNIQUE(customer_id, state_code)
);

CREATE INDEX idx_states_customer ON states(customer_id);
CREATE INDEX idx_states_code ON states(state_code);

-- Level 3: LOCATIONS (Cities/Sites)
CREATE TABLE locations (
    location_id SERIAL PRIMARY KEY,
    state_id INTEGER NOT NULL,
    location_code VARCHAR(50) NOT NULL,
    location_name VARCHAR(255) NOT NULL,
    address TEXT,
    city VARCHAR(100),
    postal_code VARCHAR(20),
    latitude DECIMAL(10, 8),
    longitude DECIMAL(11, 8),
    site_type VARCHAR(50),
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

-- Level 4: GATEWAYS (Main Devices)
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

-- Level 5: OPTIMIZERS (Sub-Devices)
CREATE TABLE optimizers (
    optimizer_id VARCHAR(50) PRIMARY KEY,
    gateway_id VARCHAR(50) NOT NULL,
    firmware_version VARCHAR(50),
    zone VARCHAR(50),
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

-- ============================================
-- STEP 2: TIME-SERIES TELEMETRY TABLES
-- ============================================

-- GATEWAY TELEMETRY (Power & Energy Metrics)
CREATE TABLE gateway_telemetry (
    time TIMESTAMPTZ NOT NULL,
    gateway_id VARCHAR(50) NOT NULL,
    
    kvah NUMERIC(10,2),
    kwh NUMERIC(10,2),
    power_factor NUMERIC(5,2),
    
    ph1_voltage NUMERIC(10,2),
    ph1_current NUMERIC(10,2),
    ph1_active_power NUMERIC(10,2),
    ph1_apparent_power NUMERIC(10,2),
    ph1_power_factor NUMERIC(5,2),
    
    ph2_voltage NUMERIC(10,2),
    ph2_current NUMERIC(10,2),
    ph2_active_power NUMERIC(10,2),
    ph2_apparent_power NUMERIC(10,2),
    ph2_power_factor NUMERIC(5,2),
    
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
    
    room_temperature NUMERIC(5,2),
    room_temp_voltage NUMERIC(10,6),
    coil_temperature NUMERIC(5,2),
    coil_temp_voltage NUMERIC(10,6),
    
    humidity NUMERIC(5,2),
    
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
-- STEP 3: AUTO-UPDATE TRIGGERS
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
-- STEP 4: COMPRESSION & RETENTION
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
