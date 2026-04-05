package stored

import "time"

// TelemetryOptimizer represents optimizer climate telemetry
type TelemetryOptimizer struct {
	Time           int64     `db:"time"`
	OptimizerID    string    `db:"optimizer_id"`
	GatewayID      string    `db:"gateway_id"`
	LocationID     int       `db:"location_id"`
	StateID        int       `db:"state_id"`
	OrganizationID int       `db:"organization_id"`
	CreatedAt      time.Time `db:"created_at"`
	UpdatedAt      time.Time `db:"updated_at"`

	RoomTemperature *float64 `db:"room_temperature"`
	RoomTempVoltage *float64 `db:"room_temp_voltage"`
	CoilTemperature *float64 `db:"coil_temperature"`
	CoilTempVoltage *float64 `db:"coil_temp_voltage"`
	Humidity        *float64 `db:"humidity"`

	AcStatus      string `db:"ac_status"`
	OptimizerMode string `db:"optimizer_mode"`
	CompStatus    string `db:"comp_status"`
}
