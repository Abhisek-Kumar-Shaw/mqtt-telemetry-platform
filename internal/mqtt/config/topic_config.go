package config

// TopicConfig holds all MQTT topic patterns used in the project
type TopicConfig struct {
	// Telemetry Subscription Topics (incoming data)
	MeterMain        string
	Meter1Phase      string
	Meter3Phase      string
	MeterSchneider   string
	GatewayTelemetry string

	// Gateway Boot Flow Subscription Topics (incoming control messages)
	GatewayBoot    string
	GatewayConfAck string

	// Gateway Boot Flow Publishing Topics
	GatewayConf string
	GatewayTime string
}

// GetTopicConfig returns all MQTT topic patterns
func GetTopicConfig() TopicConfig {
	return TopicConfig{
		// Telemetry Subscription Topics
		MeterMain:        "gt/sub/+/m0",
		Meter1Phase:      "gt/sub/+/m1",
		Meter3Phase:      "gt/sub/+/m3",
		MeterSchneider:   "gt/sub/+/m2",
		GatewayTelemetry: "gt/sub/+/gateway",

		// Gateway Boot Flow Subscription Topics
		GatewayBoot:    "gt/sub/+/boot",
		GatewayConfAck: "gt/sub/+/conf_ack",

		// Gateway Boot Flow Publishing Topics
		GatewayConf: "gt/sub/%s/conf",
		GatewayTime: "gt/sub/%s/time",
	}
}

// GetBootFlowSubscriptionTopics returns only boot flow subscription topics
func GetBootFlowSubscriptionTopics() []string {
	cfg := GetTopicConfig()
	return []string{
		cfg.GatewayBoot,
		cfg.GatewayConfAck,
	}
}

// GetTelemetrySubscriptionTopics returns only telemetry subscription topics
func GetTelemetrySubscriptionTopics() []string {
	cfg := GetTopicConfig()
	return []string{
		cfg.MeterMain,
		cfg.Meter1Phase,
		cfg.Meter3Phase,
		cfg.MeterSchneider,
		cfg.GatewayTelemetry,
	}
}
