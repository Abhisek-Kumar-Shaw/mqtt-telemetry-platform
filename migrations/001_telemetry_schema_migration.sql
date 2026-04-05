CREATE OR REPLACE FUNCTION ensure_bigint_time_column(target_table text)
RETURNS void AS $$
DECLARE
    column_type text;
BEGIN
    SELECT data_type
    INTO column_type
    FROM information_schema.columns
    WHERE table_schema = 'public'
      AND table_name = target_table
      AND column_name = 'time';

    IF column_type IS NULL THEN
        RAISE EXCEPTION 'time column not found for table %', target_table;
    END IF;

    IF column_type <> 'bigint' THEN
        EXECUTE format(
            'ALTER TABLE %I ALTER COLUMN time TYPE BIGINT USING EXTRACT(EPOCH FROM time)::BIGINT',
            target_table
        );
    END IF;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION ensure_telemetry_audit_columns(target_table text)
RETURNS void AS $$
DECLARE
    created_type text;
    updated_type text;
BEGIN
    SELECT data_type
    INTO created_type
    FROM information_schema.columns
    WHERE table_schema = 'public'
      AND table_name = target_table
      AND column_name = 'created_at';

    IF created_type IS NULL THEN
        EXECUTE format('ALTER TABLE %I ADD COLUMN created_at TIMESTAMPTZ', target_table);
    ELSIF created_type <> 'timestamp with time zone' THEN
        EXECUTE format(
            'ALTER TABLE %I ALTER COLUMN created_at TYPE TIMESTAMPTZ USING TO_TIMESTAMP(created_at)',
            target_table
        );
    END IF;

    EXECUTE format('ALTER TABLE %I ALTER COLUMN created_at SET DEFAULT NOW()', target_table);
    EXECUTE format('UPDATE %I SET created_at = NOW() WHERE created_at IS NULL', target_table);
    EXECUTE format('ALTER TABLE %I ALTER COLUMN created_at SET NOT NULL', target_table);

    SELECT data_type
    INTO updated_type
    FROM information_schema.columns
    WHERE table_schema = 'public'
      AND table_name = target_table
      AND column_name = 'updated_at';

    IF updated_type IS NULL THEN
        EXECUTE format('ALTER TABLE %I ADD COLUMN updated_at TIMESTAMPTZ', target_table);
    ELSIF updated_type <> 'timestamp with time zone' THEN
        EXECUTE format(
            'ALTER TABLE %I ALTER COLUMN updated_at TYPE TIMESTAMPTZ USING TO_TIMESTAMP(updated_at)',
            target_table
        );
    END IF;

    EXECUTE format('ALTER TABLE %I ALTER COLUMN updated_at SET DEFAULT NOW()', target_table);
    EXECUTE format('UPDATE %I SET updated_at = NOW() WHERE updated_at IS NULL', target_table);
    EXECUTE format('ALTER TABLE %I ALTER COLUMN updated_at SET NOT NULL', target_table);
END;
$$ LANGUAGE plpgsql;

SELECT ensure_bigint_time_column('gateway_telemetry');
SELECT ensure_bigint_time_column('meter_telemetry_1phase');
SELECT ensure_bigint_time_column('meter_telemetry_3phase_phase');
SELECT ensure_bigint_time_column('meter_telemetry_3phase_total');
SELECT ensure_bigint_time_column('meter_telemetry_main_phase');
SELECT ensure_bigint_time_column('meter_telemetry_main_total');
SELECT ensure_bigint_time_column('meter_telemetry_schneider_phase');
SELECT ensure_bigint_time_column('meter_telemetry_schneider_total');
SELECT ensure_bigint_time_column('optimizer_telemetry');

SELECT ensure_telemetry_audit_columns('gateway_telemetry');
SELECT ensure_telemetry_audit_columns('meter_telemetry_1phase');
SELECT ensure_telemetry_audit_columns('meter_telemetry_3phase_phase');
SELECT ensure_telemetry_audit_columns('meter_telemetry_3phase_total');
SELECT ensure_telemetry_audit_columns('meter_telemetry_main_phase');
SELECT ensure_telemetry_audit_columns('meter_telemetry_main_total');
SELECT ensure_telemetry_audit_columns('meter_telemetry_schneider_phase');
SELECT ensure_telemetry_audit_columns('meter_telemetry_schneider_total');
SELECT ensure_telemetry_audit_columns('optimizer_telemetry');

DROP FUNCTION ensure_bigint_time_column(text);
DROP FUNCTION ensure_telemetry_audit_columns(text);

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

DROP TRIGGER IF EXISTS trigger_gateway_telemetry_updated_at ON gateway_telemetry;
CREATE TRIGGER trigger_gateway_telemetry_updated_at
    BEFORE UPDATE ON gateway_telemetry
    FOR EACH ROW
    EXECUTE FUNCTION set_telemetry_updated_at();

DROP TRIGGER IF EXISTS trigger_meter_1phase_updated_at ON meter_telemetry_1phase;
CREATE TRIGGER trigger_meter_1phase_updated_at
    BEFORE UPDATE ON meter_telemetry_1phase
    FOR EACH ROW
    EXECUTE FUNCTION set_telemetry_updated_at();

DROP TRIGGER IF EXISTS trigger_meter_3phase_phase_updated_at ON meter_telemetry_3phase_phase;
CREATE TRIGGER trigger_meter_3phase_phase_updated_at
    BEFORE UPDATE ON meter_telemetry_3phase_phase
    FOR EACH ROW
    EXECUTE FUNCTION set_telemetry_updated_at();

DROP TRIGGER IF EXISTS trigger_meter_3phase_total_updated_at ON meter_telemetry_3phase_total;
CREATE TRIGGER trigger_meter_3phase_total_updated_at
    BEFORE UPDATE ON meter_telemetry_3phase_total
    FOR EACH ROW
    EXECUTE FUNCTION set_telemetry_updated_at();

DROP TRIGGER IF EXISTS trigger_meter_main_phase_updated_at ON meter_telemetry_main_phase;
CREATE TRIGGER trigger_meter_main_phase_updated_at
    BEFORE UPDATE ON meter_telemetry_main_phase
    FOR EACH ROW
    EXECUTE FUNCTION set_telemetry_updated_at();

DROP TRIGGER IF EXISTS trigger_meter_main_total_updated_at ON meter_telemetry_main_total;
CREATE TRIGGER trigger_meter_main_total_updated_at
    BEFORE UPDATE ON meter_telemetry_main_total
    FOR EACH ROW
    EXECUTE FUNCTION set_telemetry_updated_at();

DROP TRIGGER IF EXISTS trigger_meter_schneider_phase_updated_at ON meter_telemetry_schneider_phase;
CREATE TRIGGER trigger_meter_schneider_phase_updated_at
    BEFORE UPDATE ON meter_telemetry_schneider_phase
    FOR EACH ROW
    EXECUTE FUNCTION set_telemetry_updated_at();

DROP TRIGGER IF EXISTS trigger_meter_schneider_total_updated_at ON meter_telemetry_schneider_total;
CREATE TRIGGER trigger_meter_schneider_total_updated_at
    BEFORE UPDATE ON meter_telemetry_schneider_total
    FOR EACH ROW
    EXECUTE FUNCTION set_telemetry_updated_at();

DROP TRIGGER IF EXISTS trigger_optimizer_telemetry_updated_at ON optimizer_telemetry;
CREATE TRIGGER trigger_optimizer_telemetry_updated_at
    BEFORE UPDATE ON optimizer_telemetry
    FOR EACH ROW
    EXECUTE FUNCTION set_telemetry_updated_at();
