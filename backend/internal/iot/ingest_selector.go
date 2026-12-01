package iot

import (
	"fmt"
	"sort"
	"sync"
	"time"
)

type IngestSourceMode string

const (
	IngestSimulator IngestSourceMode = "SIMULATOR"
	IngestMQTT      IngestSourceMode = "MQTT"
	IngestModbusTCP IngestSourceMode = "MODBUS_TCP"
	IngestOpcUA     IngestSourceMode = "OPC_UA"
)

type ModbusClientConfig struct {
	Host          string `json:"host"`
	Port          int    `json:"port"`
	UnitID        int    `json:"unitId"`
	PollInterval  int    `json:"pollIntervalMs"`
	StartRegister int    `json:"startRegister"`
	RegisterCount int    `json:"registerCount"`
}

type OpcUaClientConfig struct {
	EndpointURL    string            `json:"endpointUrl"`
	SecurityMode   string            `json:"securityMode,omitempty"`
	SecurityPolicy string            `json:"securityPolicy,omitempty"`
	PollIntervalMs int               `json:"pollIntervalMs,omitempty"`
	NodeMappings   map[string]string `json:"nodeMappings,omitempty"`
}

type MachineSourceEntry struct {
	MachineCode     string              `json:"machineCode"`
	Source          IngestSourceMode    `json:"source"`
	ModbusConfig    *ModbusClientConfig `json:"modbusConfig,omitempty"`
	MqttTopic       string              `json:"mqttTopic,omitempty"`
	OpcUaConfig     *OpcUaClientConfig  `json:"opcuaConfig,omitempty"`
	LastPacketAt    *string             `json:"lastPacketAt,omitempty"`
	PacketsReceived int64               `json:"packetsReceived"`
}

type UpdateIngestSourceRequest struct {
	Source       IngestSourceMode    `json:"source" binding:"required"`
	ModbusConfig *ModbusClientConfig `json:"modbusConfig,omitempty"`
	MqttTopic    string              `json:"mqttTopic,omitempty"`
	OpcUaConfig  *OpcUaClientConfig  `json:"opcuaConfig,omitempty"`
}

// IngestSourceSelector manages thread-safe ingestion source configuration per machine.
type IngestSourceSelector struct {
	mu       sync.RWMutex
	registry map[string]*MachineSourceEntry
}

func NewIngestSourceSelector() *IngestSourceSelector {
	s := &IngestSourceSelector{
		registry: make(map[string]*MachineSourceEntry),
	}
	for i := 1; i <= 10; i++ {
		code := fmt.Sprintf("IMM-%02d", i)
		s.registry[code] = &MachineSourceEntry{
			MachineCode: code,
			Source:      IngestSimulator,
			ModbusConfig: &ModbusClientConfig{
				Host:          "127.0.0.1",
				Port:          5502,
				UnitID:        i,
				PollInterval:  2000,
				StartRegister: 0,
				RegisterCount: 16,
			},
			MqttTopic: fmt.Sprintf("factory/plant-1/%s/euromap77", code),
			OpcUaConfig: &OpcUaClientConfig{
				EndpointURL:    fmt.Sprintf("opc.tcp://192.168.10.%d:4840", 100+i),
				SecurityMode:   "None",
				SecurityPolicy: "None",
				PollIntervalMs: 2000,
			},
		}
	}
	return s
}

func (s *IngestSourceSelector) GetAllSources() []MachineSourceEntry {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]MachineSourceEntry, 0, len(s.registry))
	for _, entry := range s.registry {
		out = append(out, *entry)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].MachineCode < out[j].MachineCode
	})
	return out
}

func (s *IngestSourceSelector) GetMachineSource(machineCode string) (*MachineSourceEntry, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	entry, ok := s.registry[machineCode]
	if !ok {
		return nil, false
	}
	cp := *entry
	return &cp, true
}

func (s *IngestSourceSelector) SetMachineSource(machineCode string, req UpdateIngestSourceRequest) MachineSourceEntry {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry, ok := s.registry[machineCode]
	if !ok {
		entry = &MachineSourceEntry{
			MachineCode: machineCode,
			Source:      req.Source,
			MqttTopic:   fmt.Sprintf("factory/plant-1/%s/euromap77", machineCode),
			ModbusConfig: &ModbusClientConfig{
				Host:          "127.0.0.1",
				Port:          5502,
				UnitID:        1,
				PollInterval:  2000,
				StartRegister: 0,
				RegisterCount: 16,
			},
		}
		s.registry[machineCode] = entry
	} else {
		entry.Source = req.Source
	}
	if req.ModbusConfig != nil {
		entry.ModbusConfig = req.ModbusConfig
	}
	if req.MqttTopic != "" {
		entry.MqttTopic = req.MqttTopic
	}
	if req.OpcUaConfig != nil {
		entry.OpcUaConfig = req.OpcUaConfig
	}
	return *entry
}

func (s *IngestSourceSelector) RecordPacket(machineCode string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if entry, ok := s.registry[machineCode]; ok {
		entry.PacketsReceived++
		now := time.Now().UTC().Format(time.RFC3339Nano)
		entry.LastPacketAt = &now
	}
}

func (s *IngestSourceSelector) IsSimulatorActiveFor(machineCode string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	entry, ok := s.registry[machineCode]
	return !ok || entry.Source == IngestSimulator
}
