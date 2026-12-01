package andon_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"mes/edge-go/internal/andon"
	"mes/edge-go/internal/model"
)

type mockRepo struct {
	mu      sync.Mutex
	tickets map[string]*model.AndonTicket
}

func newMockRepo() *mockRepo {
	return &mockRepo{tickets: make(map[string]*model.AndonTicket)}
}

func (m *mockRepo) FindAll(_ context.Context, machineID, status, category string) ([]model.AndonTicket, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []model.AndonTicket
	for _, t := range m.tickets {
		if machineID != "" && t.MachineID != machineID {
			continue
		}
		if status != "" && t.Status != status {
			continue
		}
		if category != "" && t.Category != category {
			continue
		}
		out = append(out, *t)
	}
	return out, nil
}

func (m *mockRepo) FindByID(_ context.Context, id string) (*model.AndonTicket, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	t, ok := m.tickets[id]
	if !ok {
		return nil, andon.ErrTicketNotFound
	}
	cp := *t
	return &cp, nil
}

func (m *mockRepo) FindOpenByMachine(_ context.Context, machineID string) (*model.AndonTicket, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, t := range m.tickets {
		if t.MachineID == machineID && (t.Status == "OPEN" || t.Status == "ACKNOWLEDGED") {
			cp := *t
			return &cp, nil
		}
	}
	return nil, nil
}

func (m *mockRepo) ResolveMachineID(_ context.Context, id string) (string, error) { return id, nil }
func (m *mockRepo) FindDefaultUserID(_ context.Context) (string, error)         { return "admin-1", nil }
func (m *mockRepo) CountTickets(_ context.Context) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return int64(len(m.tickets)), nil
}
func (m *mockRepo) Create(_ context.Context, t *model.AndonTicket) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.tickets[t.ID] = t
	return nil
}
func (m *mockRepo) Save(_ context.Context, t *model.AndonTicket) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.tickets[t.ID] = t
	return nil
}

func TestAndonService_FaultAndLifecycle(t *testing.T) {
	repo := newMockRepo()
	svc := andon.NewService(repo, nil)
	ctx := context.Background()

	// 1. Automated fault creates 1 OPEN ticket; second fault on same machine is deduplicated
	ev := model.NormalizedMachineEvent{
		EventType: model.EventFaultStarted,
		Fault:     &model.EventFault{FaultCode: "UNP-HYD-JAM"},
	}
	svc.OnFaultEvent(ctx, ev, "m-10")
	svc.OnFaultEvent(ctx, ev, "m-10")

	list, err := svc.FindAll(ctx, "m-10", "OPEN", "")
	require.NoError(t, err)
	require.Len(t, list, 1)
	assert.Equal(t, "MAINTENANCE", list[0].Category)

	// 2. Acknowledge -> Resolve
	ack, err := svc.AcknowledgeTicket(ctx, list[0].ID, "tech-1")
	require.NoError(t, err)
	assert.Equal(t, "ACKNOWLEDGED", ack.Status)
	require.NotNil(t, ack.ResponseTime)

	res, err := svc.ResolveTicket(ctx, ack.ID, andon.ResolveTicketRequest{
		ConfirmedRootCause: "Burst hydraulic hose",
		CorrectiveAction:   "Replaced hose",
	})
	require.NoError(t, err)
	assert.Equal(t, "RESOLVED", res.Status)
	require.NotNil(t, res.ResolutionTime)

	// 3. Pareto & MTTR
	pareto, err := svc.GetParetoAnalytics(ctx)
	require.NoError(t, err)
	require.Len(t, pareto, 1)

	mttr, err := svc.GetMttrAnalytics(ctx)
	require.NoError(t, err)
	assert.Equal(t, 1, mttr["resolvedCount"])
	_ = time.Second
}
