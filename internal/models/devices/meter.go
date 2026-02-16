package devices

import "time"

const (
	MeterTypeSinglePhase = 1
	MeterTypeThreePhase  = 3
)

// Meter represents energy measurement device
type Meter struct {
	MeterID          int64      `db:"meter_id"`
	GatewayID        string     `db:"gateway_id"`
	OptimizerID      *string    `db:"optimizer_id"`
	OptimizerCode    string     `json:"optimizer_code"`
	MeterType        int        `db:"meter_type"`
	MeterCode        string     `db:"meter_code"`
	MeterName        string     `db:"meter_name"`
	MeterModel       string     `db:"meter_model"`
	SubstationID     int        `db:"substation_id"`
	InstallationDate *time.Time `db:"installation_date"`
	Status           string     `db:"status"`
	LastSeen         *time.Time `db:"last_seen"`
	CreatedAt        time.Time  `db:"created_at"`
	UpdatedAt        time.Time  `db:"updated_at"`
}

// IsSinglePhase checks if meter is single-phase
func (m *Meter) IsSinglePhase() bool {
	return m.MeterType == MeterTypeSinglePhase
}

// IsThreePhase checks if meter is three-phase
func (m *Meter) IsThreePhase() bool {
	return m.MeterType == MeterTypeThreePhase
}
