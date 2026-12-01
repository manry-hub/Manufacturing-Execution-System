package ws

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"mes/edge-go/internal/model"
)

type Envelope struct {
	Event string `json:"event"`
	Data  any    `json:"data"`
}

type clientMessage struct {
	Type      string `json:"type"`
	MachineID string `json:"machineId,omitempty"`
	Module    string `json:"module,omitempty"`
	Timestamp int64  `json:"ts,omitempty"`
}

type client struct {
	hub   *Hub
	conn  *websocket.Conn
	send  chan []byte
	rooms map[string]struct{}
}

// Hub manages native WebSocket connections and room-scoped broadcasts.
type Hub struct {
	mu       sync.RWMutex
	clients  map[*client]struct{}
	rooms    map[string]map[*client]struct{}
	upgrader websocket.Upgrader
	wg       sync.WaitGroup
	ctx      context.Context
	cancel   context.CancelFunc
}

func NewHub() *Hub {
	ctx, cancel := context.WithCancel(context.Background())
	return &Hub{
		clients: make(map[*client]struct{}),
		rooms:   make(map[string]map[*client]struct{}),
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool { return true },
		},
		ctx:    ctx,
		cancel: cancel,
	}
}

func (h *Hub) Stop() {
	h.cancel()
	h.mu.Lock()
	for c := range h.clients {
		_ = c.conn.Close()
	}
	h.mu.Unlock()
	h.wg.Wait()
}

func (h *Hub) ServeWS(w http.ResponseWriter, r *http.Request) {
	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}

	c := &client{
		hub:   h,
		conn:  conn,
		send:  make(chan []byte, 256),
		rooms: make(map[string]struct{}),
	}

	h.register(c)
	h.joinRoom(c, "plant:all")

	h.wg.Add(2)
	go h.writePump(c)
	go h.readPump(c)
}

func (h *Hub) register(c *client) {
	h.mu.Lock()
	h.clients[c] = struct{}{}
	h.mu.Unlock()
}

func (h *Hub) unregister(c *client) {
	h.mu.Lock()
	if _, ok := h.clients[c]; ok {
		delete(h.clients, c)
		for room := range c.rooms {
			if members, exists := h.rooms[room]; exists {
				delete(members, c)
				if len(members) == 0 {
					delete(h.rooms, room)
				}
			}
		}
		close(c.send)
	}
	h.mu.Unlock()
}

func (h *Hub) joinRoom(c *client, room string) {
	if room == "" {
		return
	}
	h.mu.Lock()
	if _, ok := h.clients[c]; ok {
		c.rooms[room] = struct{}{}
		if h.rooms[room] == nil {
			h.rooms[room] = make(map[*client]struct{})
		}
		h.rooms[room][c] = struct{}{}
	}
	h.mu.Unlock()
}

func (h *Hub) leaveRoom(c *client, room string) {
	if room == "" {
		return
	}
	h.mu.Lock()
	delete(c.rooms, room)
	if members, exists := h.rooms[room]; exists {
		delete(members, c)
		if len(members) == 0 {
			delete(h.rooms, room)
		}
	}
	h.mu.Unlock()
}

// BroadcastToRooms sends an event envelope once to every unique client in any of the given rooms.
func (h *Hub) BroadcastToRooms(rooms []string, event string, data any) {
	raw, err := json.Marshal(Envelope{Event: event, Data: data})
	if err != nil {
		return
	}

	h.mu.RLock()
	targets := make(map[*client]struct{})
	for _, room := range rooms {
		for c := range h.rooms[room] {
			targets[c] = struct{}{}
		}
	}
	for c := range targets {
		select {
		case c.send <- raw:
		default:
			// Drop message for slow consumer rather than blocking the hub
		}
	}
	h.mu.RUnlock()
}

// BroadcastTelemetry mirrors NestJS TelemetryGateway.broadcastTelemetry directly in Go.
func (h *Hub) BroadcastTelemetry(event model.NormalizedMachineEvent, internalMachineID string) {
	payload := map[string]any{
		"eventId":           event.EventID,
		"machineId":         event.MachineID,
		"internalMachineId": internalMachineID,
		"eventType":         event.EventType,
		"normalizedStatus":  event.NormalizedStatus,
		"rawStatus":         event.RawStatus,
		"sourceTimestamp":   event.SourceTimestamp,
		"metrics":           event.Metrics,
		"fault":             event.Fault,
	}

	rooms := []string{"plant:all", "machine:" + event.MachineID}
	if internalMachineID != "" && internalMachineID != event.MachineID {
		rooms = append(rooms, "machine:"+internalMachineID)
	}
	h.BroadcastToRooms(rooms, "telemetry:event", payload)

	switch event.EventType {
	case model.EventCycleCompleted:
		h.BroadcastToRooms([]string{"plant:all"}, "machine:cycle_completed", payload)
	case model.EventMachineStateChanged:
		h.BroadcastToRooms([]string{"plant:all"}, "machine:state_changed", payload)
	case model.EventFaultStarted:
		h.BroadcastToRooms([]string{"plant:all"}, "machine:fault_asserted", payload)
	case model.EventFaultCleared:
		h.BroadcastToRooms([]string{"plant:all"}, "machine:fault_cleared", payload)
	}
}

func (h *Hub) readPump(c *client) {
	defer func() {
		h.wg.Done()
		h.unregister(c)
		_ = c.conn.Close()
	}()

	_ = c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	})

	for {
		_, msgBytes, err := c.conn.ReadMessage()
		if err != nil {
			return
		}
		_ = c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))

		var msg clientMessage
		if err := json.Unmarshal(msgBytes, &msg); err != nil {
			continue
		}

		switch msg.Type {
		case "subscribe:plant":
			h.joinRoom(c, "plant:all")
		case "subscribe:machine":
			if msg.MachineID != "" {
				h.joinRoom(c, "machine:"+msg.MachineID)
			}
		case "unsubscribe:machine":
			if msg.MachineID != "" {
				h.leaveRoom(c, "machine:"+msg.MachineID)
			}
		case "subscribe:module":
			if msg.Module != "" {
				h.joinRoom(c, "module:"+msg.Module)
			}
		case "unsubscribe:module":
			if msg.Module != "" {
				h.leaveRoom(c, "module:"+msg.Module)
			}
		case "ping":
			if raw, mErr := json.Marshal(Envelope{Event: "pong", Data: map[string]any{"ts": msg.Timestamp}}); mErr == nil {
				h.mu.RLock()
				if _, ok := h.clients[c]; ok {
					select {
					case c.send <- raw:
					default:
					}
				}
				h.mu.RUnlock()
			}
		}
	}
}

func (h *Hub) writePump(c *client) {
	ticker := time.NewTicker(30 * time.Second)
	defer func() {
		ticker.Stop()
		h.wg.Done()
		_ = c.conn.Close()
	}()

	for {
		select {
		case <-h.ctx.Done():
			return
		case msg, ok := <-c.send:
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			_ = c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
