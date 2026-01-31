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
	logger logger.Logger,
) *TopicRouter {
	return &TopicRouter{
		meter1PhaseHandler: meter1PhaseHandler,
		meter3PhaseHandler: meter3PhaseHandler,
		gatewayHandler:     gatewayHandler,
		logger:             logger,
	}
}

// Route directs MQTT messages to appropriate handler based on topic
// Topic format: gt/sub/gateway_id/{1m|3m|gateway}
func (tr *TopicRouter) Route(ctx context.Context, topic string, payload []byte) error {
	tr.logger.Debugf("Routing message on topic: %s", topic)
	print(payload,"+++++++++++++")
	parts := strings.Split(topic, "/")

	if len(parts) != 4 || parts[0] != "gt" || parts[1] != "sub" {
		return fmt.Errorf("invalid topic format: %s", topic)
	}

	// parts[0] = "gt"
	// parts[1] = "sub"
	// parts[2] = gateway_id
	// parts[3] = "m1" or "m3" or "gateway"
	gatewayID := parts[2]
	deviceType := parts[3]
	tr.logger.Debugf("Topic parsed: gateway_id=%s, type=%s", gatewayID, deviceType)

	switch deviceType {
	case "1m":
		tr.logger.Debugf("Routing to meter 1-phase handler for gateway: %s", gatewayID)
		return tr.meter1PhaseHandler.Handle(ctx, gatewayID, payload)

	case "3m":
		tr.logger.Debugf("Routing to meter 3-phase handler for gateway: %s", gatewayID)
		return tr.meter3PhaseHandler.Handle(ctx, gatewayID, payload)
	case "gateway":
		tr.logger.Debugf("Routing to gateway handler for gateway: %s", gatewayID)
		return tr.gatewayHandler.Handle(ctx, gatewayID, payload)

	default:
		return fmt.Errorf("unknown device type: %s", deviceType)
	}
}
