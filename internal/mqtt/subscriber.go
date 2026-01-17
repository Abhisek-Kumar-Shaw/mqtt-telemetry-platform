package mqtt

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"strings"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sirupsen/logrus"

	"github.com/climatenextgen/POC_code/internal/database"
	"github.com/climatenextgen/POC_code/internal/models"
	apperrors "github.com/climatenextgen/POC_code/pkg/errors"
	"github.com/climatenextgen/POC_code/pkg/logger"
	"github.com/climatenextgen/POC_code/pkg/middleware"
)

// Subscriber is the MQTT ingestion subscriber.
type Subscriber struct {
	client mqtt.Client
	repo   *database.TelemetryRepository
	pool   *pgxpool.Pool
	topic  string
	qos    byte
	ctx    context.Context
	cancel context.CancelFunc
	log    *logrus.Logger
}

// NewSubscriber creates and connects an MQTT client and returns a Subscriber.
func NewSubscriber(brokerURL string, clientID string, pool *pgxpool.Pool, topic string, log *logrus.Logger) (*Subscriber, error) {
	// Add a random suffix to client ID to ensure uniqueness and avoid "session taken over" errors
	uniqueClientID := fmt.Sprintf("%s-%d", clientID, rand.Intn(100000))

	opts := mqtt.NewClientOptions()
	opts.AddBroker(brokerURL)
	opts.SetClientID(uniqueClientID)
	opts.SetCleanSession(true)
	opts.SetConnectTimeout(10 * time.Second)
	opts.SetAutoReconnect(true)
	opts.SetMaxReconnectInterval(5 * time.Second)
	opts.SetKeepAlive(30 * time.Second)
	opts.SetResumeSubs(true)

	sub := &Subscriber{
		pool:  pool,
		topic: topic,
		qos:   0, // Use QoS 0 for simplicity
		log:   log,
	}

	// message handler
	opts.OnConnect = func(c mqtt.Client) {
		log.Infof("Connected to MQTT broker %s", brokerURL)
		// subscribe
		if token := c.Subscribe(sub.topic, sub.qos, sub.onMessage); token.Wait() && token.Error() != nil {
			log.Errorf("mqtt subscribe error: %v", token.Error())
		} else {
			log.Infof("Subscribed to topic: %s", sub.topic)
		}
	}

	opts.OnConnectionLost = func(c mqtt.Client, err error) {
		log.Warnf("MQTT connection lost: %v", err)
	}

	opts.OnReconnecting = func(c mqtt.Client, opts *mqtt.ClientOptions) {
		log.Infof("MQTT reconnecting to %v", opts.Servers)
	}

	client := mqtt.NewClient(opts)
	sub.client = client

	if token := client.Connect(); token.Wait() && token.Error() != nil {
		return nil, fmt.Errorf("mqtt connect: %w", token.Error())
	}

	// create repo
	sub.repo = database.NewTelemetryRepository(pool)

	sub.ctx, sub.cancel = context.WithCancel(context.Background())

	return sub, nil
}

func (s *Subscriber) onMessage(_ mqtt.Client, msg mqtt.Message) {
	topic := msg.Topic()

	s.log.Debugf("MQTT message received | topic=%s | qos=%d | retained=%t", topic, msg.Qos(), msg.Retained())
	middleware.RecordMQTTMessageReceived(topic)

	// Parse incoming JSON into DevicePayload
	var payload models.DevicePayload
	if err := json.Unmarshal(msg.Payload(), &payload); err != nil {
		// try to capture raw map if json.Unmarshal into struct fails
		var raw map[string]interface{}
		if err2 := json.Unmarshal(msg.Payload(), &raw); err2 == nil {
			payload.Raw = raw
			// attempt to extract fields loosely
			if v, ok := raw["GatewayID"].(string); ok {
				payload.GatewayID = v
			}
			payload.TimeStamp = raw["TimeStamp"]
			payload.KVAH = raw["KVAH"]
			payload.KWH = raw["KWH"]
			payload.PF = raw["PF"]
			if od, ok := raw["OptimizerDetails"].([]interface{}); ok {
				for _, item := range od {
					if m, ok := item.(map[string]interface{}); ok {
						var o models.OptimizerDetail
						o.Raw = m
						if id, ok := m["OptimizerID"].(string); ok {
							o.OptimizerID = id
						}
						o.TimeStamp = m["TimeStamp"]
						o.RoomTemperature = m["RoomTemperature"]
						o.RoomTempVoltage = m["RoomTempVoltage"]
						o.Humidity = m["Humidity"]
						o.CoilTemperature = m["CoilTemperature"]
						o.CoilTempVoltage = m["CoilTempVoltage"]
						if s, ok := m["Ac_Status"].(string); ok {
							o.AcStatus = s
						}
						if s, ok := m["OptimizerMode"].(string); ok {
							o.OptimizerMode = s
						}
						if s, ok := m["CompStatus"].(string); ok {
							o.CompStatus = s
						}
						payload.OptimizerDetails = append(payload.OptimizerDetails, o)
					}
				}
			}
		} else {
			s.log.WithError(apperrors.Wrap(err, apperrors.ErrCodeDataParsing, "Failed to parse MQTT payload")).Error("Message parsing failed")
			middleware.RecordMQTTMessageProcessed(topic, false)
			return
		}
	} else {
		// Fill raw map for persistence
		var raw map[string]interface{}
		if err := json.Unmarshal(msg.Payload(), &raw); err == nil {
			payload.Raw = raw
			// also populate each optimizer Raw
			for i := range payload.OptimizerDetails {
				if m, ok := raw["OptimizerDetails"].([]interface{}); ok && i < len(m) {
					if mm, ok := m[i].(map[string]interface{}); ok {
						payload.OptimizerDetails[i].Raw = mm
					}
				}
			}
		}
	}

	// Insert gateway telemetry
	ctx, cancel := context.WithTimeout(s.ctx, 10*time.Second)
	defer cancel()

	if err := s.repo.InsertGatewayTelemetry(ctx, &payload); err != nil {
		s.log.WithError(err).WithField("gateway_id", payload.GatewayID).Error("Failed to insert gateway telemetry")
		middleware.RecordMQTTMessageProcessed(topic, false)
		// don't return - still attempt optimizer inserts
	} else {
		middleware.RecordMQTTMessageProcessed(topic, true)
	}

	// Insert each optimizer telemetry
	for idx := range payload.OptimizerDetails {
		od := &payload.OptimizerDetails[idx]
		// if optimizer_id empty, skip
		if strings.TrimSpace(od.OptimizerID) == "" {
			logger.Warnf("optimizer detail missing OptimizerID, skipping: %+v", od.Raw)
			continue
		}
		if err := s.repo.InsertOptimizerTelemetry(ctx, payload.GatewayID, od); err != nil {
			logger.Errorf("failed to insert optimizer telemetry for %s: %v", od.OptimizerID, err)
		}
	}
}

// Close cleanly disconnects the MQTT client.
func (s *Subscriber) Close() {
	if s.cancel != nil {
		s.cancel()
	}
	if s.client != nil && s.client.IsConnected() {
		s.client.Disconnect(250)
	}
}
