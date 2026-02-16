package devices

// BootMessage represents incoming boot message from gateway
type BootMessage struct {
	Boot string `json:"boot"`
}

// ConfigMeter represents a meter in configuration
type ConfigMeter struct {
	SID             int    `json:"s_id"`
	MeterType       int    `json:"m_t"`
	MeterCode       string   `json:"m_id"`
	OptimizerCode   string   `json:"OptimizerID"`

}

// ConfMessage represents configuration sent to gateway
type ConfMessage struct {
	GatewayID string  `json:"GatewayID"`
	MeterCnt  int     `json:"m_cnt"`
	Meters    []ConfigMeter `json:"meters"`
}

// ConfAckMessage represents configuration acknowledgment
type ConfAckMessage struct {
	Status string `json:"status"`
}

// TimeMessage represents time synchronization message
type TimeMessage struct {
	Time string `json:"Time"`
}