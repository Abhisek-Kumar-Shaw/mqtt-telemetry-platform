package payloads

// MeterPayloadMain represents incoming main meter JSON
type MeterPayloadMain struct {
	GatewayID    string        `json:"GatewayID"`
	Timestamp    interface{}   `json:"tms"`
	SubstationID interface{}   `json:"s_id"`
	MeterCode    interface{}   `json:"m_id"`
	MeterType    int           `json:"m_t"`
	MeterData    MeterDataMain `json:"m_data"`
}

type PhaseDataMain struct {
	Voltage     interface{} `json:"v"`
	Current     interface{} `json:"c"`
	PowerFactor interface{} `json:"pf"`
	KW          interface{} `json:"kw"`
	KVA         interface{} `json:"kva"`
}

type MeterDataMain struct {
	L1             PhaseDataMain `json:"L1"`
	L2             PhaseDataMain `json:"L2"`
	L3             PhaseDataMain `json:"L3"`
	Total          TotalDataMain `json:"total"`
	DemandActive   interface{}   `json:"md_act"`
	DemandReactive interface{}   `json:"md_rct"`
	DemandApparent interface{}   `json:"md_apt"`
}

type TotalDataMain struct {
	AvgVoltage     interface{} `json:"avg_v"`
	AvgCurrent     interface{} `json:"avg_c"`
	AvgPowerFactor interface{} `json:"avg_pf"`
	Frequency      interface{} `json:"freq"`
	KWH            interface{} `json:"kwh"`
	KVAH           interface{} `json:"kvah"`
}
