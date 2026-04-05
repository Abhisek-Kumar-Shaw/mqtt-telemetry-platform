package stored

import "time"

// TelemetryGateway represents gateway HVAC telemetry
type TelemetryGateway struct {
	Time           int64     `db:"time"`
	GatewayID      string    `db:"gateway_id"`
	LocationID     int       `db:"location_id"`
	StateID        int       `db:"state_id"`
	OrganizationID int       `db:"organization_id"`
	CreatedAt      time.Time `db:"created_at"`
	UpdatedAt      time.Time `db:"updated_at"`

	KVAH        *float64 `db:"kvah"`
	KWH         *float64 `db:"kwh"`
	PowerFactor *float64 `db:"power_factor"`

	Ph1Voltage       *float64 `db:"ph1_voltage"`
	Ph1Current       *float64 `db:"ph1_current"`
	Ph1ActivePower   *float64 `db:"ph1_active_power"`
	Ph1ApparentPower *float64 `db:"ph1_apparent_power"`
	Ph1PowerFactor  *float64  `db:"ph1_power_factor"`
	
	Ph2Voltage      *float64  `db:"ph2_voltage"`
	Ph2Current      *float64  `db:"ph2_current"`
	Ph2ActivePower  *float64  `db:"ph2_active_power"`
	Ph2ApparentPower *float64 `db:"ph2_apparent_power"`
	Ph2PowerFactor  *float64  `db:"ph2_power_factor"`
	
	Ph3Voltage      *float64  `db:"ph3_voltage"`
	Ph3Current      *float64  `db:"ph3_current"`
	Ph3ActivePower  *float64  `db:"ph3_active_power"`
	Ph3ApparentPower *float64 `db:"ph3_apparent_power"`
	Ph3PowerFactor  *float64  `db:"ph3_power_factor"`
}