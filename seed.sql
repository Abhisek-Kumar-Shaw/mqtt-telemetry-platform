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
