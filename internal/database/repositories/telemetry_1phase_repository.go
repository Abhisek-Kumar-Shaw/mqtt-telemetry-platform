package repositories

import (
	"context"

	"github.com/climatenextgen/POC_code/internal/models/telemetry/stored"
	"github.com/climatenextgen/POC_code/pkg/logger"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Telemetry1PhaseRepository handles single-phase meter telemetry
type Telemetry1PhaseRepository struct {
	pool   *pgxpool.Pool
	logger logger.Logger
}

// NewTelemetry1PhaseRepository creates a new repository
func NewTelemetry1PhaseRepository(pool *pgxpool.Pool, log logger.Logger) *Telemetry1PhaseRepository {
	return &Telemetry1PhaseRepository{pool: pool, logger: log}
}

// Insert stores single-phase meter telemetry
func (r *Telemetry1PhaseRepository) Insert(ctx context.Context, t *stored.Telemetry1Phase) (TelemetryWriteStatus, error) {
	const insertSQL = `
INSERT INTO meter_telemetry_1phase (
    time, meter_id, gateway_id, location_id, state_id, organization_id,
    voltage, current, power_factor, active_power, apparent_power,
    energy_kwh, energy_kvah, demand_active, demand_reactive, demand_apparent
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16
)
ON CONFLICT (meter_id, time) DO UPDATE SET
    gateway_id = EXCLUDED.gateway_id,
    location_id = EXCLUDED.location_id,
    state_id = EXCLUDED.state_id,
    organization_id = EXCLUDED.organization_id,
    voltage = EXCLUDED.voltage,
    current = EXCLUDED.current,
    power_factor = EXCLUDED.power_factor,
    active_power = EXCLUDED.active_power,
    apparent_power = EXCLUDED.apparent_power,
    energy_kwh = EXCLUDED.energy_kwh,
    energy_kvah = EXCLUDED.energy_kvah,
    demand_active = EXCLUDED.demand_active,
    demand_reactive = EXCLUDED.demand_reactive,
    demand_apparent = EXCLUDED.demand_apparent,
    updated_at = NOW()
`

	_, err := r.pool.Exec(ctx, insertSQL,
		t.Time, t.MeterID, t.GatewayID, t.LocationID, t.StateID, t.OrganizationID,
		t.Voltage, t.Current, t.PowerFactor, t.ActivePower, t.ApparentPower,
		t.EnergyKWH, t.EnergyKVAH, t.DemandActive, t.DemandReactive, t.DemandApparent,
	)
	if err != nil {
		return "", err
	}

	return TelemetryStored, nil
}
