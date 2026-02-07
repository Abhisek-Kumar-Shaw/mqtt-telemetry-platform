package repositories

import (
	"context"

	"github.com/climatenextgen/POC_code/internal/models/telemetry/stored"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/climatenextgen/POC_code/pkg/logger"
)

// Telemetry1PhaseRepository handles single-phase meter telemetry
type Telemetry1PhaseRepository struct {
	pool *pgxpool.Pool
	logger logger.Logger
}

// NewTelemetry1PhaseRepository creates a new repository
func NewTelemetry1PhaseRepository(pool *pgxpool.Pool, log logger.Logger) *Telemetry1PhaseRepository {
	return &Telemetry1PhaseRepository{pool: pool, logger: log}
}

// Insert stores single-phase meter telemetry
func (r *Telemetry1PhaseRepository) Insert(ctx context.Context, t *stored.Telemetry1Phase) error {
	sql := `
INSERT INTO meter_telemetry_1phase (
    time, meter_id, gateway_id, location_id, state_id, organization_id,
    voltage, current, power_factor, active_power, apparent_power,
    energy_kwh, energy_kvah, demand_active, demand_reactive, demand_apparent
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16
)
`

	_, err := r.pool.Exec(ctx, sql,
		t.Time, t.MeterID, t.GatewayID, t.LocationID, t.StateID, t.OrganizationID,
		t.Voltage, t.Current, t.PowerFactor, t.ActivePower, t.ApparentPower,
		t.EnergyKWH, t.EnergyKVAH, t.DemandActive, t.DemandReactive, t.DemandApparent,
	)

	return err
}