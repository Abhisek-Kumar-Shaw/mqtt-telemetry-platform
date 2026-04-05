package repositories

import (
	"context"
	"fmt"
	"strings"

	"github.com/climatenextgen/POC_code/internal/models/devices"
	"github.com/jackc/pgx/v5/pgxpool"
)

// OptimizerRepository handles optimizer master data
type OptimizerRepository struct {
	pool *pgxpool.Pool
}

// NewOptimizerRepository creates a new optimizer repository
func NewOptimizerRepository(pool *pgxpool.Pool) *OptimizerRepository {
	return &OptimizerRepository{pool: pool}
}

// Upsert creates or updates optimizer master record
func (r *OptimizerRepository) Upsert(ctx context.Context, optimizer *devices.Optimizer) error {
	return r.UpsertMany(ctx, []*devices.Optimizer{optimizer})
}

func (r *OptimizerRepository) UpsertMany(ctx context.Context, optimizers []*devices.Optimizer) error {
	if len(optimizers) == 0 {
		return nil
	}

	var sql strings.Builder
	sql.WriteString(`
INSERT INTO optimizers (optimizer_id, gateway_id, optimizer_code, optimizer_name, firmware_version, status)
VALUES
`)

	args := make([]any, 0, len(optimizers)*6)
	for idx, optimizer := range optimizers {
		if idx > 0 {
			sql.WriteString(",\n")
		}

		base := idx*6 + 1
		fmt.Fprintf(&sql, "($%d, $%d, $%d, $%d, $%d, $%d)", base, base+1, base+2, base+3, base+4, base+5)
		args = append(args,
			optimizer.OptimizerID,
			optimizer.GatewayID,
			optimizer.OptimizerCode,
			optimizer.OptimizerName,
			optimizer.FirmwareVersion,
			optimizer.Status,
		)
	}

	sql.WriteString(`
ON CONFLICT (optimizer_id) DO UPDATE SET
    gateway_id = EXCLUDED.gateway_id,
    firmware_version = EXCLUDED.firmware_version,
    status = EXCLUDED.status,
    last_seen = NOW(),
    updated_at = NOW()
`)

	_, err := r.pool.Exec(ctx, sql.String(), args...)
	return err
}
