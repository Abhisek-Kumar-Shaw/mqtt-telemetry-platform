package repositories

import (
	"context"

	"github.com/climatenextgen/POC_code/internal/models/hierarchy"
	"github.com/jackc/pgx/v5/pgxpool"
)

// LocationRepository handles location database operations
type LocationRepository struct {
	pool *pgxpool.Pool
}

// NewLocationRepository creates a new location repository
func NewLocationRepository(pool *pgxpool.Pool) *LocationRepository {
	return &LocationRepository{pool: pool}
}

// GetByID fetches location by ID
func (r *LocationRepository) GetByID(ctx context.Context, locationID int) (*hierarchy.Location, error) {
	location := &hierarchy.Location{}

	sql := `
SELECT location_id, state_id, location_code, location_name, address, city,
       postal_code, latitude, longitude, site_type, status, created_at, updated_at
FROM locations WHERE location_id = $1
`

	err := r.pool.QueryRow(ctx, sql, locationID).Scan(
		&location.LocationID, &location.StateID, &location. LocationCode, &location.LocationName,
		&location.Address, &location. City, &location.PostalCode, &location.Latitude, &location.Longitude,
		&location.SiteType, &location.Status, &location.CreatedAt, &location.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return location, nil
}