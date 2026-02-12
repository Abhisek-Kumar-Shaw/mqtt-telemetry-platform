package repositories

import (
	"context"
	"fmt"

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
func (r *MeterRepository) GetByID(ctx context.Context, meterCode string) (*devices.Meter, error) {
	meter := &devices.Meter{}

	sql := `
		SELECT meter_id, gateway_id, meter_type, meter_code, meter_name, meter_model,
			substation_id, status, last_seen, created_at, updated_at, optimizer_id
		FROM meters WHERE meter_id = $1
		`

	err := r.pool.QueryRow(ctx, sql, meterCode).Scan(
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

// NEW: MeterHierarchy structure for single optimized query
type MeterHierarchy struct {
	MeterID        int64  `db:"meter_id"`
	MeterType      int    `db:"meter_type"`
	GatewayID      string `db:"gateway_id"`
	LocationID     int    `db:"location_id"`
	StateID        int    `db:"state_id"`
	OrganizationID int    `db:"organization_id"`
}

// NEW: GetHierarchyByMeterCode fetches meter with full hierarchy in ONE query
func (r *MeterRepository) GetHierarchyByMeterCode(ctx context.Context, meterCode string) (*MeterHierarchy, error) {
	hierarchy := &MeterHierarchy{}

	sql := `
		SELECT 
			m.meter_id,
			m.meter_type,
			m.gateway_id,
			g.location_id,
			l.state_id,
			s.organization_id
		FROM meters m
		JOIN gateways g ON m.gateway_id = g.gateway_id
		JOIN locations l ON g.location_id = l.location_id
		JOIN states s ON l.state_id = s.state_id
		WHERE m.meter_code = $1
		`

	err := r.pool.QueryRow(ctx, sql, meterCode).Scan(
		&hierarchy.MeterID,
		&hierarchy.MeterType,
		&hierarchy.GatewayID,
		&hierarchy.LocationID,
		&hierarchy.StateID,
		&hierarchy.OrganizationID,
	)

	if err != nil {
		return nil, fmt.Errorf("meter hierarchy not found: %w", err)
	}

	return hierarchy, nil
}

// GetByGatewayID fetches all active meters for a gateway
func (r *MeterRepository) GetByGatewayID(ctx context.Context, gatewayID string) ([]*devices.Meter, error) {
	sql := `
		SELECT meter_id, gateway_id, meter_type, meter_code, meter_name, meter_model,
			substation_id, status, last_seen, created_at, updated_at, optimizer_id
		FROM meters 
		WHERE gateway_id = $1 AND status = 'active'
		ORDER BY meter_id
	`

	rows, err := r.pool.Query(ctx, sql, gatewayID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var meters []*devices.Meter
	for rows.Next() {
		meter := &devices.Meter{}
		err := rows.Scan(
			&meter.MeterID, &meter.GatewayID, &meter.MeterType, &meter.MeterCode,
			&meter.MeterName, &meter.MeterModel, &meter.SubstationID, &meter.Status,
			&meter.LastSeen, &meter.CreatedAt, &meter.UpdatedAt, &meter.OptimizerID,
		)
		if err != nil {
			return nil, err
		}
		meters = append(meters, meter)
	}

	return meters, nil
}
