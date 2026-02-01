package hierarchy

import "time"

// Gateway represents main IoT device
type Gateway struct {
	GatewayID       string     `db:"gateway_id"`
	LocationID      int        `db:"location_id"`
	GatewayCode     string     `db:"gateway_code"`
	GatewayName     *string     `db:"gateway_name"`
	FirmwareVersion *string     `db:"firmware_version"`
	HardwareModel   *string     `db:"hardware_model"`
	InstallationDate *time.Time `db:"installation_date"`
	Status          *string     `db:"status"`
	LastSeen        *time.Time `db:"last_seen"`
	CreatedAt       time.Time  `db:"created_at"`
	UpdatedAt       time.Time  `db:"updated_at"`
}