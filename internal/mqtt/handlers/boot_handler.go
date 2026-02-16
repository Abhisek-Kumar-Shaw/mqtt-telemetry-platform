package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/climatenextgen/POC_code/internal/database/repositories"
	"github.com/climatenextgen/POC_code/internal/models/devices"
	"github.com/climatenextgen/POC_code/internal/mqtt/config"
	"github.com/climatenextgen/POC_code/pkg/logger"
	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/jackc/pgx/v5/pgxpool"
)

// BootHandler handles gateway boot flow
type BootHandler struct {
	pool        *pgxpool.Pool
	bootRepo    *repositories.GatewayBootRepository
	gatewayRepo *repositories.GatewayRepository
	meterRepo   *repositories.MeterRepository
	logger      logger.Logger
	mqttClient  mqtt.Client
}

// NewBootHandler creates a new boot handler
func NewBootHandler(
	pool *pgxpool.Pool,
	bootRepo *repositories.GatewayBootRepository,
	gatewayRepo *repositories.GatewayRepository,
	meterRepo *repositories.MeterRepository,
	mqttClient mqtt.Client,
	log logger.Logger,
) *BootHandler {
	return &BootHandler{
		pool:        pool,
		bootRepo:    bootRepo,
		gatewayRepo: gatewayRepo,
		meterRepo:   meterRepo,
		logger:      log,
		mqttClient:  mqttClient,
	}
}

// HandleBoot handles incoming boot message
func (h *BootHandler) HandleBoot(topic string, payload []byte) {
	gatewayCode := extractGatewayCode(topic)

	if gatewayCode == "" {
		h.logger.Warnf("Invalid boot topic: %s", topic)
		return
	}

	var bootMsg devices.BootMessage
	if err := json.Unmarshal(payload, &bootMsg); err != nil {
		h.logger.Errorf("Failed to parse boot message: %v", err)
		return
	}

	h.logger.Infof("🔌 Boot message received for gateway code: %s", gatewayCode)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Get gateway details from gateway_code using repository
	gateway, err := h.gatewayRepo.GetByCode(ctx, gatewayCode)
	if err != nil {
		h.logger.Errorf("Failed to get gateway for code %s: %v", gatewayCode, err)
		return
	}

	h.logger.Infof("Gateway ID resolved: %s", gateway.GatewayID)

	// Record boot
	if err := h.bootRepo.RecordBoot(ctx, gateway.GatewayID); err != nil {
		h.logger.Errorf("Failed to record boot: %v", err)
		return
	}

	// Publish configuration
	h.publishConfiguration(ctx, gateway.GatewayID, gatewayCode)
}

// HandleConfAck handles configuration acknowledgment
func (h *BootHandler) HandleConfAck(topic string, payload []byte) {
	gatewayCode := extractGatewayCode(topic)

	if gatewayCode == "" {
		h.logger.Warnf("Invalid conf_ack topic: %s", topic)
		return
	}

	var confAck devices.ConfAckMessage
	if err := json.Unmarshal(payload, &confAck); err != nil {
		h.logger.Errorf("Failed to parse conf_ack message: %v", err)
		return
	}
	status := confAck.Status == "true" || confAck.Status == "1"
	
	if !status {
		h.logger.Warnf("Configuration failed for gateway code: %s", gatewayCode)
		return
	}

	h.logger.Infof("Conf ACK received for gateway code: %s", gatewayCode)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Get gateway details from gateway_code using repository
	gateway, err := h.gatewayRepo.GetByCode(ctx, gatewayCode)
	if err != nil {
		h.logger.Errorf("Failed to get gateway for code %s: %v", gatewayCode, err)
		return
	}

	// Record conf ack
	if err := h.bootRepo.RecordConfAck(ctx, gateway.GatewayID); err != nil {
		h.logger.Errorf("Failed to record conf ack: %v", err)
		return
	}

	// Publish time sync
	h.publishTimeSync(gateway.GatewayID, gatewayCode)
}

// publishConfiguration publishes configuration to gateway
func (h *BootHandler) publishConfiguration(ctx context.Context, gatewayID string, gatewayCode string) {
	h.logger.Infof("Publishing configuration for gateway: %s", gatewayID)

	// Get meters for this gateway using MeterRepository
	meters, err := h.meterRepo.GetByGatewayID(ctx, gatewayID)
	if err != nil {
		h.logger.Errorf("Failed to fetch meters: %v", err)
		return
	}

	// Convert devices.Meter to devices.ConfigMeter
	var configMeters []devices.ConfigMeter
	for _, meter := range meters {

		configMeters = append(configMeters, devices.ConfigMeter{
			SID:       meter.SubstationID,
			MeterType: meter.MeterType,
			MeterCode: meter.MeterCode,
			OptimizerCode: meter.OptimizerCode,
		})
	}

	// Build configuration message
	confMsg := devices.ConfMessage{
		GatewayID: gatewayCode,
		MeterCnt:  len(configMeters),
		Meters:    configMeters,
	}

	payload, _ := json.Marshal(confMsg)

	// Get topic pattern from config and format it with gateway code
	topicCfg := config.GetTopicConfig()
	topic := fmt.Sprintf(topicCfg.GatewayConf, gatewayCode)
	
	if token := h.mqttClient.Publish(topic, 1, false, payload); token.Wait() && token.Error() != nil {
		h.logger.Errorf("Failed to publish configuration: %v", token.Error())
		return
	}

	h.logger.Infof("Configuration published to gateway: %s (topic: %s)", gatewayID, topic)

	// Record conf sent
	if err := h.bootRepo.RecordConfSent(context.Background(), gatewayID); err != nil {
		h.logger.Errorf("Failed to record conf sent: %v", err)
	}
}

// publishTimeSync publishes time synchronization message
func (h *BootHandler) publishTimeSync(gatewayID string, gatewayCode string) {
	h.logger.Infof("Publishing time sync for gateway: %s", gatewayID)

	unixTime := time.Now().Unix()
	timeMsg := devices.TimeMessage{
		Time: fmt.Sprintf("%d", unixTime),
	}

	payload, _ := json.Marshal(timeMsg)

	// Get topic pattern from config and format it with gateway code
	topicCfg := config.GetTopicConfig()
	topic := fmt.Sprintf(topicCfg.GatewayTime, gatewayCode)
	
	if token := h.mqttClient.Publish(topic, 1, false, payload); token.Wait() && token.Error() != nil {
		h.logger.Errorf("Failed to publish time sync: %v", token.Error())
		return
	}

	h.logger.Infof("Time sync published to gateway: %s (topic: %s)", gatewayID, topic)

	// Record time sync
	if err := h.bootRepo.RecordTimeSync(context.Background(), gatewayID, unixTime); err != nil {
		h.logger.Errorf("Failed to record time sync: %v", err)
	}
}

// extractGatewayCode extracts gateway code from topic
func extractGatewayCode(topic string) string {
	// Topic format: gt/sub/{GatewayCode}/[boot|conf_ack]
	parts := strings.Split(topic, "/")
	if len(parts) >= 3 && parts[0] == "gt" && parts[1] == "sub" {
		return parts[2]
	}
	return ""
}
