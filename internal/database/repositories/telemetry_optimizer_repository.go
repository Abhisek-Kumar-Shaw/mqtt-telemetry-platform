package repositories

import (
	"context"

	"github.com/climatenextgen/POC_code/internal/models/telemetry/stored"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/climatenextgen/POC_code/pkg/logger"
)

// TelemetryOptimizerRepository handles optimizer telemetry
type TelemetryOptimizerRepository struct {
	pool *pgxpool.Pool
	logger logger.Logger
}



// NewTelemetryOptimizerRepository creates a new repository
func NewTelemetryOptimizerRepository(pool *pgxpool.Pool, log logger.Logger) *TelemetryOptimizerRepository {
	return &TelemetryOptimizerRepository{pool: pool, logger: log}
}

// Insert stores optimizer telemetry
func (r *TelemetryOptimizerRepository) Insert(ctx context.Context, t *stored.TelemetryOptimizer) error {
	sql := `
INSERT INTO optimizer_telemetry (
    time, optimizer_id, gateway_id, location_id, state_id, organization_id,
    room_temperature, room_temp_voltage, coil_temperature, coil_temp_voltage, humidity,
    ac_status, optimizer_mode, comp_status
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14
)
`

	_, err := r.pool.Exec(ctx, sql,
		t.Time, t.OptimizerID, t.GatewayID, t.LocationID, t. StateID, t.OrganizationID,
		t.RoomTemperature, t.RoomTempVoltage, t.CoilTemperature, t.CoilTempVoltage, t.Humidity,
		t.AcStatus, t. OptimizerMode, t. CompStatus,
	)

	return err
}