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
		Meter1Phase:       "devices/+/1meter",
		Meter3Phase:      "devices/+/3meter",
		GatewayTelemetry: "devices/+/telemetry",
	}
}