package hierarchy

import "time"

// Location represents physical site
type Location struct {
	LocationID   int       `db:"location_id"`
	StateID      int       `db:"state_id"`
	LocationCode string    `db:"location_code"`
	LocationName *string    `db:"location_name"`
	Address      *string    `db:"address"`
	City         *string    `db:"city"`
	PostalCode   *string    `db:"postal_code"`
	Latitude     *float64   `db:"latitude"`
	Longitude    *float64   `db:"longitude"`
	SiteType     *string    `db:"site_type"`
	Status       *string    `db:"status"`
	CreatedAt    time.Time `db:"created_at"`
	UpdatedAt    time.Time `db:"updated_at"`
}