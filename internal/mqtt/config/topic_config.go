package config

// TopicConfig holds all MQTT topic patterns
type TopicConfig struct {
	Meter1Phase      string
	Meter3Phase      string
	GatewayTelemetry string
}

// GetTopicConfig returns subscriber patterns
func GetTopicConfig() TopicConfig {
	return TopicConfig{
		Meter1Phase:       "gt/sub/+/m1",
		Meter3Phase:      "gt/sub/+/m3",
		GatewayTelemetry: "gt/sub/+/gateway",
	}
}