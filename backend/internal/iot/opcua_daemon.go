package iot

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/gopcua/opcua"
	"github.com/gopcua/opcua/ua"
	"mes/backend/internal/telemetry"
)

type OpcUaSessionState struct {
	MachineCode string `json:"machineCode"`
	EndpointURL string `json:"endpointUrl"`
	Connected   bool   `json:"connected"`
	LastReadAt  string `json:"lastReadAt,omitempty"`
	LastError   string `json:"lastError,omitempty"`
}

// OpcUaClientDaemon manages per-machine OPC-UA client sessions with context cancellation.
type OpcUaClientDaemon struct {
	telemetry *telemetry.IngestionService
	selector  *IngestSourceSelector

	mu       sync.RWMutex
	clients  map[string]*opcua.Client
	sessions map[string]*OpcUaSessionState
}

func NewOpcUaClientDaemon(tele *telemetry.IngestionService, selector *IngestSourceSelector) *OpcUaClientDaemon {
	return &OpcUaClientDaemon{
		telemetry: tele,
		selector:  selector,
		clients:   make(map[string]*opcua.Client),
		sessions:  make(map[string]*OpcUaSessionState),
	}
}

func (d *OpcUaClientDaemon) GetStatus() map[string]any {
	d.mu.RLock()
	defer d.mu.RUnlock()

	list := make([]OpcUaSessionState, 0, len(d.sessions))
	for _, s := range d.sessions {
		list = append(list, *s)
	}
	return map[string]any{
		"activeSessions": len(d.clients),
		"sessions":       list,
	}
}

func (d *OpcUaClientDaemon) ConnectMachine(ctx context.Context, machineCode string, cfg *OpcUaClientConfig) (OpcUaSessionState, error) {
	endpoint := ""
	if cfg != nil && cfg.EndpointURL != "" {
		endpoint = cfg.EndpointURL
	} else if d.selector != nil {
		if src, ok := d.selector.GetMachineSource(machineCode); ok && src.OpcUaConfig != nil {
			endpoint = src.OpcUaConfig.EndpointURL
		}
	}
	if endpoint == "" {
		return OpcUaSessionState{}, fmt.Errorf("no OPC-UA endpoint configured for %s", machineCode)
	}

	c, err := opcua.NewClient(endpoint, opcua.SecurityMode(ua.MessageSecurityModeNone))
	if err != nil {
		return OpcUaSessionState{}, err
	}

	connectCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := c.Connect(connectCtx); err != nil {
		st := OpcUaSessionState{
			MachineCode: machineCode,
			EndpointURL: endpoint,
			Connected:   false,
			LastError:   err.Error(),
		}
		d.mu.Lock()
		d.sessions[machineCode] = &st
		d.mu.Unlock()
		return st, err
	}

	st := OpcUaSessionState{
		MachineCode: machineCode,
		EndpointURL: endpoint,
		Connected:   true,
	}
	d.mu.Lock()
	if old, ok := d.clients[machineCode]; ok {
		_ = old.Close(ctx)
	}
	d.clients[machineCode] = c
	d.sessions[machineCode] = &st
	d.mu.Unlock()

	return st, nil
}

func (d *OpcUaClientDaemon) DisconnectMachine(ctx context.Context, machineCode string) OpcUaSessionState {
	d.mu.Lock()
	defer d.mu.Unlock()
	if c, ok := d.clients[machineCode]; ok {
		_ = c.Close(ctx)
		delete(d.clients, machineCode)
	}
	if st, ok := d.sessions[machineCode]; ok {
		st.Connected = false
		return *st
	}
	return OpcUaSessionState{MachineCode: machineCode, Connected: false}
}

func (d *OpcUaClientDaemon) ReadMachineNodes(ctx context.Context, machineCode string) (map[string]any, error) {
	d.mu.RLock()
	c, ok := d.clients[machineCode]
	d.mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("machine %s is not connected via OPC-UA", machineCode)
	}

	req := &ua.ReadRequest{
		MaxAge: 2000,
		NodesToRead: []*ua.ReadValueID{
			{NodeID: ua.NewNumericNodeID(0, 2259), AttributeID: ua.AttributeIDValue}, // ServerStatus.State
		},
		TimestampsToReturn: ua.TimestampsToReturnBoth,
	}
	resp, err := c.Read(ctx, req)
	if err != nil {
		return nil, err
	}

	d.mu.Lock()
	if st, exists := d.sessions[machineCode]; exists {
		st.LastReadAt = time.Now().UTC().Format(time.RFC3339Nano)
	}
	d.mu.Unlock()

	var val any
	if len(resp.Results) > 0 && resp.Results[0].Value != nil {
		val = resp.Results[0].Value.Value()
	}
	return map[string]any{
		"machineCode": machineCode,
		"serverState": val,
		"readAt":      time.Now().UTC().Format(time.RFC3339Nano),
	}, nil
}

func (d *OpcUaClientDaemon) StopAll(ctx context.Context) {
	d.mu.Lock()
	defer d.mu.Unlock()
	for code, c := range d.clients {
		_ = c.Close(ctx)
		delete(d.clients, code)
	}
}
