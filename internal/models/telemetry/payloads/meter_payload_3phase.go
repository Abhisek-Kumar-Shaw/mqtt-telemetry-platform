package payloads

// MeterPayload3Phase represents incoming three-phase meter JSON
type MeterPayload3Phase struct {
	Timestamp    interface{}          `json:"TimeStamp"`
	SubstationID interface{}          `json:"s_id"`
	MeterID      interface{}          `json:"m_id"`
	MeterType    int                  `json:"m_t"` // Always = 3
	MeterData    MeterData3Phase      `json:"m_data"`
}

type MeterData3Phase struct {
	L1             PhaseData   `json:"L1"`
	L2             PhaseData   `json:"L2"`
	L3             PhaseData   `json:"L3"`
	Total          Total3Phase `json:"total"`
	DemandActive   interface{} `json:"md_act"`
	DemandReactive interface{} `json:"md_rct"`
	DemandApparent interface{} `json:"md_apt"`
}

type PhaseData struct {
	Voltage     interface{} `json:"v"`
	Current     interface{} `json:"c"`
	PowerFactor interface{} `json:"pf"`
	KW          interface{} `json:"kw"`
	KVA         interface{} `json:"kva"`
}

type Total3Phase struct {
	AvgVoltage     interface{} `json:"avg_v"`
	AvgCurrent     interface{} `json:"avg_c"`
	AvgPowerFactor interface{} `json:"avg_pf"`
	Frequency      interface{} `json:"freq"`
	KWH            interface{} `json:"kwh"`
	KVAH           interface{} `json:"kvah"`
}