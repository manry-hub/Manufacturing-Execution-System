# Implementation Workflow 019: Native WebSocket Cutover on Go (Phase 3)

**Status:** `COMPLETE`  
**Target Outcome:** Replace the Socket.IO telemetry transport with a native WebSocket hub (`edge-go/internal/ws/hub.go` on `/ws/telemetry`), eliminate the NestJS HTTP bridge hop for telemetry events, and migrate `frontend/src/hooks/useTelemetrySocket.ts` to native browser `WebSocket` while keeping all domain event callbacks intact.  
**Owner:** Backend & Frontend Engineering  
**References:**

- [telemetry.gateway.ts](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/backend/src/modules/telemetry/telemetry.gateway.ts)
- [useTelemetrySocket.ts](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/frontend/src/hooks/useTelemetrySocket.ts)
- [018-go-oee-analytics-strangler-migration.md](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/.agent-knowledge/dynamic/workflows/018-go-oee-analytics-strangler-migration.md)

---

## 1. Objective and Scope

### Objective

Serve real-time shop-floor telemetry and domain events directly from `edge-go` over native WebSockets (`/ws/telemetry`), removing `socket.io-client` overhead and eliminating the extra HTTP hop for high-frequency telemetry events.

### In Scope

- `edge-go/internal/ws/hub.go` — Goroutine-driven WebSocket hub (`gorilla/websocket`) with room subscriptions (`plant:all`, `machine:<id>`, `module:<name>`), `ping`/`pong` latency measurement, bounded per-client send queues, and clean `context.Context` shutdown.
- Direct `TelemetryIngestionService -> ws.Hub` broadcast in `edge-go` (keeping `Bridge` optional when `NESTJS_BRIDGE_URL` is explicitly configured).
- Internal publish endpoint `POST /api/v1/ws/internal/publish` in `edge-go` so NestJS `TelemetryGateway` forwards domain events (`production:*`, `quality:*`, `packaging:*`, `maintenance:*`, `materials:*`, `scheduling:*`) to Go WebSocket clients when `EDGE_GO_ENABLED=true`.
- Migrate `frontend/src/hooks/useTelemetrySocket.ts` from `socket.io-client` to native `WebSocket` with exponential-backoff reconnection and identical hook API.
- Route `/ws/telemetry` in `frontend/vite.config.ts` to `ws://localhost:8080` when `EDGE_GO_ENABLED=true`.

### Out of Scope

- Removing `TelemetryGateway` from NestJS (retained as fallback when `EDGE_GO_ENABLED=false` and as domain-event forwarder).

---

## 2. Staged Execution Plan

### Stage 1: Go WebSocket Hub & Direct Broadcast

1. Implement `edge-go/internal/ws/hub.go` and `hub_test.go` (with `goleak.VerifyNone`).
2. Wire `ws.Hub` into `edge-go/internal/telemetry/service.go`, `handler/routes.go` (`/ws/telemetry` + `POST /api/v1/ws/internal/publish`), and `cmd/edge/main.go`.

### Stage 2: NestJS Domain Forwarder & Frontend Native WebSocket

1. Add `EDGE_GO_ENABLED=true` forwarding in `backend/src/modules/telemetry/telemetry.gateway.ts` to `POST http://localhost:8080/api/v1/ws/internal/publish`.
2. Update `frontend/src/hooks/useTelemetrySocket.ts` to native `WebSocket` and update `frontend/vite.config.ts` `/ws/telemetry` proxy.
3. Run `go test -race -count=1 ./...`, `pnpm --filter backend test`, `pnpm --filter frontend build`, and live WebSocket UAT.

---

## 3. Verification and Acceptance Criteria

| Check | Method | Acceptance Criteria |
| --- | --- | --- |
| WebSocket Hub Concurrency & Leak Safety | `cd edge-go && go test -race -count=1 ./...` | Room subscribe/broadcast, ping/pong, and disconnect pass with zero goroutine leaks |
| Frontend Build & Hook Compatibility | `pnpm --filter frontend build` | TypeScript & Vite build succeed with zero component changes |
| Backend Regression | `pnpm --filter backend test` | All 36 Vitest suites pass |
| Live Native WS UAT | `wscat`/Node WebSocket client + `simulate-euromap77` | Native WS client on `ws://localhost:8080/ws/telemetry` receives `telemetry:event` & `machine:cycle_completed` |
