package payloads

import "encoding/json"

// MeterPayload3Phase represents incoming three-phase meter JSON
type MeterPayload3Phase struct {
	Timestamp    interface{}     `json:"TimeStamp"`
	SubstationID interface{}     `json:"s_id"`
	MeterCode    interface{}     `json:"m_id"`
	MeterType    int             `json:"m_t"`
	MeterData    MeterData3Phase `json:"m_data"`
}

func (m *MeterPayload3Phase) UnmarshalJSON(data []byte) error {
	type Alias MeterPayload3Phase
	aux := struct {
		Alias
		TimestampAlt interface{} `json:"tms"`
		TimestampStd interface{} `json:"TimeStamp"`
	}{}

	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	*m = MeterPayload3Phase(aux.Alias)
	switch {
	case aux.TimestampAlt != nil:
		m.Timestamp = aux.TimestampAlt
	case aux.TimestampStd != nil:
		m.Timestamp = aux.TimestampStd
	}

	return nil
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
