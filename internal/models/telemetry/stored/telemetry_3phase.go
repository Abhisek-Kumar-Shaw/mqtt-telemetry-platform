package stored

import "time"

// Telemetry3PhasePhase represents per-line 3-phase meter data
type Telemetry3PhasePhase struct {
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