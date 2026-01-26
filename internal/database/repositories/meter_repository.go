package repositories

import (
	"context"

	"github.com/climatenextgen/POC_code/internal/models/devices"
	"github.com/jackc/pgx/v5/pgxpool"
)

// MeterRepository handles meter database operations
type MeterRepository struct {
	pool *pgxpool.Pool
}

// NewMeterRepository creates a new meter repository
func NewMeterRepository(pool *pgxpool.Pool) *MeterRepository {
	return &MeterRepository{pool: pool}
}

// Upsert creates or updates meter master record
func (r *MeterRepository) Upsert(ctx context.Context, meter *devices.Meter) error {
	sql := `
INSERT INTO meters (meter_id, gateway_id, meter_type, meter_code, meter_name, optimizer_id, status)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (meter_id) DO UPDATE SET
    last_seen = NOW(),
    updated_at = NOW()
`

	_, err := r.pool.Exec(ctx, sql,
		meter.MeterID, meter.GatewayID, meter.MeterType,
		meter.MeterCode, meter.MeterName, meter.Status, meter.OptimizerID,
	)

	return err
}

// GetByID fetches meter by ID
func (r *MeterRepository) GetByID(ctx context.Context, meterID int64) (*devices.Meter, error) {
	meter := &devices.Meter{}

	sql := `
SELECT meter_id, gateway_id, meter_type, meter_code, meter_name, meter_model,
       substation_id, status, last_seen, created_at, updated_at, optimizer_id
FROM meters WHERE meter_id = $1
`

	err := r.pool.QueryRow(ctx, sql, meterID).Scan(
		&meter.MeterID, &meter.GatewayID, &meter.MeterType, &meter.MeterCode,
		&meter.MeterName, &meter.MeterModel, &meter.SubstationID, &meter.Status,
		&meter.LastSeen, &meter.CreatedAt,
		&meter.UpdatedAt,
		&meter.OptimizerID,
	)

	if err != nil {
		return nil, err
	}

	return meter, nil
}
