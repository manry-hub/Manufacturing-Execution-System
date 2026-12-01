package model

import "time"

// NormalizedStatus constants matching NestJS NormalizedStatusEnum.
const (
	StatusRunning      = "RUNNING"
	StatusIdle         = "IDLE"
	StatusSetup        = "SETUP"
	StatusStopped      = "STOPPED"
	StatusFault        = "FAULT"
	StatusDisconnected = "DISCONNECTED"
	StatusUnknown      = "UNKNOWN"
)

// EventType constants matching NestJS EventTypeEnum.
const (
	EventMachineStateChanged    = "MACHINE_STATE_CHANGED"
	EventCycleCompleted         = "CYCLE_COMPLETED"
	EventCounterUpdated         = "COUNTER_UPDATED"
	EventFaultStarted           = "FAULT_STARTED"
	EventFaultCleared           = "FAULT_CLEARED"
	EventSetupStarted           = "SETUP_STARTED"
	EventSetupCompleted         = "SETUP_COMPLETED"
	EventJobContextChanged      = "JOB_CONTEXT_CHANGED"
	EventParameterSample        = "PARAMETER_SAMPLE_RECEIVED"
	EventSourceConnectionChange = "SOURCE_CONNECTION_CHANGED"
)

// SourceType constants matching NestJS SourceTypeEnum.
const (
	SourceSimulator = "SIMULATOR"
	SourceOpcUA     = "OPC_UA"
	SourceMqttSpb   = "MQTT_SPB"
	SourceModbusTCP = "MODBUS_TCP"
)

// EventMetrics mirrors NestJS EventMetricsDto.
type EventMetrics struct {
	CycleCounter             *int64    `json:"cycleCounter,omitempty"`
	CycleTimeSeconds         *float64  `json:"cycleTimeSeconds,omitempty"`
	CutStrokes               *float64  `json:"cutStrokes,omitempty"`
	BendCycles               *float64  `json:"bendCycles,omitempty"`
	HoningStrokes            *float64  `json:"honingStrokes,omitempty"`
	HoningSpindleRpm         *float64  `json:"honingSpindleRpm,omitempty"`
	TestPressureBar          *float64  `json:"testPressureBar,omitempty"`
	PressureDropBar          *float64  `json:"pressureDropBar,omitempty"`
	HoldDurationSeconds      *float64  `json:"holdDurationSeconds,omitempty"`
	PaintThicknessMicrons    *float64  `json:"paintThicknessMicrons,omitempty"`
	InjectionTimeSeconds     *float64  `json:"injectionTimeSeconds,omitempty"`
	CoolingTimeSeconds       *float64  `json:"coolingTimeSeconds,omitempty"`
	CushionPositionMm        *float64  `json:"cushionPositionMm,omitempty"`
	PeakInjectionPressureBar *float64  `json:"peakInjectionPressureBar,omitempty"`
	ClampingForceKn          *float64  `json:"clampingForceKn,omitempty"`
	BarrelTemperatures       []float64 `json:"barrelTemperatures,omitempty"`
}

// EventContext mirrors NestJS EventContextDto.
type EventContext struct {
	ProductionOrderID *string `json:"productionOrderId,omitempty"`
	ProductionRunID   *string `json:"productionRunId,omitempty"`
	MoldID            *string `json:"moldId,omitempty"`
	ToolingID         *string `json:"toolingId,omitempty"`
	SerializedUnitID  *string `json:"serializedUnitId,omitempty"`
	StepID            *string `json:"stepId,omitempty"`
}

// EventFault mirrors NestJS EventFaultDto.
type EventFault struct {
	FaultCode        string  `json:"faultCode" binding:"required"`
	FaultSeverity    *string `json:"faultSeverity,omitempty"`
	FaultDescription *string `json:"faultDescription,omitempty"`
}

// NormalizedMachineEvent mirrors NestJS NormalizedMachineEventDto.
type NormalizedMachineEvent struct {
	EventID           string        `json:"eventId" binding:"required"`
	MachineID         string        `json:"machineId" binding:"required"`
	SourceID          string        `json:"sourceId" binding:"required"`
	SourceType        string        `json:"sourceType" binding:"required"`
	SourceTimestamp   string        `json:"sourceTimestamp" binding:"required"`
	ReceivedTimestamp *string       `json:"receivedTimestamp,omitempty"`
	EventType         string        `json:"eventType" binding:"required"`
	RawStatus         *string       `json:"rawStatus,omitempty"`
	NormalizedStatus  string        `json:"normalizedStatus" binding:"required"`
	Context           *EventContext `json:"context,omitempty"`
	Metrics           *EventMetrics `json:"metrics,omitempty"`
	Fault             *EventFault   `json:"fault,omitempty"`
	DataQuality       *string       `json:"dataQuality,omitempty"`
	IsSimulated       *bool         `json:"isSimulated,omitempty"`
	SchemaVersion     *string       `json:"schemaVersion,omitempty"`
}

// IngestionResult mirrors NestJS IngestionResult.
type IngestionResult struct {
	Status           string `json:"status"` // PROCESSED | DUPLICATE_DROPPED
	EventID          string `json:"eventId"`
	MachineID        string `json:"machineId"`
	MachineCode      string `json:"machineCode"`
	NormalizedStatus string `json:"normalizedStatus"`
}

// AreaSummary mirrors NestJS MachineSnapshot.area.
type AreaSummary struct {
	ID   string `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

// CurrentStateSummary mirrors NestJS MachineSnapshot.currentState.
type CurrentStateSummary struct {
	NormalizedStatus   string    `json:"normalizedStatus"`
	RawStatus          *string   `json:"rawStatus"`
	CurrentCycleTime   *float64  `json:"currentCycleTime"`
	LastEventTimestamp time.Time `json:"lastEventTimestamp"`
	ConnectionStatus   string    `json:"connectionStatus"`
}

// MachineSnapshot mirrors NestJS MachineSnapshot + recentEvents.
type MachineSnapshot struct {
	ID              string               `json:"id"`
	Code            string               `json:"code"`
	Name            string               `json:"name"`
	ClampingTonnage *int                 `json:"clampingTonnage"`
	IsVirtual       bool                 `json:"isVirtual"`
	Area            AreaSummary          `json:"area"`
	CurrentState    *CurrentStateSummary `json:"currentState"`
	RecentEvents    []MachineEventLog    `json:"recentEvents"`
}

// BroadcastPayload is sent from edge-go to NestJS TelemetryGateway bridge.
type BroadcastPayload struct {
	Event             NormalizedMachineEvent `json:"event"`
	InternalMachineID string                 `json:"internalMachineId"`
}
