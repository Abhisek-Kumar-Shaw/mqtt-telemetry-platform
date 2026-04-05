package stored

import "time"

// TelemetryMainPhase represents per-line main meter (m_t: 0) data
type TelemetryMainPhase struct {
	Time           int64     `db:"time"`
	MeterID        int64     `db:"meter_id"`
	GatewayID      string    `db:"gateway_id"`
	LocationID     int       `db:"location_id"`
	StateID        int       `db:"state_id"`
	OrganizationID int       `db:"organization_id"`
	CreatedAt      time.Time `db:"created_at"`
	UpdatedAt      time.Time `db:"updated_at"`
	Phase          string    `db:"phase"` // L1, L2, L3

	Voltage       *float64 `db:"voltage"`
	Current       *float64 `db:"current"`
	PowerFactor   *float64 `db:"power_factor"`
	ActivePower   *float64 `db:"active_power"`
	ApparentPower *float64 `db:"apparent_power"`
}

// TelemetryMainTotal represents total/aggregate main meter data
type TelemetryMainTotal struct {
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
