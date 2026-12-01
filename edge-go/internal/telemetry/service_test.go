package telemetry_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/goleak"

	"mes/edge-go/internal/model"
	"mes/edge-go/internal/telemetry"
)

type mockRepo struct {
	mu           sync.Mutex
	machines     map[string]*model.Machine
	events       map[string]*model.MachineEventLog
	currentState map[string]*model.MachineCurrentState
	segments     []*model.MachineTimeSegment
	reasons      map[string]*model.DowntimeReason
}

func newMockRepo() *mockRepo {
	return &mockRepo{
		machines: map[string]*model.Machine{
			"IMM-01": {ID: "uuid-imm-01", Code: "IMM-01", Name: "Battenfeld 150T"},
		},
		events: make(map[string]*model.MachineEventLog),
		currentState: map[string]*model.MachineCurrentState{
			"uuid-imm-01": {
				MachineID:          "uuid-imm-01",
				NormalizedStatus:   model.StatusIdle,
				LastEventTimestamp: time.Now().UTC().Add(-60 * time.Second),
				ConnectionStatus:   "ONLINE",
			},
		},
		reasons: map[string]*model.DowntimeReason{
			"UNP-HYD-JAM": {ID: "reason-1", Code: "UNP-HYD-JAM"},
		},
	}
}

func (m *mockRepo) FindMachineByIdentifier(_ context.Context, id string) (*model.Machine, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, mach := range m.machines {
		if mach.ID == id || mach.Code == id {
			return mach, nil
		}
	}
	return nil, telemetry.ErrMachineNotFound
}

func (m *mockRepo) GetMachineWithSnapshot(_ context.Context, id string) (*model.Machine, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, mach := range m.machines {
		if mach.ID == id {
			cp := *mach
			cp.CurrentState = m.currentState[id]
			return &cp, nil
		}
	}
	return nil, telemetry.ErrMachineNotFound
}

func (m *mockRepo) EventExists(_ context.Context, eventID string) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, ok := m.events[eventID]
	return ok, nil
}

func (m *mockRepo) FindCurrentState(_ context.Context, machineID string) (*model.MachineCurrentState, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if st, ok := m.currentState[machineID]; ok {
		cp := *st
		return &cp, nil
	}
	return nil, nil
}

func (m *mockRepo) FindDowntimeReasonByCode(_ context.Context, code string) (*model.DowntimeReason, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.reasons[code], nil
}

func (m *mockRepo) CommitTelemetry(_ context.Context, seg *model.MachineTimeSegment, st *model.MachineCurrentState, log *model.MachineEventLog) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if seg != nil {
		m.segments = append(m.segments, seg)
	}
	m.currentState[st.MachineID] = st
	m.events[log.EventID] = log
	return nil
}

func TestIngestionService_ParityAndBridge(t *testing.T) {
	defer goleak.VerifyNone(t)

	var receivedCount int
	var mu sync.Mutex
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		receivedCount++
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	bridge := telemetry.NewBridge(srv.URL, "secret", 16)
	ctx, cancel := context.WithCancel(context.Background())
	bridge.Start(ctx)
	defer func() {
		cancel()
		bridge.Stop()
	}()

	repo := newMockRepo()
	svc := telemetry.NewIngestionService(repo, bridge)

	ct := 20.4
	cc := int64(15)
	sample := model.NormalizedMachineEvent{
		EventID:          "e-100",
		MachineID:        "IMM-01",
		SourceID:         "SIM-IMM-01",
		SourceType:       model.SourceSimulator,
		SourceTimestamp:  time.Now().UTC().Format(time.RFC3339),
		EventType:        model.EventCycleCompleted,
		NormalizedStatus: model.StatusRunning,
		Metrics:          &model.EventMetrics{CycleCounter: &cc, CycleTimeSeconds: &ct},
	}

	// 1. Valid ingestion + state transition segment (IDLE -> RUNNING => UNALLOCATED)
	res, err := svc.IngestEvent(ctx, sample)
	require.NoError(t, err)
	assert.Equal(t, "PROCESSED", res.Status)
	assert.Equal(t, "uuid-imm-01", res.MachineID)
	assert.Equal(t, "IMM-01", res.MachineCode)
	require.Len(t, repo.segments, 1)
	assert.Equal(t, "UNALLOCATED", repo.segments[0].Category)

	// 2. Idempotency check (duplicate eventId dropped)
	dup, err := svc.IngestEvent(ctx, sample)
	require.NoError(t, err)
	assert.Equal(t, "DUPLICATE_DROPPED", dup.Status)
	assert.Len(t, repo.segments, 1)

	// 3. Concurrent ingestion race test
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			ev := sample
			ev.EventID = fmt.Sprintf("e-conc-%d", idx)
			_, iErr := svc.IngestEvent(ctx, ev)
			assert.NoError(t, iErr)
		}(i)
	}
	wg.Wait()

	require.Eventually(t, func() bool {
		mu.Lock()
		defer mu.Unlock()
		return receivedCount >= 1
	}, 2*time.Second, 20*time.Millisecond)
}
