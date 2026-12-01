# 044 — Implement Native WebSocket Cutover on Go (Phase 3)

Date: 2026-12-01

## Checklist

- [x] Created `feature/go-native-websocket-cutover` branch and Workflow `019-go-native-websocket-cutover.md`
- [x] Implemented `edge-go/internal/ws/hub.go` (`gorilla/websocket` Hub on `/ws/telemetry` with room routing, `ping`/`pong`, bounded per-client queues, and clean `Stop()`)
- [x] Wired direct `TelemetryIngestionService -> ws.Hub` broadcast and `POST /api/v1/ws/internal/publish` for NestJS domain events
- [x] Migrated `frontend/src/hooks/useTelemetrySocket.ts` from `socket.io-client` to native browser `WebSocket` and added `/ws/telemetry` Vite proxy
- [x] Verified `go test -race -count=1 ./...`, `go build ./cmd/edge`, `pnpm --filter backend test`, and `pnpm --filter frontend build`

## Change Description

Replaced the Socket.IO telemetry transport with a native WebSocket hub in `edge-go/` (`/ws/telemetry`), removing the NestJS HTTP bridge hop for telemetry events while preserving domain event delivery from NestJS (`packaging`, `maintenance`, `quality`, `materials`, `production`, `scheduling`) via `POST /api/v1/ws/internal/publish`. Migrated `frontend/src/hooks/useTelemetrySocket.ts` to native browser `WebSocket` with exponential backoff reconnection and identical hook API.

## Modified Files

- `edge-go/internal/ws/hub.go` — add
- `edge-go/internal/ws/hub_test.go` — add
- `edge-go/internal/telemetry/service.go` — edit (added `Broadcaster` interface for direct `ws.Hub` push)
- `edge-go/internal/handler/routes.go` — edit (mounted `/ws/telemetry` and `POST /api/v1/ws/internal/publish`)
- `edge-go/cmd/edge/main.go` — edit (wired `ws.NewHub()`)
- `backend/src/modules/telemetry/telemetry.gateway.ts` — edit (added `EDGE_GO_ENABLED=true` domain event forwarder)
- `frontend/src/hooks/useTelemetrySocket.ts` — edit (migrated to native `WebSocket`)
- `frontend/vite.config.ts` — edit (added `/ws/telemetry` WebSocket proxy under `EDGE_GO_ENABLED=true`)
- `.agent-knowledge/dynamic/workflows/019-go-native-websocket-cutover.md` — add

## Review

- Result: Phase 3 Native WebSocket cutover implemented and verified.
- Verification:
  - `cd edge-go && go test -race -count=1 ./...` — Passed (`internal/analytics`, `internal/iot`, `internal/oee`, `internal/simulator`, `internal/telemetry`, `internal/ws` with `goleak.VerifyNone`).
  - `cd edge-go && go build ./cmd/edge` — Passed.
  - `pnpm --filter backend test` — Passed (`36/36` suites, `211/211` tests).
  - `pnpm --filter frontend build` — Passed (`vite build` succeeded).
  - `git diff --stat -- tests/` — Clean.
- Follow-up: Commit and push `feature/go-native-websocket-cutover` upon user approval.

## UAT (User Acceptance Test) Verification

| # | Test | Result |
| --- | --- | --- |
| 1 | Native WebSocket Hub round-trip (`subscribe:machine`, `subscribe:module`, `ping`/`pong`, `telemetry:event`, `machine:cycle_completed`) | Pass (verified via `gorilla/websocket` dialer in `hub_test.go` with `-race` and `goleak.VerifyNone`) |
