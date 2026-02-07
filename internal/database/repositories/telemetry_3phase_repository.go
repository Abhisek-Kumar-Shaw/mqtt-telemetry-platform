package repositories

import (
	"context"

	"github.com/climatenextgen/POC_code/internal/models/telemetry/stored"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/climatenextgen/POC_code/pkg/logger"
)

// Telemetry3PhasePhaseRepository handles 3-phase per-line meter telemetry
type Telemetry3PhasePhaseRepository struct {
	pool *pgxpool.Pool
	logger logger.Logger
}

// NewTelemetry3PhasePhaseRepository creates a new repository
func NewTelemetry3PhasePhaseRepository(pool *pgxpool.Pool, log logger.Logger) *Telemetry3PhasePhaseRepository {
	return &Telemetry3PhasePhaseRepository{pool: pool, logger: log}
}

// Insert stores three-phase per-line meter telemetry
func (r *Telemetry3PhasePhaseRepository) Insert(ctx context.Context, t *stored.Telemetry3PhasePhase) error {
	sql := `
INSERT INTO meter_telemetry_3phase_phase (
    time, meter_id, gateway_id, location_id, state_id, organization_id, phase,
    voltage, current, power_factor, active_power, apparent_power
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12
)
`

	_, err := r.pool.Exec(ctx, sql,
		t.Time, t.MeterID, t.GatewayID, t.LocationID, t.StateID, t.OrganizationID,
		t.Phase, t.Voltage, t.Current, t.PowerFactor, t.ActivePower, t.ApparentPower,
	)

	return err
}