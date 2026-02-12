package devices

// BootMessage represents incoming boot message from gateway
type BootMessage struct {
	Boot string `json:"boot"`
}

// ConfigMeter represents a meter in configuration
type ConfigMeter struct {
	SID         int    `json:"s_id"`
	MeterType   int    `json:"m_t"`
	MeterID     int64  `json:"meter_id"`
}

// ConfMessage represents configuration sent to gateway
type ConfMessage struct {
	GatewayID string  `json:"GatewayID"`
	MeterCnt  int     `json:"m_cnt"`
	Meters    []ConfigMeter `json:"meters"`
}

// ConfAckMessage represents configuration acknowledgment
type ConfAckMessage struct {
	Status bool `json:"status"`
}

// TimeMessage represents time synchronization message
type TimeMessage struct {
	Time string `json:"Time"`
}