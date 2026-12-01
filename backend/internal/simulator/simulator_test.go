package simulator_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/goleak"

	"mes/backend/internal/iot"
	"mes/backend/internal/simulator"
)

func TestSimulatorLifecycleAndScenarios(t *testing.T) {
	defer goleak.VerifyNone(t)

	selector := iot.NewIngestSourceSelector()
	svc := simulator.NewService(nil, selector)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	svc.Start(ctx)
	require.True(t, svc.GetStatus().IsRunning)
	require.Len(t, svc.GetStatus().Nodes, 18)

	require.NoError(t, svc.SetSpeed(ctx, 10))
	time.Sleep(120 * time.Millisecond)

	res, err := svc.TriggerScenario(ctx, "IMM-01", "FAULT", "UNP-HYD-JAM", 0)
	require.NoError(t, err)
	assert.Equal(t, "FAULT", res["normalizedStatus"])
	assert.Equal(t, true, res["isFaultActive"])

	svc.Stop()
	assert.False(t, svc.GetStatus().IsRunning)
}
