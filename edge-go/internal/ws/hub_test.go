package ws_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/goleak"

	"mes/edge-go/internal/model"
	"mes/edge-go/internal/ws"
)

func TestHub_RoomsPingAndTelemetryBroadcast(t *testing.T) {
	defer goleak.VerifyNone(t)

	hub := ws.NewHub()
	srv := httptest.NewServer(http.HandlerFunc(hub.ServeWS))
	defer func() {
		hub.Stop()
		srv.Close()
	}()

	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http")
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	require.NoError(t, err)
	defer func() { _ = conn.Close() }()

	// Subscribe to machine and module rooms
	require.NoError(t, conn.WriteJSON(map[string]any{"type": "subscribe:machine", "machineId": "IMM-01"}))
	require.NoError(t, conn.WriteJSON(map[string]any{"type": "subscribe:module", "module": "quality"}))
	require.NoError(t, conn.WriteJSON(map[string]any{"type": "ping", "ts": 12345}))

	var pong ws.Envelope
	require.NoError(t, conn.ReadJSON(&pong))
	assert.Equal(t, "pong", pong.Event)

	// Broadcast telemetry event
	hub.BroadcastTelemetry(model.NormalizedMachineEvent{
		EventID:          "ev-1",
		MachineID:        "IMM-01",
		EventType:        model.EventCycleCompleted,
		NormalizedStatus: model.StatusRunning,
		SourceTimestamp:  time.Now().UTC().Format(time.RFC3339),
	}, "uuid-imm-01")

	var env1, env2 ws.Envelope
	require.NoError(t, conn.ReadJSON(&env1))
	require.NoError(t, conn.ReadJSON(&env2))
	assert.Equal(t, "telemetry:event", env1.Event)
	assert.Equal(t, "machine:cycle_completed", env2.Event)
}
