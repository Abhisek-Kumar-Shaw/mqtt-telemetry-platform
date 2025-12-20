package database

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
	"github.com/climatenextgen/POC_code/internal/models"
	"github.com/climatenextgen/POC_code/pkg/logger"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TelemetryRepository struct {
	pool *pgxpool.Pool
}

func NewTelemetryRepository(pool *pgxpool.Pool) *TelemetryRepository {
	return &TelemetryRepository{pool: pool}
}

// helper: parse interface that may contain string or number into *float64 (nil if invalid)
func parseNumberToPtr(v interface{}) *float64 {
	if v == nil {
		return nil
	}
	switch val := v.(type) {
	case float64:
		return &val
	case float32:
		f := float64(val)
		return &f
	case int:
		f := float64(val)
		return &f
	case int64:
		f := float64(val)
		return &f
	case string:
		// clean string of whitespace
		s := strings.TrimSpace(val)
		if s == "" {
			return nil
		}
		// handle "-nan" and non-numeric
		if strings.EqualFold(s, "nan") || strings.Contains(strings.ToLower(s), "nan") || strings.EqualFold(s, "-nan") {
			return nil
		}
		f, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return nil
		}
		return &f
	default:
		return nil
	}
}

func parseIntTimestampToTime(ts interface{}) time.Time {
	// accepts string or numeric seconds
	switch t := ts.(type) {
	case string:
		s := strings.TrimSpace(t)
		if s == "" {
			return time.Time{}
		}
		// try parse as int
		if sec, err := strconv.ParseInt(s, 10, 64); err == nil {
			return time.Unix(sec, 0).UTC()
		}
		// try RFC3339
		if tt, err := time.Parse(time.RFC3339, s); err == nil {
			return tt.UTC()
		}
	case float64:
		return time.Unix(int64(t), 0).UTC()
	case int64:
		return time.Unix(t, 0).UTC()
	case int:
		return time.Unix(int64(t), 0).UTC()
	}
	return time.Time{}
}

// InsertGatewayTelemetry inserts a gateway_telemetry row.
func (r *TelemetryRepository) InsertGatewayTelemetry(ctx context.Context, payload *models.DevicePayload) error {
	// Build values
	ts := parseIntTimestampToTime(payload.TimeStamp)
	if ts.IsZero() {
		ts = time.Now().UTC()
	}

	kvahPtr := parseNumberToPtr(payload.KVAH)
	kwhPtr := parseNumberToPtr(payload.KWH)
	pfPtr := parseNumberToPtr(payload.PF)

	// Phases: attempt to extract Ph1/Ph2/Ph3
	var ph1, ph2, ph3 models.Phase
	if payload.Phases != nil {
		if p, ok := payload.Phases["Ph1"]; ok {
			ph1 = p
		}
		if p, ok := payload.Phases["Ph2"]; ok {
			ph2 = p
		}
		if p, ok := payload.Phases["Ph3"]; ok {
			ph3 = p
		}
	}

	ph1_voltage := parseNumberToPtr(ph1.Voltage)
	ph1_current := parseNumberToPtr(ph1.Current)
	ph1_active_power := parseNumberToPtr(ph1.ActivePower)
	ph1_apparent_power := parseNumberToPtr(ph1.ApparentPower)
	ph1_power_factor := parseNumberToPtr(ph1.PowerFactor)

	ph2_voltage := parseNumberToPtr(ph2.Voltage)
	ph2_current := parseNumberToPtr(ph2.Current)
	ph2_active_power := parseNumberToPtr(ph2.ActivePower)
	ph2_apparent_power := parseNumberToPtr(ph2.ApparentPower)
	ph2_power_factor := parseNumberToPtr(ph2.PowerFactor)

	ph3_voltage := parseNumberToPtr(ph3.Voltage)
	ph3_current := parseNumberToPtr(ph3.Current)
	ph3_active_power := parseNumberToPtr(ph3.ActivePower)
	ph3_apparent_power := parseNumberToPtr(ph3.ApparentPower)
	ph3_power_factor := parseNumberToPtr(ph3.PowerFactor)

	rawJSON, _ := json.Marshal(payload.Raw)

	sql := `
INSERT INTO gateway_telemetry (
    time, gateway_id, kvah, kwh, power_factor,
    ph1_voltage, ph1_current, ph1_active_power, ph1_apparent_power, ph1_power_factor,
    ph2_voltage, ph2_current, ph2_active_power, ph2_apparent_power, ph2_power_factor,
    ph3_voltage, ph3_current, ph3_active_power, ph3_apparent_power, ph3_power_factor,
    raw_data
) VALUES (
    $1,$2,$3,$4,$5,
    $6,$7,$8,$9,$10,
    $11,$12,$13,$14,$15,
    $16,$17,$18,$19,$20,
    $21
)
`

	_, err := r.pool.Exec(ctx,
		sql,
		ts,
		payload.GatewayID,
		kvahPtr,
		kwhPtr,
		pfPtr,
		ph1_voltage,
		ph1_current,
		ph1_active_power,
		ph1_apparent_power,
		ph1_power_factor,
		ph2_voltage,
		ph2_current,
		ph2_active_power,
		ph2_apparent_power,
		ph2_power_factor,
		ph3_voltage,
		ph3_current,
		ph3_active_power,
		ph3_apparent_power,
		ph3_power_factor,
		rawJSON,
	)

	if err != nil {
		logger.Errorf("InsertGatewayTelemetry failed: %v", err)
		return fmt.Errorf("insert gateway telemetry: %w", err)
	}

	logger.Infof("Inserted gateway telemetry for %s at %s", payload.GatewayID, ts)
	return nil
}

// InsertOptimizerTelemetry inserts one optimizer telemetry row.
func (r *TelemetryRepository) InsertOptimizerTelemetry(ctx context.Context, gatewayID string, od *models.OptimizerDetail) error {
	ts := parseIntTimestampToTime(od.TimeStamp)
	if ts.IsZero() {
		ts = time.Now().UTC()
	}

	rtPtr := parseNumberToPtr(od.RoomTemperature)
	rtvPtr := parseNumberToPtr(od.RoomTempVoltage)
	ctPtr := parseNumberToPtr(od.CoilTemperature)
	ctvPtr := parseNumberToPtr(od.CoilTempVoltage)
	humPtr := parseNumberToPtr(od.Humidity)

	rawJSON, _ := json.Marshal(od.Raw)

	sql := `
INSERT INTO optimizer_telemetry (
    time, optimizer_id, room_temperature, room_temp_voltage, coil_temperature, coil_temp_voltage,
    humidity, ac_status, optimizer_mode, comp_status, raw_data
) VALUES (
    $1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11
)
`

	_, err := r.pool.Exec(ctx,
		sql,
		ts,
		od.OptimizerID,
		rtPtr,
		rtvPtr,
		ctPtr,
		ctvPtr,
		humPtr,
		nullString(od.AcStatus),
		nullString(od.OptimizerMode),
		nullString(od.CompStatus),
		rawJSON,
	)

	if err != nil {
		logger.Errorf("InsertOptimizerTelemetry failed for optimizer %s: %v", od.OptimizerID, err)
		return fmt.Errorf("insert optimizer telemetry: %w", err)
	}

	logger.Infof("Inserted optimizer telemetry for %s (gateway=%s) at %s", od.OptimizerID, gatewayID, ts)
	return nil
}

// nullString returns nil for empty strings so database will get NULL.
func nullString(s string) interface{} {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return s
}