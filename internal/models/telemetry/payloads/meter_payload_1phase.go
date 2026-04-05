package payloads

import "encoding/json"

// MeterPayload1Phase represents incoming single-phase meter JSON
type MeterPayload1Phase struct {
	Timestamp    interface{}     `json:"TimeStamp"`
	SubstationID interface{}     `json:"s_id"`
	MeterCode    interface{}     `json:"m_id"`
	MeterType    int             `json:"m_t"`
	MeterData    MeterData1Phase `json:"m_data"`
}

func (m *MeterPayload1Phase) UnmarshalJSON(data []byte) error {
	type Alias MeterPayload1Phase
	aux := struct {
		Alias
		TimestampAlt interface{} `json:"tms"`
		TimestampStd interface{} `json:"TimeStamp"`
	}{}

	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	*m = MeterPayload1Phase(aux.Alias)
	switch {
	case aux.TimestampAlt != nil:
		m.Timestamp = aux.TimestampAlt
	case aux.TimestampStd != nil:
		m.Timestamp = aux.TimestampStd
	}

	return nil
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
