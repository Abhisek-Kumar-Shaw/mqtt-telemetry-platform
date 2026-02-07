package repositories

import (
	"context"

	"github.com/climatenextgen/POC_code/internal/models/devices"
	"github.com/jackc/pgx/v5/pgxpool"
)

// OptimizerRepository handles optimizer master data
type OptimizerRepository struct {
	pool *pgxpool.Pool
}

// NewOptimizerRepository creates a new optimizer repository
func NewOptimizerRepository(pool *pgxpool. Pool) *OptimizerRepository {
	return &OptimizerRepository{pool: pool}
}

// Upsert creates or updates optimizer master record
func (r *OptimizerRepository) Upsert(ctx context. Context, optimizer *devices.Optimizer) error {
	sql := `
INSERT INTO optimizers (optimizer_id, gateway_id, optimizer_code, optimizer_name, firmware_version, status)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (optimizer_id) DO UPDATE SET
    last_seen = NOW(),
    updated_at = NOW()
`

	_, err := r.pool. Exec(ctx, sql,
		optimizer.OptimizerID, optimizer.GatewayID, optimizer.OptimizerCode,
		optimizer.OptimizerName, optimizer.FirmwareVersion, optimizer.Status,
	)

	return err
}