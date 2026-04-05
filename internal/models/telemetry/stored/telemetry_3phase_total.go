package stored

import "time"

// Telemetry3PhaseTotal represents aggregate 3-phase meter data
type Telemetry3PhaseTotal struct {
	Time           int64     `db:"time"`
	MeterID        int64     `db:"meter_id"`
	GatewayID      string    `db:"gateway_id"`
	LocationID     int       `db:"location_id"`
	StateID        int       `db:"state_id"`
	OrganizationID int       `db:"organization_id"`
	CreatedAt      time.Time `db:"created_at"`
	UpdatedAt      time.Time `db:"updated_at"`

	AvgVoltage     *float64 `db:"avg_voltage"`
	AvgCurrent     *float64 `db:"avg_current"`
	AvgPowerFactor *float64 `db:"avg_power_factor"`
	Frequency      *float64 `db:"frequency"`
	EnergyKWH      *float64 `db:"energy_kwh"`
	EnergyKVAH     *float64 `db:"energy_kvah"`
	DemandActive   *float64 `db:"demand_active"`
	DemandReactive *float64 `db:"demand_reactive"`
	DemandApparent *float64 `db:"demand_apparent"`
}
