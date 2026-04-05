package repositories

import (
	"context"
	"fmt"
	"strings"

	"github.com/climatenextgen/POC_code/internal/models/telemetry/stored"
	"github.com/climatenextgen/POC_code/pkg/logger"
	"github.com/jackc/pgx/v5/pgxpool"
)

// TelemetryOptimizerRepository handles optimizer telemetry
type TelemetryOptimizerRepository struct {
	pool   *pgxpool.Pool
	logger logger.Logger
}

// NewTelemetryOptimizerRepository creates a new repository
func NewTelemetryOptimizerRepository(pool *pgxpool.Pool, log logger.Logger) *TelemetryOptimizerRepository {
	return &TelemetryOptimizerRepository{pool: pool, logger: log}
}

// Insert stores optimizer telemetry
func (r *TelemetryOptimizerRepository) Insert(ctx context.Context, t *stored.TelemetryOptimizer) error {
	return r.InsertMany(ctx, []*stored.TelemetryOptimizer{t})
}

func (r *TelemetryOptimizerRepository) InsertMany(ctx context.Context, rows []*stored.TelemetryOptimizer) error {
	if len(rows) == 0 {
		return nil
	}

	var sql strings.Builder
	sql.WriteString(`
INSERT INTO optimizer_telemetry (
    time, optimizer_id, gateway_id, location_id, state_id, organization_id,
    room_temperature, room_temp_voltage, coil_temperature, coil_temp_voltage, humidity,
    ac_status, optimizer_mode, comp_status
) VALUES
`)

	args := make([]any, 0, len(rows)*14)
	for idx, t := range rows {
		if idx > 0 {
			sql.WriteString(",\n")
		}

		base := idx*14 + 1
		fmt.Fprintf(&sql,
			"($%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d)",
			base, base+1, base+2, base+3, base+4, base+5, base+6, base+7, base+8, base+9, base+10, base+11, base+12, base+13,
		)

		args = append(args,
			t.Time, t.OptimizerID, t.GatewayID, t.LocationID, t.StateID, t.OrganizationID,
			t.RoomTemperature, t.RoomTempVoltage, t.CoilTemperature, t.CoilTempVoltage, t.Humidity,
			t.AcStatus, t.OptimizerMode, t.CompStatus,
		)
	}

	_, err := r.pool.Exec(ctx, sql.String(), args...)
	return err
}
