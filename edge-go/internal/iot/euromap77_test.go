package iot_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"mes/edge-go/internal/iot"
	"mes/edge-go/internal/model"
)

func TestMapEuromap77ToNormalizedEvent(t *testing.T) {
	ct := 22.4
	tp := int64(1420)
	payload := iot.Euromap77Payload{
		MachineStatus: "RUNNING",
		CyclicParameters: &struct {
			CycleTime             *float64 `json:"cycleTime,omitempty"`
			InjectionTime         *float64 `json:"injectionTime,omitempty"`
			Cushion               *float64 `json:"cushion,omitempty"`
			PeakInjectionPressure *float64 `json:"peakInjectionPressure,omitempty"`
		}{CycleTime: &ct},
		Production: &struct {
			TotalParts *int64 `json:"totalParts,omitempty"`
			GoodParts  *int64 `json:"goodParts,omitempty"`
			BadParts   *int64 `json:"badParts,omitempty"`
		}{TotalParts: &tp},
	}

	ev, err := iot.MapEuromap77ToNormalizedEvent(payload, "factory/plant-1/IMM-01/euromap77")
	require.NoError(t, err)
	assert.Equal(t, "IMM-01", ev.MachineID)
	assert.Equal(t, model.StatusRunning, ev.NormalizedStatus)
	assert.Equal(t, model.EventCycleCompleted, ev.EventType)
	require.NotNil(t, ev.Metrics)
	assert.Equal(t, int64(1420), *ev.Metrics.CycleCounter)
	assert.InDelta(t, 22.4, *ev.Metrics.CycleTimeSeconds, 0.001)
}

func TestExtractMachineCodeFromTopic(t *testing.T) {
	assert.Equal(t, "TB-350BAR-01", iot.ExtractMachineCodeFromTopic("factory/hydraxle/line/1/machine/TB-350BAR-01/events"))
	assert.Equal(t, "IMM-01", iot.ExtractMachineCodeFromTopic("factory/plant-1/IMM-01/euromap77"))
	assert.Equal(t, "", iot.ExtractMachineCodeFromTopic("invalid"))
}
