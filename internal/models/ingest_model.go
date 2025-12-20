package models

import (
	"fmt"
	"time"
)

// DevicePayload represents the incoming JSON payload from gateway devices.
type DevicePayload struct {
	GatewayID        string             `json:"GatewayID"`
	FirmwareVersion  string             `json:"Firmware_V"`
	MeterID          string             `json:"meterID"`
	TimeStamp        interface{}        `json:"TimeStamp"` // sometimes string or number
	OptimizerDetails []OptimizerDetail  `json:"OptimizerDetails"`
	Phases           map[string]Phase   `json:"Phases"`
	KVAH             interface{}        `json:"KVAH"` // sometimes string
	KWH              interface{}        `json:"KWH"`
	PF               interface{}        `json:"PF"`
	Raw              map[string]interface{} `json:"-"` // filled at runtime for raw JSON
}

// OptimizerDetail represents a single optimizer (sub-device) reading.
type OptimizerDetail struct {
	TimeStamp       interface{}           `json:"TimeStamp"`
	FirmwareVersion string                `json:"firmware_V"`
	RoomTemperature interface{}           `json:"RoomTemperature"`
	RoomTempVoltage interface{}           `json:"RoomTempVoltage"`
	Humidity        interface{}           `json:"Humidity"`
	CoilTemperature interface{}           `json:"CoilTemperature"`
	CoilTempVoltage interface{}           `json:"CoilTempVoltage"`
	AcStatus        string                `json:"Ac_Status"`
	OptimizerID     string                `json:"OptimizerID"`
	OptimizerMode   string                `json:"OptimizerMode"`
	CompStatus      string                `json:"CompStatus"`
	Raw             map[string]interface{} `json:"-"`
}

// Phase holds phase-level power metrics (Ph1/Ph2/Ph3).
type Phase struct {
	Voltage       interface{} `json:"Voltage"`
	Current       interface{} `json:"Current"`
	ActivePower   interface{} `json:"ActivePower"`
	PowerFactor   interface{} `json:"PowerFactor"`
	ApparentPower interface{} `json:"ApparentPower"`
}

// ParsedTime helper converts a TimeStamp field (string/number) to time.Time.
// If parsing fails it returns the zero time.
func ParsedTime(ts interface{}) time.Time {
	switch v := ts.(type) {
	case string:
		// try parse as integer seconds string
		// if empty -> zero
		if v == "" {
			return time.Time{}
		}
		// parse int
		var sec int64
		_, err := fmt.Sscanf(v, "%d", &sec)
		if err == nil {
			return time.Unix(sec, 0)
		}
		// try RFC formats
		t, err := time.Parse(time.RFC3339, v)
		if err == nil {
			return t
		}
	case float64:
		return time.Unix(int64(v), 0)
	case int64:
		return time.Unix(v, 0)
	case int:
		return time.Unix(int64(v), 0)
	}
	return time.Time{}
}