package mqtt

import (
	"context"
	"fmt"
	"time"

	"github.com/climatenextgen/POC_code/internal/mqtt/config"
	"github.com/climatenextgen/POC_code/internal/mqtt/router"
	"github.com/climatenextgen/POC_code/pkg/logger"
	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// Subscriber manages MQTT subscriptions
type Subscriber struct {
	client        mqtt.Client
	router        *router.TopicRouter
	logger        logger.Logger
	subscriptions []string
}

// NewSubscriber creates a new MQTT subscriber
func NewSubscriber(
	brokerURL string,
	clientID string,
	topicRouter *router.TopicRouter,
	log logger.Logger,
) (*Subscriber, error) {
	opts := mqtt.NewClientOptions()
	opts.AddBroker(brokerURL)
	opts.SetClientID(clientID)

	// IMPROVED: Better connection options
	opts.SetKeepAlive(60 * time.Second)
	opts.SetDefaultPublishHandler(func(client mqtt.Client, msg mqtt.Message) {
		log.Debugf("Unhandled message on topic: %s", msg.Topic())
	})
	opts.SetPingTimeout(10 * time.Second)
	opts.SetConnectTimeout(10 * time.Second)
	opts.SetAutoReconnect(true)
	opts.SetMaxReconnectInterval(10 * time.Second)

	opts.OnConnect = func(client mqtt.Client) {
		log.Infof("✓ Connected to MQTT broker: %s", brokerURL)
	}
	opts.OnConnectionLost = func(client mqtt.Client, err error) {
		log.Errorf("Lost connection to MQTT broker: %v", err)
	}
	opts.OnReconnecting = func(client mqtt.Client, opts *mqtt.ClientOptions) {
		log.Warnf("Reconnecting to MQTT broker...")
	}

	log.Infof("Creating MQTT client for broker: %s", brokerURL)
	client := mqtt.NewClient(opts)

	// Connect with better error handling
	log.Infof("Attempting to connect to MQTT broker at %s...", brokerURL)
	token := client.Connect()

	// Wait for connection with 15 second timeout
	if !token.WaitTimeout(15 * time.Second) {
		return nil, fmt.Errorf("MQTT connection timeout: broker not responding within 15 seconds")
	}

	if token.Error() != nil {
		return nil, fmt.Errorf("MQTT connection error: %w", token.Error())
	}

	log.Infof("✓ MQTT client connected successfully")

	subscriber := &Subscriber{
		client:        client,
		router:        topicRouter,
		logger:        log,
		subscriptions: []string{},
	}

	return subscriber, nil
}

// Subscribe subscribes to all required topics
func (s *Subscriber) Subscribe() error {
	topicConfig := config.GetTopicConfig()

	topics := []string{
		topicConfig.MeterMain,
		topicConfig.Meter1Phase,
		topicConfig.Meter3Phase,
		topicConfig.MeterSchneider,
		topicConfig.GatewayTelemetry,
		topicConfig.GatewayBoot,
		topicConfig.GatewayConfAck,
	}

	for _, topic := range topics {
		s.logger.Infof("Subscribing to topic: %s", topic)
		token := s.client.Subscribe(topic, 1, s.messageHandler)

		if !token.WaitTimeout(5 * time.Second) {
			return fmt.Errorf("subscription timeout for topic: %s", topic)
		}
		if token.Error() != nil {
			return fmt.Errorf("failed to subscribe to topic %s: %w", topic, token.Error())
		}
		s.logger.Infof("✓ Subscribed to topic: %s", topic)
		s.subscriptions = append(s.subscriptions, topic)
	}

	return nil
}

// messageHandler handles incoming MQTT messages
func (s *Subscriber) messageHandler(client mqtt.Client, msg mqtt.Message) {
	ctx := context.Background()

	topic := msg.Topic()
	payload := msg.Payload()
	//  CORRECT: Use fmt.Sprintf or string conversion
	s.logger.Debugf("Received message on topic: %s (payload size: %d bytes)", topic, len(payload))

	// Route message to appropriate handler
	if err := s.router.Route(ctx, topic, payload); err != nil {
		s.logger.WithError(err).Errorf("Error routing message on topic: %s", topic)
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

// GetMQTTClient returns the MQTT client
func (s *Subscriber) GetMQTTClient() mqtt.Client {
	return s.client
}
