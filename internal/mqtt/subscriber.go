package mqtt

import (
	"context"
	"fmt"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/climatenextgen/POC_code/internal/mqtt/config"
	"github.com/climatenextgen/POC_code/internal/mqtt/router"
	"github.com/climatenextgen/POC_code/pkg/logger"
)

// Subscriber manages MQTT subscriptions
type Subscriber struct {
	client   mqtt.Client
	router   *router.TopicRouter
	logger   logger.Logger
	subscriptions []string
}

// NewSubscriber creates a new MQTT subscriber
func NewSubscriber(
	brokerURL string,
	clientID string,
	topicRouter *router.TopicRouter,
	logger logger.Logger,
) (*Subscriber, error) {
	opts := mqtt.NewClientOptions()
	opts.AddBroker(brokerURL)
	opts.SetClientID(clientID)
	opts.OnConnect = func(client mqtt.Client) {
		logger.Infof("Connected to MQTT broker:  %s", brokerURL)
	}
	opts.OnConnectionLost = func(client mqtt.Client, err error) {
		logger.Errorf("Lost connection to MQTT broker: %v", err)
	}

	client := mqtt.NewClient(opts)
	// Connect to broker
	token := client.Connect()
	if ! token.WaitTimeout(5000) {
		return nil, fmt.Errorf("failed to connect to MQTT broker")
	}
	print(client, "**********")
	if token.Error() != nil {
		return nil, token.Error()
	}

	subscriber := &Subscriber{
		client:        client,
		router:        topicRouter,
		logger:        logger,
	}

	return subscriber, nil
}

// Subscribe subscribes to all required topics
func (s *Subscriber) Subscribe() error {
	topicConfig := config.GetTopicConfig()
	
	topics := []string{
		topicConfig.Meter1Phase,
		topicConfig.Meter3Phase,
		topicConfig.GatewayTelemetry,
	}

	for _, topic := range topics {
		token := s.client.Subscribe(topic, 1, s.messageHandler)
		if !token.WaitTimeout(5000) {
			return fmt.Errorf("failed to subscribe to topic: %s", topic)
		}
		if token.Error() != nil {
			return token.Error()
		}
		s.logger.Infof("✓ Subscribed to topic:  %s", topic)
		s.subscriptions = append(s.subscriptions, topic)
	}

	return nil
}

// messageHandler handles incoming MQTT messages
func (s *Subscriber) messageHandler(client mqtt.Client, msg mqtt.Message) {
	ctx := context.Background()

	topic := msg.Topic()
	payload := msg.Payload()

	s.logger.Debugf("Received message on topic: %s (payload size: %d bytes)", topic, len(payload))

	// Route message to appropriate handler
	if err := s.router.Route(ctx, topic, payload); err != nil {
		s.logger. WithError(err).Errorf("Error routing message on topic: %s", topic)
	}
}

// Close disconnects from MQTT broker
func (s *Subscriber) Close() {
	if s.client != nil && s.client.IsConnected() {
		s.logger.Infof("Disconnecting from MQTT broker...")
		s.client.Disconnect(250)
		s.logger.Infof("Disconnected from MQTT broker")
	}
}

// IsConnected checks if subscriber is connected to MQTT broker
func (s *Subscriber) IsConnected() bool {
	return s.client != nil && s.client.IsConnected()
}