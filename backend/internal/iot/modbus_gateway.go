package iot

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/simonvetter/modbus"
	"mes/backend/internal/model"
	"mes/backend/internal/telemetry"
)

// ModbusTcpGateway manages Modbus TCP register polling and writes using goroutines.
type ModbusTcpGateway struct {
	telemetry *telemetry.IngestionService
	selector  *IngestSourceSelector

	mu        sync.RWMutex
	lastPolls map[string]time.Time
	lastError map[string]string
}

func NewModbusTcpGateway(tele *telemetry.IngestionService, selector *IngestSourceSelector) *ModbusTcpGateway {
	return &ModbusTcpGateway{
		telemetry: tele,
		selector:  selector,
		lastPolls: make(map[string]time.Time),
		lastError: make(map[string]string),
	}
}

func (g *ModbusTcpGateway) GetStatus() map[string]any {
	g.mu.RLock()
	defer g.mu.RUnlock()

	polls := make(map[string]string, len(g.lastPolls))
	for k, v := range g.lastPolls {
		polls[k] = v.Format(time.RFC3339Nano)
	}
	errs := make(map[string]string, len(g.lastError))
	for k, v := range g.lastError {
		errs[k] = v
	}

	return map[string]any{
		"status":    "ACTIVE",
		"lastPolls": polls,
		"errors":    errs,
	}
}

func (g *ModbusTcpGateway) PollRemoteModbusDevice(ctx context.Context, machineCode, host string, port, unitID int) error {
	url := fmt.Sprintf("tcp://%s:%d", host, port)
	client, err := modbus.NewClient(&modbus.ClientConfiguration{
		URL:     url,
		Timeout: 2 * time.Second,
	})
	if err != nil {
		g.recordError(machineCode, err)
		return err
	}
	if err := client.Open(); err != nil {
		g.recordError(machineCode, err)
		return err
	}
	defer func() { _ = client.Close() }()

	if err := client.SetUnitId(uint8(unitID)); err != nil {
		g.recordError(machineCode, err)
		return err
	}

	regs, err := client.ReadRegisters(0, 16, modbus.HOLDING_REGISTER)
	if err != nil {
		g.recordError(machineCode, err)
		return err
	}

	g.mu.Lock()
	g.lastPolls[machineCode] = time.Now().UTC()
	delete(g.lastError, machineCode)
	g.mu.Unlock()

	if g.selector != nil {
		g.selector.RecordPacket(machineCode)
	}

	status := mapModbusStatusRegister(regs[0])
	cycleCounter := int64(regs[1])
	cycleTime := float64(regs[2]) / 10.0
	now := time.Now().UTC().Format(time.RFC3339Nano)
	sim := false

	ev := model.NormalizedMachineEvent{
		EventID:           uuid.NewString(),
		MachineID:         machineCode,
		SourceID:          fmt.Sprintf("MODBUS-%s", machineCode),
		SourceType:        model.SourceModbusTCP,
		SourceTimestamp:   now,
		ReceivedTimestamp: &now,
		EventType:         model.EventParameterSample,
		NormalizedStatus:  status,
		Metrics: &model.EventMetrics{
			CycleCounter:     &cycleCounter,
			CycleTimeSeconds: &cycleTime,
		},
		IsSimulated: &sim,
	}

	if g.telemetry != nil {
		_, err = g.telemetry.IngestEvent(ctx, ev)
		return err
	}
	return nil
}

func (g *ModbusTcpGateway) WriteRegisterByMachine(machineCode string, addr uint16, value uint16) error {
	if g.selector == nil {
		return fmt.Errorf("ingest selector unavailable")
	}
	src, ok := g.selector.GetMachineSource(machineCode)
	if !ok || src.ModbusConfig == nil {
		return fmt.Errorf("machine %s has no Modbus configuration", machineCode)
	}
	client, err := modbus.NewClient(&modbus.ClientConfiguration{
		URL:     fmt.Sprintf("tcp://%s:%d", src.ModbusConfig.Host, src.ModbusConfig.Port),
		Timeout: 2 * time.Second,
	})
	if err != nil {
		return err
	}
	if err := client.Open(); err != nil {
		return err
	}
	defer func() { _ = client.Close() }()
	_ = client.SetUnitId(uint8(src.ModbusConfig.UnitID))
	return client.WriteRegister(addr, value)
}

func (g *ModbusTcpGateway) WriteMultipleRegistersByMachine(machineCode string, startAddr uint16, values []uint16) error {
	if g.selector == nil {
		return fmt.Errorf("ingest selector unavailable")
	}
	src, ok := g.selector.GetMachineSource(machineCode)
	if !ok || src.ModbusConfig == nil {
		return fmt.Errorf("machine %s has no Modbus configuration", machineCode)
	}
	client, err := modbus.NewClient(&modbus.ClientConfiguration{
		URL:     fmt.Sprintf("tcp://%s:%d", src.ModbusConfig.Host, src.ModbusConfig.Port),
		Timeout: 2 * time.Second,
	})
	if err != nil {
		return err
	}
	if err := client.Open(); err != nil {
		return err
	}
	defer func() { _ = client.Close() }()
	_ = client.SetUnitId(uint8(src.ModbusConfig.UnitID))
	return client.WriteRegisters(startAddr, values)
}

func (g *ModbusTcpGateway) recordError(machineCode string, err error) {
	g.mu.Lock()
	g.lastError[machineCode] = err.Error()
	g.mu.Unlock()
}

func mapModbusStatusRegister(code uint16) string {
	switch code {
	case 1:
		return model.StatusRunning
	case 2:
		return model.StatusIdle
	case 3:
		return model.StatusSetup
	case 4:
		return model.StatusStopped
	case 5:
		return model.StatusFault
	default:
		return model.StatusUnknown
	}
}
