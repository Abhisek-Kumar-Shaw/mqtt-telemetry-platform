package repositories

import (
	"context"

	"github.com/climatenextgen/POC_code/internal/models/hierarchy"
	"github.com/jackc/pgx/v5/pgxpool"
)

// GatewayRepository handles gateway database operations
type GatewayRepository struct {
	pool *pgxpool.Pool
}

// NewGatewayRepository creates a new gateway repository
func NewGatewayRepository(pool *pgxpool.Pool) *GatewayRepository {
	return &GatewayRepository{pool: pool}
}

// GetByID fetches gateway by ID
func (r *GatewayRepository) GetByID(ctx context.Context, gatewayID string) (*hierarchy.Gateway, error) {
	gateway := &hierarchy. Gateway{}

	sql := `
SELECT gateway_id, location_id, gateway_code, gateway_name, firmware_version,
       hardware_model, installation_date, status, last_seen, created_at, updated_at
FROM gateways WHERE gateway_id = $1
`

	err := r.pool.QueryRow(ctx, sql, gatewayID).Scan(
		&gateway.GatewayID, &gateway.LocationID, &gateway.GatewayCode, &gateway.GatewayName,
		&gateway.FirmwareVersion, &gateway.HardwareModel, &gateway.InstallationDate,
		&gateway. Status, &gateway.LastSeen, &gateway.CreatedAt, &gateway.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return gateway, nil
}