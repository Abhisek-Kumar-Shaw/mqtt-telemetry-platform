package repositories

import (
	"context"
	"fmt"
	"strings"

	"github.com/climatenextgen/POC_code/internal/models/telemetry/stored"
	"github.com/climatenextgen/POC_code/pkg/logger"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Telemetry3PhasePhaseRepository handles 3-phase per-line meter telemetry
type Telemetry3PhasePhaseRepository struct {
	pool   *pgxpool.Pool
	logger logger.Logger
}

// NewTelemetry3PhasePhaseRepository creates a new repository
func NewTelemetry3PhasePhaseRepository(pool *pgxpool.Pool, log logger.Logger) *Telemetry3PhasePhaseRepository {
	return &Telemetry3PhasePhaseRepository{pool: pool, logger: log}
}

// Insert stores three-phase per-line meter telemetry
func (r *Telemetry3PhasePhaseRepository) Insert(ctx context.Context, t *stored.Telemetry3PhasePhase) (TelemetryWriteStatus, error) {
	if err := r.InsertMany(ctx, []*stored.Telemetry3PhasePhase{t}); err != nil {
		return "", err
	}

	return TelemetryStored, nil
}

func (r *Telemetry3PhasePhaseRepository) InsertMany(ctx context.Context, rows []*stored.Telemetry3PhasePhase) error {
	if len(rows) == 0 {
		return nil
	}

	var sql strings.Builder
	sql.WriteString(`
INSERT INTO meter_telemetry_3phase_phase (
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
