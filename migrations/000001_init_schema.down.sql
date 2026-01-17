-- ============================================
-- DOWN Migration: Drop all schema objects
-- ============================================

DROP TRIGGER IF EXISTS trigger_optimizers_updated ON optimizers;
DROP TRIGGER IF EXISTS trigger_gateways_updated ON gateways;
DROP TRIGGER IF EXISTS trigger_locations_updated ON locations;
DROP TRIGGER IF EXISTS trigger_states_updated ON states;
DROP TRIGGER IF EXISTS trigger_customers_updated ON customers;

DROP TRIGGER IF EXISTS trigger_optimizer_last_seen ON optimizer_telemetry;
DROP TRIGGER IF EXISTS trigger_gateway_last_seen ON gateway_telemetry;

DROP FUNCTION IF EXISTS update_updated_at();
DROP FUNCTION IF EXISTS update_optimizer_last_seen();
DROP FUNCTION IF EXISTS update_gateway_last_seen();

DROP TABLE IF EXISTS optimizer_telemetry CASCADE;
DROP TABLE IF EXISTS gateway_telemetry CASCADE;
DROP TABLE IF EXISTS optimizers CASCADE;
DROP TABLE IF EXISTS gateways CASCADE;
DROP TABLE IF EXISTS locations CASCADE;
DROP TABLE IF EXISTS states CASCADE;
DROP TABLE IF EXISTS customers CASCADE;

DROP EXTENSION IF EXISTS timescaledb CASCADE;
