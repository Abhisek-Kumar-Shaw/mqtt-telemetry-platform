package repositories

import (
	"context"

	"github.com/climatenextgen/POC_code/internal/models/telemetry/stored"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/climatenextgen/POC_code/pkg/logger"
)

// TelemetryGatewayRepository handles gateway telemetry
type TelemetryGatewayRepository struct {
	pool *pgxpool.Pool
	logger logger.Logger
}

// NewTelemetryGatewayRepository creates a new repository
func NewTelemetryGatewayRepository(pool *pgxpool.Pool, log logger.Logger) *TelemetryGatewayRepository {
	return &TelemetryGatewayRepository{pool: pool, logger: log}
}

// Insert stores gateway telemetry
func (r *TelemetryGatewayRepository) Insert(ctx context.Context, t *stored.TelemetryGateway) error {
	sql := `
INSERT INTO gateway_telemetry (
    time, gateway_id, location_id, state_id, organization_id,
    kvah, kwh, power_factor,
    ph1_voltage, ph1_current, ph1_active_power, ph1_apparent_power, ph1_power_factor,
    ph2_voltage, ph2_current, ph2_active_power, ph2_apparent_power, ph2_power_factor,
    ph3_voltage, ph3_current, ph3_active_power, ph3_apparent_power, ph3_power_factor
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18,
    $19, $20, $21, $22, $23
)
`

	_, err := r.pool.Exec(ctx, sql,
		t.Time, t.GatewayID, t.LocationID, t. StateID, t.OrganizationID,
		t. KVAH, t.KWH, t.PowerFactor,
		t.Ph1Voltage, t.Ph1Current, t.Ph1ActivePower, t.Ph1ApparentPower, t.Ph1PowerFactor,
		t.Ph2Voltage, t.Ph2Current, t.Ph2ActivePower, t.Ph2ApparentPower, t.Ph2PowerFactor,
		t.Ph3Voltage, t.Ph3Current, t.Ph3ActivePower, t.Ph3ApparentPower, t.Ph3PowerFactor,
	)

	return err
}