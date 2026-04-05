-- ============================================
-- Next Gen IoT Platform - Multi-Tenant Schema v2.0
-- Author:  Abhisek Kumar Shaw
-- Date: 2025-01-19
-- Hierarchy:  Organization → State → Location → Gateway → Meter/Optimizer
-- Telemetry:  Meter 1Phase | Meter 3Phase (Phase + Total) | Gateway | Optimizer
-- ============================================

CREATE EXTENSION IF NOT EXISTS timescaledb CASCADE;

-- ============================================
-- DROP EXISTING TABLES (Clean slate)
-- ============================================
DROP TABLE IF EXISTS optimizer_telemetry CASCADE;
DROP TABLE IF EXISTS gateway_telemetry CASCADE;
DROP TABLE IF EXISTS meter_telemetry_schneider_total CASCADE;
DROP TABLE IF EXISTS meter_telemetry_schneider_phase CASCADE;
DROP TABLE IF EXISTS meter_telemetry_main_total CASCADE;
DROP TABLE IF EXISTS meter_telemetry_main_phase CASCADE;
DROP TABLE IF EXISTS meter_telemetry_3phase_total CASCADE;
DROP TABLE IF EXISTS meter_telemetry_3phase_phase CASCADE;
DROP TABLE IF EXISTS meter_telemetry_1phase CASCADE;
DROP TABLE IF EXISTS optimizers CASCADE;
DROP TABLE IF EXISTS meters CASCADE;
DROP TABLE IF EXISTS gateways CASCADE;
DROP TABLE IF EXISTS locations CASCADE;
DROP TABLE IF EXISTS states CASCADE;
DROP TABLE IF EXISTS organizations CASCADE;

-- ============================================
-- STEP 1: ORGANIZATION (Multi-tenant root)
-- ============================================
CREATE TABLE organizations (
    organization_id SERIAL PRIMARY KEY,
    organization_code VARCHAR(50) UNIQUE NOT NULL,
    organization_name VARCHAR(255) NOT NULL,
    industry VARCHAR(100),
    contact_person VARCHAR(255),
    contact_email VARCHAR(255),
    contact_phone VARCHAR(20),
    status VARCHAR(20) DEFAULT 'active' CHECK (status IN ('active', 'inactive', 'suspended')),
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_organizations_code ON organizations(organization_code);
CREATE INDEX idx_organizations_status ON organizations(status);

-- ============================================
-- STEP 2: STATE (Regional division)
-- ============================================
CREATE TABLE states (
    state_id SERIAL PRIMARY KEY,
    organization_id INTEGER NOT NULL,
    state_code VARCHAR(10) NOT NULL,
    state_name VARCHAR(100) NOT NULL,
    country VARCHAR(100) DEFAULT 'India',
    timezone VARCHAR(50) DEFAULT 'Asia/Kolkata',
    status VARCHAR(20) DEFAULT 'active',
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    
    CONSTRAINT fk_state_organization FOREIGN KEY (organization_id) 
        REFERENCES organizations(organization_id) ON DELETE CASCADE,
    
    UNIQUE(organization_id, state_code)
);

CREATE INDEX idx_states_organization ON states(organization_id);
CREATE INDEX idx_states_code ON states(state_code);

-- ============================================
-- STEP 3: LOCATION (Physical sites)
-- ============================================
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

-- ============================================
-- STEP 4: GATEWAY (Main device)
-- ============================================
CREATE TABLE gateways (
    gateway_id VARCHAR(50) PRIMARY KEY,
    location_id INTEGER NOT NULL,
    gateway_code VARCHAR(50),
    gateway_name VARCHAR(255),
    firmware_version VARCHAR(50),
    hardware_model VARCHAR(100),
    installation_date DATE,
    status VARCHAR(20) DEFAULT 'active' CHECK (status IN ('active', 'inactive', 'offline', 'error', 'maintenance')),
    last_seen TIMESTAMPTZ,
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    
    CONSTRAINT fk_gateway_location FOREIGN KEY (location_id) 
        REFERENCES locations(location_id) ON DELETE CASCADE
);

CREATE INDEX idx_gateways_location ON gateways(location_id);
CREATE INDEX idx_gateways_status ON gateways(status);
CREATE INDEX idx_gateways_last_seen ON gateways(last_seen DESC);

-- ============================================
-- STEP 5: METER (Energy measurement device)
-- ============================================
CREATE TABLE meters (
    meter_id BIGINT PRIMARY KEY,
    gateway_id VARCHAR(50) NOT NULL,
    optimizer_id VARCHAR(50),
    meter_type INTEGER NOT NULL CHECK (meter_type IN (0, 1, 2, 3)),
    meter_code VARCHAR(50),
    meter_name VARCHAR(255),
    meter_model VARCHAR(100),
    substation_id INTEGER,
    installation_date DATE,
    status VARCHAR(20) DEFAULT 'active' CHECK (status IN ('active', 'inactive', 'offline', 'error')),
    last_seen TIMESTAMPTZ,
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    
    CONSTRAINT fk_meter_gateway FOREIGN KEY (gateway_id) 
        REFERENCES gateways(gateway_id) ON DELETE CASCADE,
    
    UNIQUE(gateway_id, meter_id)
);

CREATE INDEX idx_meters_gateway ON meters(gateway_id);
CREATE INDEX idx_meters_type ON meters(meter_type);
CREATE INDEX idx_meters_status ON meters(status);
CREATE INDEX idx_meters_optimizer_id ON meters(optimizer_id);


-- ============================================
-- STEP 6: OPTIMIZER (Climate control device)
-- ============================================
CREATE TABLE optimizers (
    optimizer_id VARCHAR(50) PRIMARY KEY,
    gateway_id VARCHAR(50) NOT NULL,
    optimizer_code VARCHAR(50),
    optimizer_name VARCHAR(255),
    firmware_version VARCHAR(50),
    zone VARCHAR(50),
    status VARCHAR(20) DEFAULT 'active' CHECK (status IN ('active', 'inactive', 'offline', 'error')),
    last_seen TIMESTAMPTZ,
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    
    CONSTRAINT fk_optimizer_gateway FOREIGN KEY (gateway_id) 
        REFERENCES gateways(gateway_id) ON DELETE CASCADE
);

CREATE INDEX idx_optimizers_gateway ON optimizers(gateway_id);
CREATE INDEX idx_optimizers_status ON optimizers(status);

-- ============================================
-- STEP 7: GATEWAY_TELEMETRY (Time-series)
-- ============================================
CREATE TABLE gateway_telemetry (
    time BIGINT NOT NULL,
    gateway_id VARCHAR(50) NOT NULL,
    location_id INTEGER,
    state_id INTEGER,
    organization_id INTEGER,
    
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
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    CONSTRAINT fk_gateway_telemetry FOREIGN KEY (gateway_id) 
        REFERENCES gateways(gateway_id) ON DELETE CASCADE
);

SELECT create_hypertable('gateway_telemetry', 'time', if_not_exists => TRUE, chunk_time_interval => 86400000);

CREATE INDEX idx_gt_gateway_time ON gateway_telemetry(gateway_id, time DESC);
CREATE INDEX idx_gt_location_time ON gateway_telemetry(location_id, time DESC);
CREATE INDEX idx_gt_state_time ON gateway_telemetry(state_id, time DESC);
CREATE INDEX idx_gt_org_time ON gateway_telemetry(organization_id, time DESC);

-- ============================================
-- STEP 8: METER_TELEMETRY_1PHASE (Time-series)
-- ============================================
CREATE TABLE meter_telemetry_1phase (
    time TIMESTAMPTZ NOT NULL,
    meter_id BIGINT NOT NULL,
    gateway_id VARCHAR(50),
    location_id INTEGER,
    state_id INTEGER,
    organization_id INTEGER,
    
    voltage NUMERIC(10,3),
    current NUMERIC(10,3),
    power_factor NUMERIC(5,3),
    active_power NUMERIC(15,3),
    apparent_power NUMERIC(15,3),
    energy_kwh NUMERIC(18,6),
    energy_kvah NUMERIC(18,6),
    demand_active NUMERIC(15,3),
    demand_reactive NUMERIC(15,3),
    demand_apparent NUMERIC(15,3),
    
    raw_data JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    CONSTRAINT fk_meter_1phase_meter FOREIGN KEY (meter_id) 
        REFERENCES meters(meter_id) ON DELETE CASCADE
);

SELECT create_hypertable('meter_telemetry_1phase', 'time', if_not_exists => TRUE, chunk_time_interval => 86400000);

CREATE UNIQUE INDEX uq_m1_meter_time ON meter_telemetry_1phase(meter_id, time);
CREATE INDEX idx_m1_meter_time ON meter_telemetry_1phase(meter_id, time DESC);
CREATE INDEX idx_m1_location_time ON meter_telemetry_1phase(location_id, time DESC);
CREATE INDEX idx_m1_org_time ON meter_telemetry_1phase(organization_id, time DESC);

-- ============================================
-- STEP 9: METER_TELEMETRY_3PHASE_PHASE (Time-series)
-- ============================================
CREATE TABLE meter_telemetry_3phase_phase (
    time TIMESTAMPTZ NOT NULL,
    meter_id BIGINT NOT NULL,
    gateway_id VARCHAR(50),
    location_id INTEGER,
    state_id INTEGER,
    organization_id INTEGER,
    phase VARCHAR(2) NOT NULL CHECK (phase IN ('L1', 'L2', 'L3')),
    
    voltage NUMERIC(10,3),
    current NUMERIC(10,3),
    power_factor NUMERIC(5,3),
    active_power NUMERIC(15,3),
    apparent_power NUMERIC(15,3),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    CONSTRAINT fk_meter_3p_phase_meter FOREIGN KEY (meter_id) 
        REFERENCES meters(meter_id) ON DELETE CASCADE
);

SELECT create_hypertable('meter_telemetry_3phase_phase', 'time', if_not_exists => TRUE, chunk_time_interval => 86400000);

CREATE UNIQUE INDEX uq_m3p_meter_phase_time ON meter_telemetry_3phase_phase(meter_id, phase, time);
CREATE INDEX idx_m3p_meter_phase_time ON meter_telemetry_3phase_phase(meter_id, phase, time DESC);
CREATE INDEX idx_m3p_location_time ON meter_telemetry_3phase_phase(location_id, time DESC);
CREATE INDEX idx_m3p_org_time ON meter_telemetry_3phase_phase(organization_id, time DESC);

-- ============================================
-- STEP 10: METER_TELEMETRY_3PHASE_TOTAL (Time-series)
-- ============================================
CREATE TABLE meter_telemetry_3phase_total (
    time TIMESTAMPTZ NOT NULL,
    meter_id BIGINT NOT NULL,
    gateway_id VARCHAR(50),
    location_id INTEGER,
    state_id INTEGER,
    organization_id INTEGER,
    
    avg_voltage NUMERIC(10,3),
    avg_current NUMERIC(10,3),
    avg_power_factor NUMERIC(5,3),
    frequency NUMERIC(6,2),
    energy_kwh NUMERIC(18,6),
    energy_kvah NUMERIC(18,6),
    demand_active NUMERIC(15,3),
    demand_reactive NUMERIC(15,3),
    demand_apparent NUMERIC(15,3),
    
    raw_data JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    CONSTRAINT fk_meter_3p_total_meter FOREIGN KEY (meter_id) 
        REFERENCES meters(meter_id) ON DELETE CASCADE
);

SELECT create_hypertable('meter_telemetry_3phase_total', 'time', if_not_exists => TRUE, chunk_time_interval => 86400000);

CREATE UNIQUE INDEX uq_m3t_meter_time ON meter_telemetry_3phase_total(meter_id, time);
CREATE INDEX idx_m3t_meter_time ON meter_telemetry_3phase_total(meter_id, time DESC);
CREATE INDEX idx_m3t_location_time ON meter_telemetry_3phase_total(location_id, time DESC);
CREATE INDEX idx_m3t_org_time ON meter_telemetry_3phase_total(organization_id, time DESC);

-- ============================================
-- STEP 10a: METER_TELEMETRY_MAIN_PHASE (Time-series)
-- ============================================
CREATE TABLE meter_telemetry_main_phase (
    time TIMESTAMPTZ NOT NULL,
    meter_id BIGINT NOT NULL,
    gateway_id VARCHAR(50),
    location_id INTEGER,
    state_id INTEGER,
    organization_id INTEGER,
    phase VARCHAR(2) NOT NULL CHECK (phase IN ('L1', 'L2', 'L3')),
    
    voltage NUMERIC(10,3),
    current NUMERIC(10,3),
    power_factor NUMERIC(5,3),
    active_power NUMERIC(15,3),
    apparent_power NUMERIC(15,3),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    CONSTRAINT fk_meter_main_phase_meter FOREIGN KEY (meter_id) 
        REFERENCES meters(meter_id) ON DELETE CASCADE
);

SELECT create_hypertable('meter_telemetry_main_phase', 'time', if_not_exists => TRUE, chunk_time_interval => 86400000);

CREATE UNIQUE INDEX uq_mm_meter_phase_time ON meter_telemetry_main_phase(meter_id, phase, time);
CREATE INDEX idx_mm_meter_phase_time ON meter_telemetry_main_phase(meter_id, phase, time DESC);
CREATE INDEX idx_mm_location_time ON meter_telemetry_main_phase(location_id, time DESC);
CREATE INDEX idx_mm_org_time ON meter_telemetry_main_phase(organization_id, time DESC);

-- ============================================
-- STEP 10b: METER_TELEMETRY_MAIN_TOTAL (Time-series)
-- ============================================
CREATE TABLE meter_telemetry_main_total (
    time TIMESTAMPTZ NOT NULL,
    meter_id BIGINT NOT NULL,
    gateway_id VARCHAR(50),
    location_id INTEGER,
    state_id INTEGER,
    organization_id INTEGER,
    
    avg_voltage NUMERIC(10,3),
    avg_current NUMERIC(10,3),
    avg_power_factor NUMERIC(5,3),
    frequency NUMERIC(6,2),
    energy_kwh NUMERIC(18,6),
    energy_kvah NUMERIC(18,6),
    demand_active NUMERIC(15,3),
    demand_reactive NUMERIC(15,3),
    demand_apparent NUMERIC(15,3),
    
    raw_data JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    CONSTRAINT fk_meter_main_total_meter FOREIGN KEY (meter_id) 
        REFERENCES meters(meter_id) ON DELETE CASCADE
);

SELECT create_hypertable('meter_telemetry_main_total', 'time', if_not_exists => TRUE, chunk_time_interval => 86400000);

CREATE UNIQUE INDEX uq_mmt_meter_time ON meter_telemetry_main_total(meter_id, time);
CREATE INDEX idx_mmt_meter_time ON meter_telemetry_main_total(meter_id, time DESC);
CREATE INDEX idx_mmt_location_time ON meter_telemetry_main_total(location_id, time DESC);
CREATE INDEX idx_mmt_org_time ON meter_telemetry_main_total(organization_id, time DESC);

-- ============================================
-- STEP 10c: METER_TELEMETRY_SCHNEIDER_PHASE (Time-series)
-- ============================================
CREATE TABLE meter_telemetry_schneider_phase (
    time TIMESTAMPTZ NOT NULL,
    meter_id BIGINT NOT NULL,
    gateway_id VARCHAR(50),
    location_id INTEGER,
    state_id INTEGER,
    organization_id INTEGER,
    phase VARCHAR(2) NOT NULL CHECK (phase IN ('L1', 'L2', 'L3')),
    
    voltage NUMERIC(10,3),
    current NUMERIC(10,3),
    active_power NUMERIC(15,3),
    power_factor NUMERIC(5,3),
    apparent_power NUMERIC(15,3),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    CONSTRAINT fk_meter_schneider_phase_meter FOREIGN KEY (meter_id) 
        REFERENCES meters(meter_id) ON DELETE CASCADE
);

SELECT create_hypertable('meter_telemetry_schneider_phase', 'time', if_not_exists => TRUE, chunk_time_interval => 86400000);

CREATE UNIQUE INDEX uq_ms_meter_phase_time ON meter_telemetry_schneider_phase(meter_id, phase, time);
CREATE INDEX idx_ms_meter_phase_time ON meter_telemetry_schneider_phase(meter_id, phase, time DESC);
CREATE INDEX idx_ms_location_time ON meter_telemetry_schneider_phase(location_id, time DESC);
CREATE INDEX idx_ms_org_time ON meter_telemetry_schneider_phase(organization_id, time DESC);

-- ============================================
-- STEP 10d: METER_TELEMETRY_SCHNEIDER_TOTAL (Time-series)
-- ============================================
CREATE TABLE meter_telemetry_schneider_total (
    time TIMESTAMPTZ NOT NULL,
    meter_id BIGINT NOT NULL,
    gateway_id VARCHAR(50),
    location_id INTEGER,
    state_id INTEGER,
    organization_id INTEGER,
    
    avg_power_factor NUMERIC(5,3),
    energy_kwh NUMERIC(18,6),
    energy_kvah NUMERIC(18,6),
    
    raw_data JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    CONSTRAINT fk_meter_schneider_total_meter FOREIGN KEY (meter_id) 
        REFERENCES meters(meter_id) ON DELETE CASCADE
);

SELECT create_hypertable('meter_telemetry_schneider_total', 'time', if_not_exists => TRUE, chunk_time_interval => 86400000);

CREATE UNIQUE INDEX uq_mst_meter_time ON meter_telemetry_schneider_total(meter_id, time);
CREATE INDEX idx_mst_meter_time ON meter_telemetry_schneider_total(meter_id, time DESC);
CREATE INDEX idx_mst_location_time ON meter_telemetry_schneider_total(location_id, time DESC);
CREATE INDEX idx_mst_org_time ON meter_telemetry_schneider_total(organization_id, time DESC);

-- ============================================
-- STEP 11: OPTIMIZER_TELEMETRY (Time-series)
-- ============================================
CREATE TABLE optimizer_telemetry (
    time BIGINT NOT NULL,
    optimizer_id VARCHAR(50) NOT NULL,
    gateway_id VARCHAR(50),
    location_id INTEGER,
    state_id INTEGER,
    organization_id INTEGER,
    
    room_temperature NUMERIC(5,2),
    room_temp_voltage NUMERIC(10,6),
    coil_temperature NUMERIC(5,2),
    coil_temp_voltage NUMERIC(10,6),
    humidity NUMERIC(5,2),
    
    ac_status VARCHAR(10),
    optimizer_mode VARCHAR(50),
    comp_status VARCHAR(20),
    
    raw_data JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    CONSTRAINT fk_optimizer_telemetry FOREIGN KEY (optimizer_id) 
        REFERENCES optimizers(optimizer_id) ON DELETE CASCADE
);

SELECT create_hypertable('optimizer_telemetry', 'time', if_not_exists => TRUE, chunk_time_interval => 86400000);

CREATE INDEX idx_ot_optimizer_time ON optimizer_telemetry(optimizer_id, time DESC);
CREATE INDEX idx_ot_location_time ON optimizer_telemetry(location_id, time DESC);
CREATE INDEX idx_ot_org_time ON optimizer_telemetry(organization_id, time DESC);

-- ============================================
-- GATEWAY BOOT STATUS (Gateway Lifecycle Management)
-- ============================================
CREATE TABLE gateway_boot_status (
    gateway_id VARCHAR(50) PRIMARY KEY,
    boot_count INT DEFAULT 1,
    last_boot_timestamp TIMESTAMPTZ DEFAULT NOW(),
    conf_sent_at TIMESTAMPTZ,
    conf_ack_received_at TIMESTAMPTZ,
    last_time_sync BIGINT,
    boot_status VARCHAR(20) DEFAULT 'BOOTED' 
        CHECK (boot_status IN ('BOOTED', 'CONF_SENT', 'CONF_ACKNOWLEDGED', 'SYNCED')),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    
    CONSTRAINT fk_gateway_boot_status FOREIGN KEY (gateway_id) 
        REFERENCES gateways(gateway_id) ON DELETE CASCADE
);

CREATE INDEX idx_gateway_boot_status_status ON gateway_boot_status(boot_status);
CREATE INDEX idx_gateway_boot_status_last_boot ON gateway_boot_status(last_boot_timestamp DESC);

-- ============================================
-- TRIGGERS:  Auto-update last_seen
-- ============================================
CREATE OR REPLACE FUNCTION update_gateway_last_seen()
RETURNS TRIGGER AS $$
BEGIN
    UPDATE gateways 
    SET last_seen = TO_TIMESTAMP(NEW.time), updated_at = NOW()
    WHERE gateway_id = NEW.gateway_id
      AND (last_seen IS NULL OR last_seen < TO_TIMESTAMP(NEW.time));
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_gateway_telemetry_last_seen
    AFTER INSERT ON gateway_telemetry
    FOR EACH ROW
    EXECUTE FUNCTION update_gateway_last_seen();

---

CREATE OR REPLACE FUNCTION update_meter_last_seen()
RETURNS TRIGGER AS $$
BEGIN
    UPDATE meters 
    SET last_seen = TO_TIMESTAMP(NEW.time), updated_at = NOW()
    WHERE meter_id = NEW.meter_id
      AND (last_seen IS NULL OR last_seen < TO_TIMESTAMP(NEW.time));
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_meter_1phase_last_seen
    AFTER INSERT ON meter_telemetry_1phase
    FOR EACH ROW
    EXECUTE FUNCTION update_meter_last_seen();

CREATE TRIGGER trigger_meter_3phase_phase_last_seen
    AFTER INSERT ON meter_telemetry_3phase_phase
    FOR EACH ROW
    EXECUTE FUNCTION update_meter_last_seen();

CREATE TRIGGER trigger_meter_3phase_total_last_seen
    AFTER INSERT ON meter_telemetry_3phase_total
    FOR EACH ROW
    EXECUTE FUNCTION update_meter_last_seen();

CREATE TRIGGER trigger_meter_main_phase_last_seen
    AFTER INSERT ON meter_telemetry_main_phase
    FOR EACH ROW
    EXECUTE FUNCTION update_meter_last_seen();

CREATE TRIGGER trigger_meter_main_total_last_seen
    AFTER INSERT ON meter_telemetry_main_total
    FOR EACH ROW
    EXECUTE FUNCTION update_meter_last_seen();

CREATE TRIGGER trigger_meter_schneider_phase_last_seen
    AFTER INSERT ON meter_telemetry_schneider_phase
    FOR EACH ROW
    EXECUTE FUNCTION update_meter_last_seen();

CREATE TRIGGER trigger_meter_schneider_total_last_seen
    AFTER INSERT ON meter_telemetry_schneider_total
    FOR EACH ROW
    EXECUTE FUNCTION update_meter_last_seen();

---

CREATE OR REPLACE FUNCTION update_optimizer_last_seen()
RETURNS TRIGGER AS $$
BEGIN
    UPDATE optimizers 
    SET last_seen = TO_TIMESTAMP(NEW.time), updated_at = NOW()
    WHERE optimizer_id = NEW.optimizer_id
      AND (last_seen IS NULL OR last_seen < TO_TIMESTAMP(NEW.time));
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION set_telemetry_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_gateway_telemetry_updated_at
    BEFORE UPDATE ON gateway_telemetry
    FOR EACH ROW
    EXECUTE FUNCTION set_telemetry_updated_at();

CREATE TRIGGER trigger_meter_1phase_updated_at
    BEFORE UPDATE ON meter_telemetry_1phase
    FOR EACH ROW
    EXECUTE FUNCTION set_telemetry_updated_at();

CREATE TRIGGER trigger_meter_3phase_phase_updated_at
    BEFORE UPDATE ON meter_telemetry_3phase_phase
    FOR EACH ROW
    EXECUTE FUNCTION set_telemetry_updated_at();

CREATE TRIGGER trigger_meter_3phase_total_updated_at
    BEFORE UPDATE ON meter_telemetry_3phase_total
    FOR EACH ROW
    EXECUTE FUNCTION set_telemetry_updated_at();

CREATE TRIGGER trigger_meter_main_phase_updated_at
    BEFORE UPDATE ON meter_telemetry_main_phase
    FOR EACH ROW
    EXECUTE FUNCTION set_telemetry_updated_at();

CREATE TRIGGER trigger_meter_main_total_updated_at
    BEFORE UPDATE ON meter_telemetry_main_total
    FOR EACH ROW
    EXECUTE FUNCTION set_telemetry_updated_at();

CREATE TRIGGER trigger_meter_schneider_phase_updated_at
    BEFORE UPDATE ON meter_telemetry_schneider_phase
    FOR EACH ROW
    EXECUTE FUNCTION set_telemetry_updated_at();

CREATE TRIGGER trigger_meter_schneider_total_updated_at
    BEFORE UPDATE ON meter_telemetry_schneider_total
    FOR EACH ROW
    EXECUTE FUNCTION set_telemetry_updated_at();

CREATE TRIGGER trigger_optimizer_telemetry_updated_at
    BEFORE UPDATE ON optimizer_telemetry
    FOR EACH ROW
    EXECUTE FUNCTION set_telemetry_updated_at();

CREATE TRIGGER trigger_optimizer_telemetry_last_seen
    AFTER INSERT ON optimizer_telemetry
    FOR EACH ROW
    EXECUTE FUNCTION update_optimizer_last_seen();

-- ============================================
-- COMPRESSION & RETENTION
-- ============================================
ALTER TABLE gateway_telemetry SET (timescaledb.compress, timescaledb.compress_segmentby = 'gateway_id,organization_id');
SELECT add_compression_policy('gateway_telemetry', INTERVAL '7 days', if_not_exists => TRUE);
SELECT add_retention_policy('gateway_telemetry', INTERVAL '180 days', if_not_exists => TRUE);

ALTER TABLE meter_telemetry_1phase SET (timescaledb.compress, timescaledb.compress_segmentby = 'meter_id,organization_id');
SELECT add_compression_policy('meter_telemetry_1phase', INTERVAL '7 days', if_not_exists => TRUE);
SELECT add_retention_policy('meter_telemetry_1phase', INTERVAL '180 days', if_not_exists => TRUE);

ALTER TABLE meter_telemetry_3phase_phase SET (timescaledb. compress, timescaledb.compress_segmentby = 'meter_id,phase,organization_id');
SELECT add_compression_policy('meter_telemetry_3phase_phase', INTERVAL '7 days', if_not_exists => TRUE);
SELECT add_retention_policy('meter_telemetry_3phase_phase', INTERVAL '180 days', if_not_exists => TRUE);

ALTER TABLE meter_telemetry_3phase_total SET (timescaledb.compress, timescaledb.compress_segmentby = 'meter_id,organization_id');
SELECT add_compression_policy('meter_telemetry_3phase_total', INTERVAL '7 days', if_not_exists => TRUE);
SELECT add_retention_policy('meter_telemetry_3phase_total', INTERVAL '180 days', if_not_exists => TRUE);

ALTER TABLE meter_telemetry_main_phase SET (timescaledb.compress, timescaledb.compress_segmentby = 'meter_id,phase,organization_id');
SELECT add_compression_policy('meter_telemetry_main_phase', INTERVAL '7 days', if_not_exists => TRUE);
SELECT add_retention_policy('meter_telemetry_main_phase', INTERVAL '180 days', if_not_exists => TRUE);

ALTER TABLE meter_telemetry_main_total SET (timescaledb.compress, timescaledb.compress_segmentby = 'meter_id,organization_id');
SELECT add_compression_policy('meter_telemetry_main_total', INTERVAL '7 days', if_not_exists => TRUE);
SELECT add_retention_policy('meter_telemetry_main_total', INTERVAL '180 days', if_not_exists => TRUE);

ALTER TABLE meter_telemetry_schneider_phase SET (timescaledb.compress, timescaledb.compress_segmentby = 'meter_id,phase,organization_id');
SELECT add_compression_policy('meter_telemetry_schneider_phase', INTERVAL '7 days', if_not_exists => TRUE);
SELECT add_retention_policy('meter_telemetry_schneider_phase', INTERVAL '180 days', if_not_exists => TRUE);

ALTER TABLE meter_telemetry_schneider_total SET (timescaledb.compress, timescaledb.compress_segmentby = 'meter_id,organization_id');
SELECT add_compression_policy('meter_telemetry_schneider_total', INTERVAL '7 days', if_not_exists => TRUE);
SELECT add_retention_policy('meter_telemetry_schneider_total', INTERVAL '180 days', if_not_exists => TRUE);

ALTER TABLE optimizer_telemetry SET (timescaledb.compress, timescaledb.compress_segmentby = 'optimizer_id,organization_id');
SELECT add_compression_policy('optimizer_telemetry', INTERVAL '7 days', if_not_exists => TRUE);
SELECT add_retention_policy('optimizer_telemetry', INTERVAL '180 days', if_not_exists => TRUE);

-- ============================================
-- SAMPLE DATA (Optional - for testing)
-- ============================================
INSERT INTO organizations (organization_code, organization_name, industry, contact_email)
VALUES ('SBI', 'State Bank of India', 'Banking', 'contact@sbi.co.in')
ON CONFLICT DO NOTHING;

INSERT INTO states (organization_id, state_code, state_name)
SELECT organization_id, 'HR', 'Haryana'
FROM organizations WHERE organization_code = 'SBI'
ON CONFLICT DO NOTHING;

INSERT INTO locations (state_id, location_code, location_name, city)
SELECT state_id, 'GGN', 'Gurugram', 'Gurugram'
FROM states WHERE state_code = 'HR'
ON CONFLICT DO NOTHING;

INSERT INTO gateways (gateway_id, location_id, gateway_code, gateway_name, firmware_version)
SELECT 'TEST_DEVICE_7001', location_id, 'GW-001', 'Test Gateway', '1.0.0'
FROM locations WHERE location_code = 'GGN'
ON CONFLICT DO NOTHING;

INSERT INTO meters (meter_id, gateway_id, meter_type, meter_code, meter_name)
VALUES (808263738, 'TEST_DEVICE_7001', 1, 'M-001', 'Single Phase Meter')
ON CONFLICT DO NOTHING;

INSERT INTO meters (meter_id, gateway_id, meter_type, meter_code, meter_name)
VALUES (8192, 'TEST_DEVICE_7001', 0, 'M-003', 'Main Meter')
ON CONFLICT DO NOTHING;

INSERT INTO meters (meter_id, gateway_id, meter_type, meter_code, meter_name)
VALUES (8193, 'TEST_DEVICE_7001', 3, 'M-002', 'Three Phase Meter')
ON CONFLICT DO NOTHING;

INSERT INTO meters (meter_id, gateway_id, meter_type, meter_code, meter_name)
VALUES (103, 'TEST_DEVICE_7001', 2, 'M-004', 'Schneider Meter')
ON CONFLICT DO NOTHING;

INSERT INTO optimizers (optimizer_id, gateway_id, optimizer_code, optimizer_name, zone)
VALUES ('OPTIMIZER_0u01', 'TEST_DEVICE_7001', 'OPT-001', 'Optimizer 1', 'Zone A')
ON CONFLICT DO NOTHING;
