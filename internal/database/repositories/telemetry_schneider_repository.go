package repositories

import (
	"context"
	"fmt"
	"strings"

	"github.com/climatenextgen/POC_code/internal/models/telemetry/stored"
	"github.com/climatenextgen/POC_code/pkg/logger"
	"github.com/jackc/pgx/v5/pgxpool"
)

// TelemetrySchneiderPhaseRepository handles Schneider meter (m_t: 2) per-line telemetry
type TelemetrySchneiderPhaseRepository struct {
	pool   *pgxpool.Pool
	logger logger.Logger
}

// NewTelemetrySchneiderPhaseRepository creates a new repository
func NewTelemetrySchneiderPhaseRepository(pool *pgxpool.Pool, log logger.Logger) *TelemetrySchneiderPhaseRepository {
	return &TelemetrySchneiderPhaseRepository{pool: pool, logger: log}
}

// Insert stores Schneider meter per-line telemetry
func (r *TelemetrySchneiderPhaseRepository) Insert(ctx context.Context, t *stored.TelemetrySchneiderPhase) (TelemetryWriteStatus, error) {
	if err := r.InsertMany(ctx, []*stored.TelemetrySchneiderPhase{t}); err != nil {
		return "", err
	}

	return TelemetryStored, nil
}

func (r *TelemetrySchneiderPhaseRepository) InsertMany(ctx context.Context, rows []*stored.TelemetrySchneiderPhase) error {
	if len(rows) == 0 {
		return nil
	}

	var sql strings.Builder
	sql.WriteString(`
INSERT INTO meter_telemetry_schneider_phase (
    time, meter_id, gateway_id, location_id, state_id, organization_id, phase,
    voltage, current, active_power, power_factor, apparent_power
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
			t.Phase, t.Voltage, t.Current, t.ActivePower, t.PowerFactor, t.ApparentPower,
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
    active_power = EXCLUDED.active_power,
    power_factor = EXCLUDED.power_factor,
    apparent_power = EXCLUDED.apparent_power,
    updated_at = NOW()
`)

	_, err := r.pool.Exec(ctx, sql.String(), args...)
	return err
}

// TelemetrySchneiderTotalRepository handles Schneider meter (m_t: 2) aggregate telemetry
type TelemetrySchneiderTotalRepository struct {
	pool   *pgxpool.Pool
	logger logger.Logger
}

// NewTelemetrySchneiderTotalRepository creates a new repository
func NewTelemetrySchneiderTotalRepository(pool *pgxpool.Pool, log logger.Logger) *TelemetrySchneiderTotalRepository {
	return &TelemetrySchneiderTotalRepository{pool: pool, logger: log}
}

// Insert stores Schneider meter aggregate telemetry
func (r *TelemetrySchneiderTotalRepository) Insert(ctx context.Context, t *stored.TelemetrySchneiderTotal) (TelemetryWriteStatus, error) {
	const insertSQL = `
INSERT INTO meter_telemetry_schneider_total (
    time, meter_id, gateway_id, location_id, state_id, organization_id,
    avg_power_factor, energy_kwh, energy_kvah
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9
)
ON CONFLICT (meter_id, time) DO UPDATE SET
    gateway_id = EXCLUDED.gateway_id,
    location_id = EXCLUDED.location_id,
    state_id = EXCLUDED.state_id,
    organization_id = EXCLUDED.organization_id,
    avg_power_factor = EXCLUDED.avg_power_factor,
    energy_kwh = EXCLUDED.energy_kwh,
    energy_kvah = EXCLUDED.energy_kvah,
    updated_at = NOW()
`

	_, err := r.pool.Exec(ctx, insertSQL,
		t.Time, t.MeterID, t.GatewayID, t.LocationID, t.StateID, t.OrganizationID,
		t.AvgPowerFactor, t.EnergyKWH, t.EnergyKVAH,
	)
	if err != nil {
		return "", err
	}

	return TelemetryStored, nil
}
