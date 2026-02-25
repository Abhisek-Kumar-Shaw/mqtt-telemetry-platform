package payloads

// MeterPayloadSchneider represents incoming Schneider meter JSON
type MeterPayloadSchneider struct {
	GatewayID    string             `json:"GatewayID"`
	Timestamp    interface{}        `json:"tms"`
	SubstationID interface{}        `json:"s_id"`
	MeterCode    interface{}        `json:"m_id"`
	MeterType    int                `json:"m_t"`
	MeterData    MeterDataSchneider `json:"m_data"`
}

type PhaseDataSchneider struct {
	Voltage       interface{} `json:"v"`
	Current       interface{} `json:"c"`
	ActivePower   interface{} `json:"act_p"`
	PowerFactor   interface{} `json:"pf"`
	ApparentPower interface{} `json:"apt_p"`
}

type MeterDataSchneider struct {
	L1    PhaseDataSchneider `json:"L1"`
	L2    PhaseDataSchneider `json:"L2"`
	L3    PhaseDataSchneider `json:"L3"`
	Total TotalDataSchneider `json:"total"`
}

type TotalDataSchneider struct {
	AvgPowerFactor interface{} `json:"avg_pf"`
	KWH            interface{} `json:"kwh"`
	KVAH           interface{} `json:"kvah"`
}
