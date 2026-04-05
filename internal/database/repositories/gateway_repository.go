package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/climatenextgen/POC_code/internal/models/hierarchy"
	"github.com/jackc/pgx/v5/pgxpool"
)

// GatewayRepository handles gateway database operations
type GatewayRepository struct {
	pool           *pgxpool.Pool
	hierarchyCache *ttlCache[string, GatewayHierarchy]
}

// NewGatewayRepository creates a new gateway repository
func NewGatewayRepository(pool *pgxpool.Pool) *GatewayRepository {
	return &GatewayRepository{
		pool:           pool,
		hierarchyCache: newTTLCache[string, GatewayHierarchy](5 * time.Minute),
	}
}

// GetByID fetches gateway by ID
func (r *GatewayRepository) GetByID(ctx context.Context, gatewayID string) (*hierarchy.Gateway, error) {
	gateway := &hierarchy.Gateway{}

	sql := `
		SELECT gateway_id, location_id, gateway_code, gateway_name, firmware_version,
			hardware_model, installation_date, status, last_seen, created_at, updated_at
		FROM gateways WHERE gateway_id = $1
		`

	err := r.pool.QueryRow(ctx, sql, gatewayID).Scan(
		&gateway.GatewayID, &gateway.LocationID, &gateway.GatewayCode, &gateway.GatewayName,
		&gateway.FirmwareVersion, &gateway.HardwareModel, &gateway.InstallationDate,
		&gateway.Status, &gateway.LastSeen, &gateway.CreatedAt, &gateway.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return gateway, nil
}

// GetByCode retrieves a gateway by gateway_code
func (r *GatewayRepository) GetByCode(ctx context.Context, gatewayCode string) (*hierarchy.Gateway, error) {
	gateway := &hierarchy.Gateway{}

	sql := `
		SELECT gateway_id, location_id, gateway_code, gateway_name, firmware_version,
		       hardware_model, installation_date, status, last_seen, created_at, updated_at
		FROM gateways 
		WHERE gateway_code = $1
	`

	err := r.pool.QueryRow(ctx, sql, gatewayCode).Scan(
		&gateway.GatewayID,
		&gateway.LocationID,
		&gateway.GatewayCode,
		&gateway.GatewayName,
		&gateway.FirmwareVersion,
		&gateway.HardwareModel,
		&gateway.InstallationDate,
		&gateway.Status,
		&gateway.LastSeen,
		&gateway.CreatedAt,
		&gateway.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return gateway, nil
}

// NEW: GatewayHierarchy structure
type GatewayHierarchy struct {
	GatewayCode    string `db:"gateway_code"`
	LocationID     int    `db:"location_id"`
	StateID        int    `db:"state_id"`
	OrganizationID int    `db:"organization_id"`
}

// NEW: GetHierarchyByGatewayCode fetches gateway with full hierarchy in ONE query
func (r *GatewayRepository) GetHierarchyByGatewayCode(ctx context.Context, gatewayCode string) (*GatewayHierarchy, error) {
	if cached, ok := r.hierarchyCache.Get(gatewayCode); ok {
		hierarchy := cached
		return &hierarchy, nil
	}

	hierarchy := &GatewayHierarchy{}

	sql := `
		SELECT 
			g.gateway_id,
			g.location_id,
			l.state_id,
			s.organization_id
		FROM gateways g
		JOIN locations l ON g.location_id = l.location_id
		JOIN states s ON l.state_id = s.state_id
		WHERE g.gateway_id = $1
		`

	err := r.pool.QueryRow(ctx, sql, gatewayCode).Scan(
		&hierarchy.GatewayCode,
		&hierarchy.LocationID,
		&hierarchy.StateID,
		&hierarchy.OrganizationID,
	)

	if err != nil {
		return nil, fmt.Errorf("gateway hierarchy not found: %w", err)
	}

	r.hierarchyCache.Set(gatewayCode, *hierarchy)
	return hierarchy, nil
}
