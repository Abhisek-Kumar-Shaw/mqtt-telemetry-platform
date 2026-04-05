package repositories

import (
	"context"
	"fmt"
	"strings"

	"github.com/climatenextgen/POC_code/internal/models/telemetry/stored"
	"github.com/climatenextgen/POC_code/pkg/logger"
	"github.com/jackc/pgx/v5/pgxpool"
)

// TelemetryMainPhaseRepository handles main meter (m_t: 0) per-line telemetry
type TelemetryMainPhaseRepository struct {
	pool   *pgxpool.Pool
	logger logger.Logger
}

// NewTelemetryMainPhaseRepository creates a new repository
func NewTelemetryMainPhaseRepository(pool *pgxpool.Pool, log logger.Logger) *TelemetryMainPhaseRepository {
	return &TelemetryMainPhaseRepository{pool: pool, logger: log}
}

// Insert stores main meter per-line telemetry
func (r *TelemetryMainPhaseRepository) Insert(ctx context.Context, t *stored.TelemetryMainPhase) (TelemetryWriteStatus, error) {
	if err := r.InsertMany(ctx, []*stored.TelemetryMainPhase{t}); err != nil {
		return "", err
	}

	return TelemetryStored, nil
}

func (r *TelemetryMainPhaseRepository) InsertMany(ctx context.Context, rows []*stored.TelemetryMainPhase) error {
	if len(rows) == 0 {
		return nil
	}

	var sql strings.Builder
	sql.WriteString(`
INSERT INTO meter_telemetry_main_phase (
    time, meter_id, gateway_id, location_id, state_id, organization_id, phase,
    voltage, current, power_factor, active_power, apparent_power
) VALUES
`)

	args := make([]any, 0, len(rows)*12)
	for idx, t := range rows {
		if idx > 0 {
			sql.WriteString(",\n")
		}

		base := idx*12 + 1
		fmt.Fprintf(&sql,
			"($%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d)",
			base, base+1, base+2, base+3, base+4, base+5, base+6, base+7, base+8, base+9, base+10, base+11,
		)

		args = append(args,
			t.Time, t.MeterID, t.GatewayID, t.LocationID, t.StateID, t.OrganizationID,
			t.Phase, t.Voltage, t.Current, t.PowerFactor, t.ActivePower, t.ApparentPower,
		)
	}

	sql.WriteString(`
ON CONFLICT (meter_id, phase, time) DO UPDATE SET
    gateway_id = EXCLUDED.gateway_id,
    location_id = EXCLUDED.location_id,
    state_id = EXCLUDED.state_id,
    organization_id = EXCLUDED.organization_id,
    voltage = EXCLUDED.voltage,
    current = EXCLUDED.current,
    power_factor = EXCLUDED.power_factor,
    active_power = EXCLUDED.active_power,
    apparent_power = EXCLUDED.apparent_power,
    updated_at = NOW()
`)

	_, err := r.pool.Exec(ctx, sql.String(), args...)
	return err
}

// TelemetryMainTotalRepository handles main meter (m_t: 0) aggregate telemetry
type TelemetryMainTotalRepository struct {
	pool   *pgxpool.Pool
	logger logger.Logger
}

// NewTelemetryMainTotalRepository creates a new repository
func NewTelemetryMainTotalRepository(pool *pgxpool.Pool, log logger.Logger) *TelemetryMainTotalRepository {
	return &TelemetryMainTotalRepository{pool: pool, logger: log}
}

// Insert stores main meter aggregate telemetry
func (r *TelemetryMainTotalRepository) Insert(ctx context.Context, t *stored.TelemetryMainTotal) (TelemetryWriteStatus, error) {
	const insertSQL = `
INSERT INTO meter_telemetry_main_total (
    time, meter_id, gateway_id, location_id, state_id, organization_id,
    avg_voltage, avg_current, avg_power_factor, frequency,
    energy_kwh, energy_kvah, demand_active, demand_reactive, demand_apparent
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15
)
ON CONFLICT (meter_id, time) DO UPDATE SET
    gateway_id = EXCLUDED.gateway_id,
    location_id = EXCLUDED.location_id,
    state_id = EXCLUDED.state_id,
    organization_id = EXCLUDED.organization_id,
    avg_voltage = EXCLUDED.avg_voltage,
    avg_current = EXCLUDED.avg_current,
    avg_power_factor = EXCLUDED.avg_power_factor,
    frequency = EXCLUDED.frequency,
    energy_kwh = EXCLUDED.energy_kwh,
    energy_kvah = EXCLUDED.energy_kvah,
    demand_active = EXCLUDED.demand_active,
    demand_reactive = EXCLUDED.demand_reactive,
    demand_apparent = EXCLUDED.demand_apparent,
    updated_at = NOW()
`

	_, err := r.pool.Exec(ctx, insertSQL,
		t.Time, t.MeterID, t.GatewayID, t.LocationID, t.StateID, t.OrganizationID,
		t.AvgVoltage, t.AvgCurrent, t.AvgPowerFactor, t.Frequency,
		t.EnergyKWH, t.EnergyKVAH, t.DemandActive, t.DemandReactive, t.DemandApparent,
	)
	if err != nil {
		return "", err
	}

	return TelemetryStored, nil
}
