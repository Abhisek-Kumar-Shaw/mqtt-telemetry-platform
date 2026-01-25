package payloads

// MeterPayload1Phase represents incoming single-phase meter JSON
type MeterPayload1Phase struct {
	Timestamp    interface{}          `json:"TimeStamp"`
	SubstationID interface{}          `json:"s_id"`
	MeterID      interface{}          `json:"m_id"`
	MeterType    int                  `json:"m_t"` // Always = 1
	MeterData    MeterData1Phase      `json:"m_data"`
}

type MeterData1Phase struct {
	Voltage        interface{} `json:"v"`
	Current        interface{} `json:"c"`
	PowerFactor    interface{} `json:"pf"`
	KW             interface{} `json:"kw"`
	KWH            interface{} `json:"kwh"`
	KVA            interface{} `json:"kva"`
	KVAH           interface{} `json:"kvah"`
	DemandActive   interface{} `json:"md_act"`
	DemandReactive interface{} `json:"md_rct"`
	DemandApparent interface{} `json:"md_apt"`
}