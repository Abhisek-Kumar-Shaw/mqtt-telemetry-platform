package stored

import "time"

// Telemetry1Phase represents single-phase meter telemetry stored in DB
type Telemetry1Phase struct {
	Time           int64     `db:"time"`
	MeterID        int64     `db:"meter_id"`
	GatewayID      string    `db:"gateway_id"`
	LocationID     int       `db:"location_id"`
	StateID        int       `db:"state_id"`
	OrganizationID int       `db:"organization_id"`
	CreatedAt      time.Time `db:"created_at"`
	UpdatedAt      time.Time `db:"updated_at"`
	Voltage        *float64  `db:"voltage"`
	Current        *float64  `db:"current"`
	PowerFactor    *float64  `db:"power_factor"`
	ActivePower    *float64  `db:"active_power"`
	ApparentPower  *float64  `db:"apparent_power"`
	EnergyKWH      *float64  `db:"energy_kwh"`
	EnergyKVAH     *float64  `db:"energy_kvah"`
	DemandActive   *float64  `db:"demand_active"`
	DemandReactive *float64  `db:"demand_reactive"`
	DemandApparent *float64  `db:"demand_apparent"`
}