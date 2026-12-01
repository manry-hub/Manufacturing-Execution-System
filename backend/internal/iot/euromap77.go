package iot

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"mes/backend/internal/model"
)

// Euromap77Payload represents an inbound OPC 40077 / Euromap 77 JSON packet.
type Euromap77Payload struct {
	MessageID        string   `json:"messageId,omitempty"`
	Timestamp        string   `json:"timestamp,omitempty"`
	MachineCode      string   `json:"machineCode,omitempty"`
	Protocol         string   `json:"protocol,omitempty"`
	Version          string   `json:"version,omitempty"`
	MachineStatus    string   `json:"machineStatus,omitempty"`
	RawStatus        string   `json:"rawStatus,omitempty"`
	TotalParts       *int64   `json:"totalParts,omitempty"`
	CycleTime        *float64 `json:"cycleTime,omitempty"`
	BarrelTemps      []float64 `json:"barrelTemperatures,omitempty"`
	TestPressureBar  *float64 `json:"testPressureBar,omitempty"`
	PressureDropBar  *float64 `json:"pressureDropBar,omitempty"`
	CutStrokes       *float64 `json:"cutStrokes,omitempty"`
	BendCycles       *float64 `json:"bendCycles,omitempty"`
	HoningStrokes    *float64 `json:"honingStrokes,omitempty"`
	PaintThickness   *float64 `json:"paintThicknessMicrons,omitempty"`
	FaultCode        string   `json:"faultCode,omitempty"`
	FaultSeverity    string   `json:"faultSeverity,omitempty"`
	FaultDescription string   `json:"faultDescription,omitempty"`

	CyclicParameters *struct {
		CycleTime             *float64 `json:"cycleTime,omitempty"`
		InjectionTime         *float64 `json:"injectionTime,omitempty"`
		Cushion               *float64 `json:"cushion,omitempty"`
		PeakInjectionPressure *float64 `json:"peakInjectionPressure,omitempty"`
	} `json:"cyclicParameters,omitempty"`

	ClampingUnit *struct {
		ClampingForce *float64 `json:"clampingForce,omitempty"`
		MouldStatus   string   `json:"mouldStatus,omitempty"`
	} `json:"clampingUnit,omitempty"`

	HeatingZones *struct {
		ZoneTemperatures  []float64 `json:"zoneTemperatures,omitempty"`
		NozzleTemperature *float64  `json:"nozzleTemperature,omitempty"`
	} `json:"heatingZones,omitempty"`

	Production *struct {
		TotalParts *int64 `json:"totalParts,omitempty"`
		GoodParts  *int64 `json:"goodParts,omitempty"`
		BadParts   *int64 `json:"badParts,omitempty"`
	} `json:"production,omitempty"`

	ActiveFault *struct {
		FaultCode   string `json:"faultCode,omitempty"`
		Severity    string `json:"severity,omitempty"`
		Description string `json:"description,omitempty"`
	} `json:"activeFault,omitempty"`
}

// MapEuromap77ToNormalizedEvent converts an OPC 40077 / Euromap 77 payload to NormalizedMachineEvent.
func MapEuromap77ToNormalizedEvent(payload Euromap77Payload, topic string) (model.NormalizedMachineEvent, error) {
	machineCode := payload.MachineCode
	if machineCode == "" {
		machineCode = ExtractMachineCodeFromTopic(topic)
	}
	if machineCode == "" {
		return model.NormalizedMachineEvent{}, fmt.Errorf("unable to determine machineCode from payload or topic %q", topic)
	}

	ts := time.Now().UTC().Format(time.RFC3339Nano)
	if payload.Timestamp != "" {
		if parsed, err := time.Parse(time.RFC3339Nano, payload.Timestamp); err == nil {
			ts = parsed.UTC().Format(time.RFC3339Nano)
		}
	}

	normalizedStatus := MapNormalizedStatus(payload.MachineStatus)
	eventType := determineEventType(payload, topic, normalizedStatus)

	metrics := &model.EventMetrics{}
	hasMetrics := false

	if payload.CyclicParameters != nil {
		if payload.CyclicParameters.CycleTime != nil {
			metrics.CycleTimeSeconds = payload.CyclicParameters.CycleTime
			hasMetrics = true
		}
		if payload.CyclicParameters.InjectionTime != nil {
			metrics.InjectionTimeSeconds = payload.CyclicParameters.InjectionTime
			hasMetrics = true
		}
		if payload.CyclicParameters.Cushion != nil {
			metrics.CushionPositionMm = payload.CyclicParameters.Cushion
			hasMetrics = true
		}
		if payload.CyclicParameters.PeakInjectionPressure != nil {
			metrics.PeakInjectionPressureBar = payload.CyclicParameters.PeakInjectionPressure
			hasMetrics = true
		}
	}

	if payload.ClampingUnit != nil && payload.ClampingUnit.ClampingForce != nil {
		metrics.ClampingForceKn = payload.ClampingUnit.ClampingForce
		hasMetrics = true
	}
	if payload.HeatingZones != nil && len(payload.HeatingZones.ZoneTemperatures) > 0 {
		metrics.BarrelTemperatures = payload.HeatingZones.ZoneTemperatures
		hasMetrics = true
	}
	if payload.Production != nil && payload.Production.TotalParts != nil {
		metrics.CycleCounter = payload.Production.TotalParts
		hasMetrics = true
	}

	if metrics.CycleCounter == nil && payload.TotalParts != nil {
		metrics.CycleCounter = payload.TotalParts
		hasMetrics = true
	}
	if metrics.CycleTimeSeconds == nil && payload.CycleTime != nil {
		metrics.CycleTimeSeconds = payload.CycleTime
		hasMetrics = true
	}
	if len(metrics.BarrelTemperatures) == 0 && len(payload.BarrelTemps) > 0 {
		metrics.BarrelTemperatures = payload.BarrelTemps
		hasMetrics = true
	}

	if payload.TestPressureBar != nil {
		metrics.TestPressureBar = payload.TestPressureBar
		hasMetrics = true
	}
	if payload.PressureDropBar != nil {
		metrics.PressureDropBar = payload.PressureDropBar
		hasMetrics = true
	}
	if payload.CutStrokes != nil {
		metrics.CutStrokes = payload.CutStrokes
		hasMetrics = true
	}
	if payload.BendCycles != nil {
		metrics.BendCycles = payload.BendCycles
		hasMetrics = true
	}
	if payload.HoningStrokes != nil {
		metrics.HoningStrokes = payload.HoningStrokes
		hasMetrics = true
	}
	if payload.PaintThickness != nil {
		metrics.PaintThicknessMicrons = payload.PaintThickness
		hasMetrics = true
	}

	if !hasMetrics {
		metrics = nil
	}

	var fault *model.EventFault
	if payload.ActiveFault != nil && payload.ActiveFault.FaultCode != "" {
		sev := payload.ActiveFault.Severity
		if sev == "" {
			sev = "CRITICAL"
		}
		desc := payload.ActiveFault.Description
		if desc == "" {
			desc = "Euromap 77 PLC Alarm"
		}
		fault = &model.EventFault{
			FaultCode:        payload.ActiveFault.FaultCode,
			FaultSeverity:    &sev,
			FaultDescription: &desc,
		}
	} else if payload.FaultCode != "" {
		sev := payload.FaultSeverity
		if sev == "" {
			sev = "CRITICAL"
		}
		desc := payload.FaultDescription
		if desc == "" {
			desc = "PLC Alarm"
		}
		fault = &model.EventFault{
			FaultCode:        payload.FaultCode,
			FaultSeverity:    &sev,
			FaultDescription: &desc,
		}
	}

	eventID := uuid.NewString()
	if _, err := uuid.Parse(payload.MessageID); err == nil {
		eventID = payload.MessageID
	}

	rawStatus := payload.MachineStatus
	if payload.ClampingUnit != nil && payload.ClampingUnit.MouldStatus != "" {
		rawStatus = payload.ClampingUnit.MouldStatus
	} else if payload.RawStatus != "" {
		rawStatus = payload.RawStatus
	}

	var rawStatusPtr *string
	if rawStatus != "" {
		rawStatusPtr = &rawStatus
	}

	received := time.Now().UTC().Format(time.RFC3339Nano)
	dq := "GOOD"
	sim := false
	ver := "1.0"

	return model.NormalizedMachineEvent{
		EventID:           eventID,
		MachineID:         machineCode,
		SourceID:          "EUROMAP_77_GATEWAY",
		SourceType:        model.SourceMqttSpb,
		SourceTimestamp:   ts,
		ReceivedTimestamp: &received,
		EventType:         eventType,
		RawStatus:         rawStatusPtr,
		NormalizedStatus:  normalizedStatus,
		Metrics:           metrics,
		Fault:             fault,
		DataQuality:       &dq,
		IsSimulated:       &sim,
		SchemaVersion:     &ver,
	}, nil
}

// ExtractMachineCodeFromTopic extracts machineCode from factory/<plant>/<machine>/<channel> or .../machine/<machine>/...
func ExtractMachineCodeFromTopic(topic string) string {
	if topic == "" {
		return ""
	}
	parts := strings.Split(topic, "/")
	for i, p := range parts {
		if p == "machine" && i+1 < len(parts) && parts[i+1] != "" {
			return parts[i+1]
		}
	}
	if len(parts) >= 3 && parts[0] == "factory" {
		return parts[2]
	}
	return ""
}

// MapNormalizedStatus maps raw machine status strings to canonical NormalizedStatus constants.
func MapNormalizedStatus(raw string) string {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case "RUNNING", "OPERATING", "AUTOMATIC", "SEMI_AUTOMATIC":
		return model.StatusRunning
	case "IDLE", "STANDBY", "READY":
		return model.StatusIdle
	case "SETUP", "CHANGEOVER", "MANUAL", "MAINTENANCE":
		return model.StatusSetup
	case "STOPPED", "STOP", "OFF", "OFFLINE":
		return model.StatusStopped
	case "FAULT", "ALARM", "ERROR", "EMERGENCY_STOP":
		return model.StatusFault
	case "DISCONNECTED":
		return model.StatusDisconnected
	default:
		return model.StatusUnknown
	}
}

func determineEventType(payload Euromap77Payload, topic, status string) string {
	var channel string
	if topic != "" {
		parts := strings.Split(topic, "/")
		channel = strings.ToLower(parts[len(parts)-1])
	}

	if channel == "cycle" || (payload.CyclicParameters != nil && payload.CyclicParameters.CycleTime != nil && payload.Production != nil && payload.Production.TotalParts != nil) {
		return model.EventCycleCompleted
	}
	if payload.ActiveFault != nil || payload.FaultCode != "" || status == model.StatusFault {
		return model.EventFaultStarted
	}
	if channel == "state" {
		return model.EventMachineStateChanged
	}
	if channel == "telemetry" {
		return model.EventParameterSample
	}
	if status == model.StatusRunning && payload.CyclicParameters != nil && payload.CyclicParameters.CycleTime != nil {
		return model.EventCycleCompleted
	}
	return model.EventParameterSample
}
