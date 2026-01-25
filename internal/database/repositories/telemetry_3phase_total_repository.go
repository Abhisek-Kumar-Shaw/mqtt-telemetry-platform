package repositories

import (
	"context"

	"github.com/climatenextgen/POC_code/internal/models/telemetry/stored"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/climatenextgen/POC_code/pkg/logger"
)

// Telemetry3PhaseTotalRepository handles 3-phase aggregate meter telemetry
type Telemetry3PhaseTotalRepository struct {
	pool *pgxpool.Pool
	logger logger.Logger
}

// NewTelemetry3PhaseTotalRepository creates a new repository
func NewTelemetry3PhaseTotalRepository(pool *pgxpool.Pool, log logger.Logger) *Telemetry3PhaseTotalRepository {
	return &Telemetry3PhaseTotalRepository{pool: pool, logger: log}
}

// Insert stores three-phase aggregate meter telemetry
func (r *Telemetry3PhaseTotalRepository) Insert(ctx context.Context, t *stored.Telemetry3PhaseTotal) error {
	sql := `
INSERT INTO meter_telemetry_3phase_total (
    time, meter_id, gateway_id, location_id, state_id, organization_id,
    avg_voltage, avg_current, avg_power_factor, frequency,
    energy_kwh, energy_kvah, demand_active, demand_reactive, demand_apparent
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15
)
`

	_, err := r.pool.Exec(ctx, sql,
		t.Time, t.MeterID, t.GatewayID, t.LocationID, t.StateID, t.OrganizationID,
		t.AvgVoltage, t.AvgCurrent, t.AvgPowerFactor, t. Frequency,
		t.EnergyKWH, t. EnergyKVAH, t.DemandActive, t.DemandReactive, t.DemandApparent,
	)

	return err
}