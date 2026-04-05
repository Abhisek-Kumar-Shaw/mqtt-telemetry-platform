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
	meterMainHandler      handlers.Handler
	meter1PhaseHandler    handlers.Handler
	meter3PhaseHandler    handlers.Handler
	meterSchneiderHandler handlers.Handler
	gatewayHandler        handlers.Handler
	bootHandler           *handlers.BootHandler
	logger                logger.Logger
}

// NewTopicRouter creates a new topic router
func NewTopicRouter(
	meterMainHandler handlers.Handler,
	meter1PhaseHandler handlers.Handler,
	meter3PhaseHandler handlers.Handler,
	meterSchneiderHandler handlers.Handler,
	gatewayHandler handlers.Handler,
	bootHandler *handlers.BootHandler,
	logger logger.Logger,
) *TopicRouter {
	return &TopicRouter{
		meterMainHandler:      meterMainHandler,
		meter1PhaseHandler:    meter1PhaseHandler,
		meter3PhaseHandler:    meter3PhaseHandler,
		meterSchneiderHandler: meterSchneiderHandler,
		gatewayHandler:        gatewayHandler,
		bootHandler:           bootHandler,
		logger:                logger,
	}
}

// Route directs MQTT messages to appropriate handler based on topic
// Topic format: gt/sub/gateway_code/{m0|m1|m2|m3|gateway|boot|conf_ack}
func (tr *TopicRouter) Route(ctx context.Context, topic string, payload []byte) error {
	tr.logger.Debugf("Routing message on topic: %s", topic)
	parts := strings.Split(topic, "/")

	if len(parts) != 4 || parts[0] != "gt" || parts[1] != "sub" {
		return fmt.Errorf("invalid topic format: %s", topic)
	}

	// parts[0] = "gt"
	// parts[1] = "sub"
	// parts[2] = gateway_code
	// parts[3] = "m0" or "m1" or "m2" or "m3" or "gateway" or "boot" or "conf_ack"
	gatewayCode := parts[2]
	deviceType := parts[3]
	tr.logger.Debugf("Topic parsed: gateway_code=%s, type=%s", gatewayCode, deviceType)

	switch deviceType {
	case "m0":
		tr.logger.Debugf("Routing to main meter handler for gateway: %s", gatewayCode)
		return tr.meterMainHandler.Handle(ctx, gatewayCode, payload)

	case "m1":
		tr.logger.Debugf("Routing to meter 1-phase handler for gateway: %s", gatewayCode)
		return tr.meter1PhaseHandler.Handle(ctx, gatewayCode, payload)

	case "m3":
		tr.logger.Debugf("Routing to meter 3-phase handler for gateway: %s", gatewayCode)
		return tr.meter3PhaseHandler.Handle(ctx, gatewayCode, payload)

	case "m2":
		tr.logger.Debugf("Routing to Schneider meter handler for gateway: %s", gatewayCode)
		return tr.meterSchneiderHandler.Handle(ctx, gatewayCode, payload)

	case "gateway":
		tr.logger.Debugf("Routing to gateway handler for gateway: %s", gatewayCode)
		return tr.gatewayHandler.Handle(ctx, gatewayCode, payload)

	case "boot":
		tr.logger.Debugf("Routing to boot handler for gateway: %s", gatewayCode)
		if tr.bootHandler == nil {
			return fmt.Errorf("boot handler not initialized")
		}
		tr.bootHandler.HandleBoot(topic, payload)
		return nil

	case "conf_ack":
		tr.logger.Debugf("Routing to conf_ack handler for gateway: %s", gatewayCode)
		if tr.bootHandler == nil {
			return fmt.Errorf("boot handler not initialized")
		}
		tr.bootHandler.HandleConfAck(topic, payload)
		return nil

	default:
		return fmt.Errorf("unknown device type: %s", deviceType)
	}
}

// SetBootHandler sets the boot handler after it's created
func (tr *TopicRouter) SetBootHandler(bootHandler *handlers.BootHandler) {
	tr.bootHandler = bootHandler
}
