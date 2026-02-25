package repositories

import (
	"context"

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
func (r *TelemetrySchneiderPhaseRepository) Insert(ctx context.Context, t *stored.TelemetrySchneiderPhase) error {
	sql := `
INSERT INTO meter_telemetry_schneider_phase (
    time, meter_id, gateway_id, location_id, state_id, organization_id, phase,
    voltage, current, active_power, power_factor, apparent_power
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12
)
`

	_, err := r.pool.Exec(ctx, sql,
		t.Time, t.MeterID, t.GatewayID, t.LocationID, t.StateID, t.OrganizationID,
		t.Phase, t.Voltage, t.Current, t.ActivePower, t.PowerFactor, t.ApparentPower,
	)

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
func (r *TelemetrySchneiderTotalRepository) Insert(ctx context.Context, t *stored.TelemetrySchneiderTotal) error {
	sql := `
INSERT INTO meter_telemetry_schneider_total (
    time, meter_id, gateway_id, location_id, state_id, organization_id,
    avg_power_factor, energy_kwh, energy_kvah
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9
)
`

	_, err := r.pool.Exec(ctx, sql,
		t.Time, t.MeterID, t.GatewayID, t.LocationID, t.StateID, t.OrganizationID,
		t.AvgPowerFactor, t.EnergyKWH, t.EnergyKVAH,
	)

	return err
}
