package payloads

import "encoding/json"

// MeterPayloadMain represents incoming main meter JSON
type MeterPayloadMain struct {
	GatewayID    string        `json:"GatewayID"`
	Timestamp    interface{}   `json:"tms"`
	SubstationID interface{}   `json:"s_id"`
	MeterCode    interface{}   `json:"m_id"`
	MeterType    int           `json:"m_t"`
	MeterData    MeterDataMain `json:"m_data"`
}

func (m *MeterPayloadMain) UnmarshalJSON(data []byte) error {
	type Alias MeterPayloadMain
	aux := struct {
		Alias
		TimestampAlt interface{} `json:"tms"`
		TimestampStd interface{} `json:"TimeStamp"`
	}{}

	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	*m = MeterPayloadMain(aux.Alias)
	switch {
	case aux.TimestampAlt != nil:
		m.Timestamp = aux.TimestampAlt
	case aux.TimestampStd != nil:
		m.Timestamp = aux.TimestampStd
	}

	return nil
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

func (m MeterDataMain) HasStructuredData() bool {
	return m.L1.HasValues() || m.L2.HasValues() || m.L3.HasValues() || m.Total.HasValues()
}

func (p PhaseDataMain) HasValues() bool {
	return p.Voltage != nil || p.Current != nil || p.PowerFactor != nil || p.KW != nil || p.KVA != nil
}

type TotalDataMain struct {
	AvgVoltage     interface{} `json:"avg_v"`
	AvgCurrent     interface{} `json:"avg_c"`
	AvgPowerFactor interface{} `json:"avg_pf"`
	Frequency      interface{} `json:"freq"`
	KWH            interface{} `json:"kwh"`
	KVAH           interface{} `json:"kvah"`
}

func (t TotalDataMain) HasValues() bool {
	return t.AvgVoltage != nil || t.AvgCurrent != nil || t.AvgPowerFactor != nil || t.Frequency != nil || t.KWH != nil || t.KVAH != nil
}
