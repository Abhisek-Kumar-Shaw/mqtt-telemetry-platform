package devices

import "time"

// Optimizer represents HVAC climate device
type Optimizer struct {
	OptimizerID     string     `db:"optimizer_id"`
	GatewayID       string     `db:"gateway_id"`
	OptimizerCode   string     `db:"optimizer_code"`
	OptimizerName   string     `db:"optimizer_name"`
	FirmwareVersion string     `db:"firmware_version"`
	Zone            string     `db:"zone"`
	Status          string     `db:"status"`
	LastSeen        *time.Time `db:"last_seen"`
	CreatedAt       time.Time  `db:"created_at"`
	UpdatedAt       time.Time  `db:"updated_at"`
}
