package stored

import "time"

// TelemetrySchneiderPhase represents per-line Schneider meter (m_t: 2) data
type TelemetrySchneiderPhase struct {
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
	ActivePower   *float64 `db:"active_power"`
	PowerFactor   *float64 `db:"power_factor"`
	ApparentPower *float64 `db:"apparent_power"`
}

// TelemetrySchneiderTotal represents total/aggregate Schneider meter data
type TelemetrySchneiderTotal struct {
	Time           int64     `db:"time"`
	MeterID        int64     `db:"meter_id"`
	GatewayID      string    `db:"gateway_id"`
	LocationID     int       `db:"location_id"`
	StateID        int       `db:"state_id"`
	OrganizationID int       `db:"organization_id"`
	CreatedAt      time.Time `db:"created_at"`
	UpdatedAt      time.Time `db:"updated_at"`

	AvgPowerFactor *float64 `db:"avg_power_factor"`
	EnergyKWH      *float64 `db:"energy_kwh"`
	EnergyKVAH     *float64 `db:"energy_kvah"`
}
