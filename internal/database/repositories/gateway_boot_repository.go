package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/climatenextgen/POC_code/pkg/logger"
)

// GatewayBootRepository handles gateway boot status
type GatewayBootRepository struct {
	pool   *pgxpool.Pool
	logger logger.Logger
}

// NewGatewayBootRepository creates a new repository
func NewGatewayBootRepository(pool *pgxpool.Pool, log logger.Logger) *GatewayBootRepository {
	return &GatewayBootRepository{
		pool:   pool,
		logger: log,
	}
}

// RecordBoot records or updates gateway boot
func (r *GatewayBootRepository) RecordBoot(ctx context.Context, gatewayID string) error {
	query := `
		INSERT INTO gateway_boot_status 
			(gateway_id, boot_count, last_boot_timestamp, boot_status, updated_at)
		VALUES 
			($1, 1, $2, 'BOOTED', $2)
		ON CONFLICT (gateway_id) DO UPDATE SET
			boot_count = gateway_boot_status.boot_count + 1,
			last_boot_timestamp = $2,
			boot_status = 'BOOTED',
			updated_at = $2
	`

	_, err := r.pool.Exec(ctx, query, gatewayID, time.Now())
	if err != nil {
		r.logger.Errorf("Failed to record boot for gateway %s: %v", gatewayID, err)
		return fmt.Errorf("record boot: %w", err)
	}

	r.logger.Infof("Boot recorded for gateway: %s", gatewayID)
	return nil
}

// RecordConfSent updates status after sending configuration
func (r *GatewayBootRepository) RecordConfSent(ctx context.Context, gatewayID string) error {
	query := `
		UPDATE gateway_boot_status
		SET 
			conf_sent_at = NOW(),
			boot_status = 'CONF_SENT',
			updated_at = NOW()
		WHERE gateway_id = $1
	`

	_, err := r.pool.Exec(ctx, query, gatewayID)
	if err != nil {
		r.logger.Errorf("Failed to record conf sent: %v", err)
		return fmt.Errorf("record conf sent: %w", err)
	}

	return nil
}

// RecordConfAck updates status after receiving acknowledgment
func (r *GatewayBootRepository) RecordConfAck(ctx context.Context, gatewayID string) error {
	query := `
		UPDATE gateway_boot_status
		SET 
			conf_ack_received_at = NOW(),
			boot_status = 'CONF_ACKNOWLEDGED',
			updated_at = NOW()
		WHERE gateway_id = $1
	`

	_, err := r.pool.Exec(ctx, query, gatewayID)
	if err != nil {
		r.logger.Errorf("Failed to record conf ack: %v", err)
		return fmt.Errorf("record conf ack: %w", err)
	}

	r.logger.Infof("Conf ACK recorded for gateway: %s", gatewayID)
	return nil
}

// RecordTimeSync updates status after time synchronization
func (r *GatewayBootRepository) RecordTimeSync(ctx context.Context, gatewayID string, unixTime int64) error {
	query := `
		UPDATE gateway_boot_status
		SET 
			last_time_sync = $2,
			boot_status = 'SYNCED',
			updated_at = NOW()
		WHERE gateway_id = $1
	`

	_, err := r.pool.Exec(ctx, query, gatewayID, unixTime)
	if err != nil {
		r.logger.Errorf("Failed to record time sync: %v", err)
		return fmt.Errorf("record time sync: %w", err)
	}

	r.logger.Infof("Time sync recorded for gateway: %s", gatewayID)
	return nil
}