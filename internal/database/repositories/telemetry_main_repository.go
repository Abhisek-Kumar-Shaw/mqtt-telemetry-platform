package repositories

import (
	"context"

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
func (r *TelemetryMainPhaseRepository) Insert(ctx context.Context, t *stored.TelemetryMainPhase) error {
	sql := `
INSERT INTO meter_telemetry_main_phase (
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
func (r *TelemetryMainTotalRepository) Insert(ctx context.Context, t *stored.TelemetryMainTotal) error {
	sql := `
INSERT INTO meter_telemetry_main_total (
    time, meter_id, gateway_id, location_id, state_id, organization_id,
    avg_voltage, avg_current, avg_power_factor, frequency,
    energy_kwh, energy_kvah, demand_active, demand_reactive, demand_apparent
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15
)
`

	_, err := r.pool.Exec(ctx, sql,
		t.Time, t.MeterID, t.GatewayID, t.LocationID, t.StateID, t.OrganizationID,
		t.AvgVoltage, t.AvgCurrent, t.AvgPowerFactor, t.Frequency,
		t.EnergyKWH, t.EnergyKVAH, t.DemandActive, t.DemandReactive, t.DemandApparent,
	)

	return err
}
