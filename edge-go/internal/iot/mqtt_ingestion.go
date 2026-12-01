package iot

import (
	"context"
	"encoding/json"
	"log"
	"sync"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"mes/edge-go/internal/model"
	"mes/edge-go/internal/telemetry"
)

// MqttPacketRecord stores a recent MQTT packet in a bounded ring buffer.
type MqttPacketRecord struct {
	Topic      string         `json:"topic"`
	ReceivedAt string         `json:"receivedAt"`
	Payload    map[string]any `json:"payload"`
}

// MqttIngestionService subscribes to industrial MQTT topics and feeds TelemetryIngestionService.
type MqttIngestionService struct {
	brokerURL string
	telemetry *telemetry.IngestionService
	selector  *IngestSourceSelector

	mu        sync.RWMutex
	client    mqtt.Client
	connected bool
	packets   []MqttPacketRecord
	maxBuffer int
}

func NewMqttIngestionService(brokerURL string, tele *telemetry.IngestionService, selector *IngestSourceSelector) *MqttIngestionService {
	return &MqttIngestionService{
		brokerURL: brokerURL,
		telemetry: tele,
		selector:  selector,
		maxBuffer: 100,
		packets:   make([]MqttPacketRecord, 0, 100),
	}
}

func (m *MqttIngestionService) Start(ctx context.Context) {
	opts := mqtt.NewClientOptions().
		AddBroker(m.brokerURL).
		SetClientID("mes-edge-go-" + time.Now().Format("150405")).
		SetAutoReconnect(true).
		SetConnectRetry(true).
		SetConnectRetryInterval(5 * time.Second)

	opts.OnConnect = func(c mqtt.Client) {
		m.mu.Lock()
		m.connected = true
		m.mu.Unlock()
		log.Printf("[mqtt-ingestion] connected to %s", m.brokerURL)
		if tok := c.Subscribe("factory/#", 1, m.handleMessage(ctx)); tok.Wait() && tok.Error() != nil {
			log.Printf("[mqtt-ingestion] subscribe error: %v", tok.Error())
		}
	}
	opts.OnConnectionLost = func(_ mqtt.Client, err error) {
		m.mu.Lock()
		m.connected = false
		m.mu.Unlock()
		log.Printf("[mqtt-ingestion] connection lost: %v", err)
	}

	client := mqtt.NewClient(opts)
	m.mu.Lock()
	m.client = client
	m.mu.Unlock()

	if tok := client.Connect(); tok.Wait() && tok.Error() != nil {
		log.Printf("[mqtt-ingestion] initial connect deferred: %v", tok.Error())
	}
}

func (m *MqttIngestionService) Stop() {
	m.mu.RLock()
	c := m.client
	m.mu.RUnlock()
	if c != nil && c.IsConnected() {
		c.Disconnect(250)
	}
}

func (m *MqttIngestionService) handleMessage(ctx context.Context) mqtt.MessageHandler {
	return func(_ mqtt.Client, msg mqtt.Message) {
		var raw map[string]any
		_ = json.Unmarshal(msg.Payload(), &raw)

		m.recordPacket(msg.Topic(), raw)

		var payload Euromap77Payload
		if err := json.Unmarshal(msg.Payload(), &payload); err != nil {
			return
		}
		ev, err := MapEuromap77ToNormalizedEvent(payload, msg.Topic())
		if err != nil {
			return
		}
		if m.selector != nil {
			m.selector.RecordPacket(ev.MachineID)
		}
		if m.telemetry != nil {
			_, _ = m.telemetry.IngestEvent(ctx, ev)
		}
	}
}

func (m *MqttIngestionService) recordPacket(topic string, payload map[string]any) {
	rec := MqttPacketRecord{
		Topic:      topic,
		ReceivedAt: time.Now().UTC().Format(time.RFC3339Nano),
		Payload:    payload,
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.packets) >= m.maxBuffer {
		m.packets = append(m.packets[1:], rec)
	} else {
		m.packets = append(m.packets, rec)
	}
}

func (m *MqttIngestionService) GetStatus() map[string]any {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return map[string]any{
		"connected":    m.connected,
		"brokerUrl":    m.brokerURL,
		"packetCount":  len(m.packets),
		"subscribedTo": "factory/#",
	}
}

func (m *MqttIngestionService) GetRecentPackets(machineCode string, limit int) []MqttPacketRecord {
	if limit <= 0 {
		limit = 20
	}
	m.mu.RLock()
	defer m.mu.RUnlock()

	filtered := make([]MqttPacketRecord, 0, limit)
	for i := len(m.packets) - 1; i >= 0 && len(filtered) < limit; i-- {
		p := m.packets[i]
		if machineCode != "" && ExtractMachineCodeFromTopic(p.Topic) != machineCode {
			continue
		}
		filtered = append(filtered, p)
	}
	return filtered
}

func (m *MqttIngestionService) PublishTestPacket(ctx context.Context, topic string, rawPayload map[string]any) (model.IngestionResult, error) {
	m.recordPacket(topic, rawPayload)

	b, err := json.Marshal(rawPayload)
	if err != nil {
		return model.IngestionResult{}, err
	}

	m.mu.RLock()
	c := m.client
	connected := m.connected
	m.mu.RUnlock()
	if c != nil && connected {
		c.Publish(topic, 1, false, b)
	}

	var payload Euromap77Payload
	if err := json.Unmarshal(b, &payload); err != nil {
		return model.IngestionResult{}, err
	}
	ev, err := MapEuromap77ToNormalizedEvent(payload, topic)
	if err != nil {
		return model.IngestionResult{}, err
	}
	if m.selector != nil {
		m.selector.RecordPacket(ev.MachineID)
	}
	if m.telemetry == nil {
		return model.IngestionResult{
			Status:           "PROCESSED",
			EventID:          ev.EventID,
			MachineCode:      ev.MachineID,
			NormalizedStatus: ev.NormalizedStatus,
		}, nil
	}
	return m.telemetry.IngestEvent(ctx, ev)
}
