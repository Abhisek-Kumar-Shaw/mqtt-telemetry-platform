package repositories

type TelemetryWriteStatus string

const (
	TelemetryStored    TelemetryWriteStatus = "stored"
	TelemetryDuplicate TelemetryWriteStatus = "duplicate"
	TelemetryStale     TelemetryWriteStatus = "stale"
)

func (s TelemetryWriteStatus) String() string {
	return string(s)
}
