package router

import (
	"context"
	"fmt"
	"strings"

	"github.com/climatenextgen/POC_code/internal/mqtt/handlers"
	"github.com/climatenextgen/POC_code/pkg/logger"
)

// TopicRouter routes MQTT messages to appropriate handlers
type TopicRouter struct {
	meter1PhaseHandler handlers.Handler
	meter3PhaseHandler handlers.Handler
	gatewayHandler     handlers.Handler
	logger             logger.Logger
}

// NewTopicRouter creates a new topic router
func NewTopicRouter(
	meter1PhaseHandler handlers.Handler,
	meter3PhaseHandler handlers.Handler,
	gatewayHandler handlers.Handler,
	logger             logger.Logger,
) *TopicRouter {
	return &TopicRouter{
		meter1PhaseHandler: meter1PhaseHandler,
		meter3PhaseHandler: meter3PhaseHandler,
		gatewayHandler:      gatewayHandler,
		logger:             logger,
	}
}

// Route directs MQTT messages to appropriate handler based on topic
// Topic format: devices/{meter_id|gateway_id}/{1meter|3meter|telemetry}
func (tr *TopicRouter) Route(ctx context.Context, topic string, payload []byte) error {
	tr.logger.Debugf("Routing message on topic: %s", topic)

	parts := strings.Split(topic, "/")

	if len(parts) != 3 || parts[0] != "devices" {
		return fmt.Errorf("invalid topic format: %s", topic)
	}

	// parts[0] = "devices"
	// parts[1] = {meter_id} or {gateway_id}
	// parts[2] = {1meter|3meter|telemetry}

	deviceType := parts[2]

	switch deviceType {
	case "1meter":
		tr.logger.Debugf("Routing to 1-phase meter handler")
		return tr.meter1PhaseHandler.Handle(ctx, payload)

	case "3meter":
		tr.logger.Debugf("Routing to 3-phase meter handler")
		return tr.meter3PhaseHandler.Handle(ctx, payload)

	case "telemetry":
		tr.logger.Debugf("Routing to gateway handler")
		return tr.gatewayHandler.Handle(ctx, payload)

	default:
		return fmt.Errorf("unknown device type: %s", deviceType)
	}
}