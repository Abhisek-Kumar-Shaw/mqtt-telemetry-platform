package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/climatenextgen/POC_code/internal/models/devices"
	"github.com/jackc/pgx/v5/pgxpool"
)

// MeterRepository handles meter database operations
type MeterRepository struct {
	pool           *pgxpool.Pool
	hierarchyCache *ttlCache[string, MeterHierarchy]
}

// NewMeterRepository creates a new meter repository
func NewMeterRepository(pool *pgxpool.Pool) *MeterRepository {
	return &MeterRepository{
		pool:           pool,
		hierarchyCache: newTTLCache[string, MeterHierarchy](5 * time.Minute),
	}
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
	if meter.MeterCode != "" {
		r.hierarchyCache.Delete(meter.MeterCode)
	}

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
	if cached, ok := r.hierarchyCache.Get(meterCode); ok {
		hierarchy := cached
		return &hierarchy, nil
	}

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

	r.hierarchyCache.Set(meterCode, *hierarchy)
	return hierarchy, nil
}

// GetByGatewayID fetches all active meters for a gateway
// GetByGatewayID fetches all active meters for a gateway with optimizer details
func (r *MeterRepository) GetByGatewayID(ctx context.Context, gatewayID string) ([]*devices.Meter, error) {
	sql := `
		SELECT 
			m.meter_id, 
			m.gateway_id, 
			m.meter_type, 
			m.meter_code, 
			COALESCE(m.meter_name, '') AS meter_name,
			COALESCE(m.meter_model, '') AS meter_model,
			COALESCE(m.substation_id, 0) AS substation_id,
			COALESCE(m.status, 'active') AS status,
			m.last_seen, 
			m.created_at, 
			m.updated_at, 
			COALESCE(m.optimizer_id, '') AS optimizer_id,
			COALESCE(o.optimizer_code, '') AS optimizer_code
		FROM meters m
		LEFT JOIN optimizers o ON m.optimizer_id = o.optimizer_id
		WHERE m.gateway_id = $1 AND m.status = 'active'
		ORDER BY m.meter_id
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
			&meter.MeterID,
			&meter.GatewayID,
			&meter.MeterType,
			&meter.MeterCode,
			&meter.MeterName,
			&meter.MeterModel,
			&meter.SubstationID,
			&meter.Status,
			&meter.LastSeen,
			&meter.CreatedAt,
			&meter.UpdatedAt,
			&meter.OptimizerID,
			&meter.OptimizerCode, // New field
		)
		if err != nil {
			return nil, err
		}
		meters = append(meters, meter)
	}

	return meters, nil
}
