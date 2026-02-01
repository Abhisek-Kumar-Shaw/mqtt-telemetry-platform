package payloads

// GatewayPayload represents incoming gateway telemetry JSON
type GatewayPayload struct {
	GatewayCode      string            `json:"GatewayCode"`
	FirmwareVersion  string            `json:"Firmware_V"`
	MeterID          string            `json:"meterID"`
	TimeStamp        interface{}       `json:"TimeStamp"`
	OptimizerDetails []OptimizerDetail `json:"OptimizerDetails"`
	Phases           map[string]Phase  `json:"Phases"`
	KVAH             interface{}       `json:"KVAH"`
	KWH              interface{}       `json:"KWH"`
	PF               interface{}       `json:"PF"`
}

type Phase struct {
	Voltage       interface{} `json:"Voltage"`
	Current       interface{} `json:"Current"`
	ActivePower   interface{} `json:"ActivePower"`
	PowerFactor   interface{} `json:"PowerFactor"`
	ApparentPower interface{} `json:"ApparentPower"`
}

type OptimizerDetail struct {
	TimeStamp       interface{} `json:"TimeStamp"`
	FirmwareVersion string      `json:"firmware_V"`
	RoomTemperature interface{} `json:"RoomTemperature"`
	RoomTempVoltage interface{} `json:"RoomTempVoltage"`
	Humidity        interface{} `json:"Humidity"`
	CoilTemperature interface{} `json:"CoilTemperature"`
	CoilTempVoltage interface{} `json:"CoilTempVoltage"`
	AcStatus        string      `json:"Ac_Status"`
	OptimizerID     string      `json:"OptimizerID"`
	OptimizerMode   string      `json:"OptimizerMode"`
	CompStatus      string      `json:"CompStatus"`
}