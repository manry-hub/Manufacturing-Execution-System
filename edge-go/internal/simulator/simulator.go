package simulator

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"

	"github.com/google/uuid"
	"mes/edge-go/internal/iot"
	"mes/edge-go/internal/model"
	"mes/edge-go/internal/telemetry"
)

type NodeStatus struct {
	MachineCode             string   `json:"machineCode"`
	Name                    string   `json:"name"`
	Tonnage                 int      `json:"tonnage"`
	NormalizedStatus        string   `json:"normalizedStatus"`
	RawStatus               string   `json:"rawStatus"`
	CycleCounter            int64    `json:"cycleCounter"`
	CurrentPhase            string   `json:"currentPhase"`
	NominalCycleTimeSeconds float64  `json:"nominalCycleTimeSeconds"`
	IsSlowCycleActive       bool     `json:"isSlowCycleActive"`
	IsFaultActive           bool     `json:"isFaultActive"`
	ActiveFaultCode         *string  `json:"activeFaultCode"`
	IsDisconnected          bool     `json:"isDisconnected"`
	LatestCycleTime         *float64 `json:"latestCycleTime,omitempty"`
}

type StatusResponse struct {
	IsRunning          bool         `json:"isRunning"`
	SpeedMultiplier    float64      `json:"speedMultiplier"`
	BaseTickIntervalMs int          `json:"baseTickIntervalMs"`
	CurrentSeed        int64        `json:"currentSeed"`
	Nodes              []NodeStatus `json:"nodes"`
}

type virtualNode struct {
	status          NodeStatus
	stationType     string
	elapsedInCycle  float64
	delayMultiplier float64
	rng             *rand.Rand
}

// Service runs virtual machine nodes on a goroutine-driven ticker.
type Service struct {
	telemetry *telemetry.IngestionService
	selector  *iot.IngestSourceSelector

	mu              sync.Mutex
	nodes           map[string]*virtualNode
	order           []string
	isRunning       bool
	speedMultiplier float64
	baseIntervalMs  int
	currentSeed     int64
	cancel          context.CancelFunc
	wg              sync.WaitGroup
}

func NewService(tele *telemetry.IngestionService, selector *iot.IngestSourceSelector) *Service {
	s := &Service{
		telemetry:       tele,
		selector:        selector,
		nodes:           make(map[string]*virtualNode),
		speedMultiplier: 1.0,
		baseIntervalMs:  1000,
		currentSeed:     42,
	}
	s.InitializeBaselineNodes(42)
	return s
}

func (s *Service) InitializeBaselineNodes(seed int64) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.currentSeed = seed
	s.nodes = make(map[string]*virtualNode)
	s.order = nil

	type cfg struct {
		code        string
		name        string
		tonnage     int
		cycleTime   float64
		status      string
		stationType string
		faultCode   string
	}

	configs := []cfg{
		{"IMM-01", "Battenfeld 150T", 150, 18, model.StatusRunning, "IMM", ""},
		{"IMM-02", "Battenfeld 150T", 150, 18, model.StatusRunning, "IMM", ""},
		{"IMM-03", "Engel Victory 200T", 200, 20, model.StatusRunning, "IMM", ""},
		{"IMM-04", "Engel Victory 200T", 200, 20, model.StatusRunning, "IMM", ""},
		{"IMM-05", "KraussMaffei 350T", 350, 24, model.StatusRunning, "IMM", ""},
		{"IMM-06", "KraussMaffei 350T", 350, 24, model.StatusRunning, "IMM", ""},
		{"IMM-07", "Haitian Mars 500T", 500, 28, model.StatusRunning, "IMM", ""},
		{"IMM-08", "Haitian Mars 500T", 500, 28, model.StatusSetup, "IMM", ""},
		{"IMM-09", "Fanuc Roboshot 150T", 150, 20, model.StatusFault, "IMM", "ALM-TEMP-04"},
		{"IMM-10", "Demag Ergotech 250T", 250, 22, model.StatusIdle, "IMM", ""},
		{"CUT-CNC-01", "Messer CNC Plasma & Plate Shearing System", 50, 30, model.StatusRunning, "SHEARING_CNC", ""},
		{"BEND-BYSTRONIC-01", "Bystronic Xpert 400T CNC Press Brake", 400, 45, model.StatusRunning, "PRESS_BRAKE_BENDING", ""},
		{"HONE-SUNNEN-01", "Sunnen HTA Vertical Honing Machine", 30, 60, model.StatusRunning, "VERTICAL_HONING", ""},
		{"WELD-BAY-01", "Heavy Duty MIG/MAG Karoseri Welding Bay 1", 10, 120, model.StatusRunning, "WELDING_BAY", ""},
		{"PAINT-BOOTH-01", "Automated Down-Draft Spray & Bake Paint Booth", 15, 90, model.StatusRunning, "CNC_PAINTING", ""},
		{"ASSY-BAY-01", "Chassis Mounting & Final Vehicle Assembly Bay", 20, 180, model.StatusRunning, "ASSEMBLY_BAY", ""},
		{"TB-350BAR-01", "High-Pressure Hydraulic Cylinder Test Bench (350 Bar)", 35, 200, model.StatusRunning, "HYDRAULIC_TEST_BENCH", ""},
		{"PDI-BAY-01", "Vehicle Pre-Delivery Inspection & Road Test Bay", 10, 150, model.StatusIdle, "PDI_STATION", ""},
	}

	for i, c := range configs {
		var fc *string
		isFault := false
		if c.faultCode != "" {
			code := c.faultCode
			fc = &code
			isFault = true
		}
		s.nodes[c.code] = &virtualNode{
			stationType:     c.stationType,
			delayMultiplier: 1.0,
			rng:             rand.New(rand.NewSource(seed + int64(i)*100)),
			status: NodeStatus{
				MachineCode:             c.code,
				Name:                    c.name,
				Tonnage:                 c.tonnage,
				NormalizedStatus:        c.status,
				RawStatus:               c.status,
				CurrentPhase:            "CYCLE_ACTIVE",
				NominalCycleTimeSeconds: c.cycleTime,
				IsFaultActive:           isFault,
				ActiveFaultCode:         fc,
			},
		}
		s.order = append(s.order, c.code)
	}
}

func (s *Service) Start(parentCtx context.Context) {
	s.mu.Lock()
	if s.isRunning {
		s.mu.Unlock()
		return
	}
	intervalMs := int(float64(s.baseIntervalMs) / s.speedMultiplier)
	if intervalMs < 50 {
		intervalMs = 50
	}
	ctx, cancel := context.WithCancel(parentCtx)
	s.cancel = cancel
	s.isRunning = true
	s.wg.Add(1)
	s.mu.Unlock()

	go func() {
		defer s.wg.Done()
		ticker := time.NewTicker(time.Duration(intervalMs) * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				s.Tick(ctx)
			}
		}
	}()
}

func (s *Service) Stop() {
	s.mu.Lock()
	if !s.isRunning {
		s.mu.Unlock()
		return
	}
	cancel := s.cancel
	s.cancel = nil
	s.isRunning = false
	s.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	s.wg.Wait()
}

func (s *Service) SetSpeed(parentCtx context.Context, multiplier float64) error {
	if multiplier <= 0 || multiplier > 100 {
		return fmt.Errorf("speed multiplier must be between 1 and 100")
	}
	s.mu.Lock()
	wasRunning := s.isRunning
	s.speedMultiplier = multiplier
	s.mu.Unlock()

	if wasRunning {
		s.Stop()
		s.Start(parentCtx)
	}
	return nil
}

func (s *Service) Reset(parentCtx context.Context, seed *int64) {
	s.mu.Lock()
	wasRunning := s.isRunning
	targetSeed := s.currentSeed
	if seed != nil {
		targetSeed = *seed
	}
	s.mu.Unlock()

	s.Stop()
	s.InitializeBaselineNodes(targetSeed)
	if wasRunning {
		s.Start(parentCtx)
	}
}

func (s *Service) Tick(ctx context.Context) {
	s.mu.Lock()
	delta := (float64(s.baseIntervalMs) / 1000.0) * s.speedMultiplier
	var emitted []model.NormalizedMachineEvent

	for _, code := range s.order {
		if s.selector != nil && !s.selector.IsSimulatorActiveFor(code) {
			continue
		}
		node := s.nodes[code]
		if node.status.IsDisconnected || node.status.NormalizedStatus != model.StatusRunning {
			continue
		}
		node.elapsedInCycle += delta
		targetCycle := node.status.NominalCycleTimeSeconds * node.delayMultiplier
		if node.elapsedInCycle >= targetCycle {
			node.elapsedInCycle = 0
			node.status.CycleCounter++
			actualCycle := targetCycle + (node.rng.Float64()-0.5)*1.2
			node.status.LatestCycleTime = &actualCycle

			cc := node.status.CycleCounter
			now := time.Now().UTC().Format(time.RFC3339Nano)
			sim := true
			raw := "CYCLE_DONE"
			emitted = append(emitted, model.NormalizedMachineEvent{
				EventID:           uuid.NewString(),
				MachineID:         code,
				SourceID:          "SIM-" + code,
				SourceType:        model.SourceSimulator,
				SourceTimestamp:   now,
				ReceivedTimestamp: &now,
				EventType:         model.EventCycleCompleted,
				RawStatus:         &raw,
				NormalizedStatus:  model.StatusRunning,
				Metrics: &model.EventMetrics{
					CycleCounter:     &cc,
					CycleTimeSeconds: &actualCycle,
				},
				IsSimulated: &sim,
			})
		}
	}
	s.mu.Unlock()

	if s.telemetry == nil {
		return
	}
	for _, ev := range emitted {
		_, _ = s.telemetry.IngestEvent(ctx, ev)
	}
}

func (s *Service) TriggerScenario(ctx context.Context, machineCode, scenario, faultCode string, delayPercent float64) (map[string]any, error) {
	s.mu.Lock()
	node, ok := s.nodes[machineCode]
	if !ok {
		s.mu.Unlock()
		return nil, fmt.Errorf("machine node %q not found in simulator", machineCode)
	}

	var ev *model.NormalizedMachineEvent
	now := time.Now().UTC().Format(time.RFC3339Nano)
	sim := true

	switch scenario {
	case "SLOW_CYCLE":
		if delayPercent <= 0 {
			delayPercent = 50
		}
		node.status.IsSlowCycleActive = true
		node.delayMultiplier = 1.0 + delayPercent/100.0
	case "CLEAR_SLOW_CYCLE":
		node.status.IsSlowCycleActive = false
		node.delayMultiplier = 1.0
	case "FAULT":
		if faultCode == "" {
			faultCode = "UNP-HYD-JAM"
		}
		node.status.IsFaultActive = true
		node.status.ActiveFaultCode = &faultCode
		node.status.NormalizedStatus = model.StatusFault
		node.status.RawStatus = "ALARM"
		ev = &model.NormalizedMachineEvent{
			EventID:          uuid.NewString(),
			MachineID:        machineCode,
			SourceID:         "SIM-" + machineCode,
			SourceType:       model.SourceSimulator,
			SourceTimestamp:  now,
			EventType:        model.EventFaultStarted,
			NormalizedStatus: model.StatusFault,
			Fault:            &model.EventFault{FaultCode: faultCode},
			IsSimulated:      &sim,
		}
	case "CLEAR_FAULT":
		node.status.IsFaultActive = false
		node.status.ActiveFaultCode = nil
		node.status.NormalizedStatus = model.StatusRunning
		node.status.RawStatus = "RUNNING"
		ev = &model.NormalizedMachineEvent{
			EventID:          uuid.NewString(),
			MachineID:        machineCode,
			SourceID:         "SIM-" + machineCode,
			SourceType:       model.SourceSimulator,
			SourceTimestamp:  now,
			EventType:        model.EventFaultCleared,
			NormalizedStatus: model.StatusRunning,
			IsSimulated:      &sim,
		}
	case "DISCONNECT":
		node.status.IsDisconnected = true
		node.status.NormalizedStatus = model.StatusDisconnected
		node.status.RawStatus = "OFFLINE"
		ev = &model.NormalizedMachineEvent{
			EventID:          uuid.NewString(),
			MachineID:        machineCode,
			SourceID:         "SIM-" + machineCode,
			SourceType:       model.SourceSimulator,
			SourceTimestamp:  now,
			EventType:        model.EventSourceConnectionChange,
			NormalizedStatus: model.StatusDisconnected,
			IsSimulated:      &sim,
		}
	case "RECONNECT":
		node.status.IsDisconnected = false
		node.status.NormalizedStatus = model.StatusRunning
		node.status.RawStatus = "ONLINE"
		ev = &model.NormalizedMachineEvent{
			EventID:          uuid.NewString(),
			MachineID:        machineCode,
			SourceID:         "SIM-" + machineCode,
			SourceType:       model.SourceSimulator,
			SourceTimestamp:  now,
			EventType:        model.EventSourceConnectionChange,
			NormalizedStatus: model.StatusRunning,
			IsSimulated:      &sim,
		}
	default:
		s.mu.Unlock()
		return nil, fmt.Errorf("unsupported scenario %q", scenario)
	}

	res := map[string]any{
		"machineCode":       node.status.MachineCode,
		"scenario":          scenario,
		"normalizedStatus":  node.status.NormalizedStatus,
		"rawStatus":         node.status.RawStatus,
		"isSlowCycleActive": node.status.IsSlowCycleActive,
		"isFaultActive":     node.status.IsFaultActive,
		"isDisconnected":    node.status.IsDisconnected,
	}
	s.mu.Unlock()

	if ev != nil && s.telemetry != nil {
		_, _ = s.telemetry.IngestEvent(ctx, *ev)
	}
	return res, nil
}

func (s *Service) GetStatus() StatusResponse {
	s.mu.Lock()
	defer s.mu.Unlock()
	nodes := make([]NodeStatus, 0, len(s.order))
	for _, code := range s.order {
		nodes = append(nodes, s.nodes[code].status)
	}
	return StatusResponse{
		IsRunning:          s.isRunning,
		SpeedMultiplier:    s.speedMultiplier,
		BaseTickIntervalMs: s.baseIntervalMs,
		CurrentSeed:        s.currentSeed,
		Nodes:              nodes,
	}
}
