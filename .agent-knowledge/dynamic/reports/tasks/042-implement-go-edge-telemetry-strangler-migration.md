# 042 — Implement Go Edge & Telemetry Strangler Fig Migration (Phase 1)

Date: 2026-12-01

## Checklist

- [x] Created `feature/go-edge-telemetry-migration` branch from `develop`
- [x] Recorded `ADR-001` and Workflow `017-go-edge-telemetry-strangler-migration.md`
- [x] Scaffolded `edge-go/` Go module with Gin, GORM (`go-mssqldb`), MQTT, OPC-UA, Modbus TCP, and JWT middleware
- [x] Implemented `TelemetryIngestionService` parity and non-blocking Socket.IO bridge to NestJS `TelemetryGateway`
- [x] Ported `iot-gateway` (Euromap 77, MQTT, Modbus TCP, OPC-UA, IngestSourceSelector) and `simulator` with bounded goroutines
- [x] Guarded NestJS daemons behind `EDGE_GO_ENABLED=true` and added Vite proxy routing in `frontend/vite.config.ts`
- [x] Verified `go test -race ./...` (with `goleak`), `go build ./cmd/edge`, and `pnpm --filter frontend build`

## Change Description

Extracted the concurrency-bound `iot-gateway`, `telemetry`, and `simulator` domains from NestJS (`backend/`) into a standalone Go service (`edge-go/`) using the Strangler Fig pattern. `backend/prisma/schema.prisma` remains the sole DDL/migration owner while `edge-go` reads/writes existing SQL Server tables via GORM (`gorm.io/driver/sqlserver`). Processed telemetry events are forwarded over a bounded async channel to NestJS (`POST /api/v1/telemetry/internal/broadcast`) so `TelemetryGateway` continues serving the unmodified React 19 `socket.io-client` frontend.

## Modified Files

- `edge-go/` (`go.mod`, `cmd/edge/main.go`, `internal/config/`, `internal/middleware/`, `internal/model/`, `internal/telemetry/`, `internal/iot/`, `internal/simulator/`, `internal/handler/`) — add
- `backend/src/modules/telemetry/telemetry.controller.ts` — edit (added `POST /api/v1/telemetry/internal/broadcast`)
- `backend/src/modules/iot-gateway/services/modbus-tcp-gateway.service.ts` — edit (added `EDGE_GO_ENABLED` guard)
- `backend/src/modules/iot-gateway/services/mqtt-ingestion.service.ts` — edit (added `EDGE_GO_ENABLED` guard)
- `backend/src/modules/iot-gateway/services/opcua-client-daemon.service.ts` — edit (added `EDGE_GO_ENABLED` guard)
- `frontend/vite.config.ts` — edit (added `EDGE_GO_ENABLED` proxy rules to `edge-go`)
- `.agent-knowledge/dynamic/docs/notes/ADR-001-go-edge-telemetry-strangler-fig.md` — add
- `.agent-knowledge/dynamic/workflows/017-go-edge-telemetry-strangler-migration.md` — add

## Review

- Result: Phase 1 Go service implemented, race-tested, and compiled; NestJS and Vite cutover wiring in place.
- Verification:
  - `cd edge-go && go test -race -count=1 ./...` — Passed (`internal/telemetry`, `internal/iot`, `internal/simulator`, with `goleak.VerifyNone`).
  - `cd edge-go && go build ./cmd/edge` — Passed.
  - `pnpm --filter frontend build` — Passed (`vite build` succeeded).
  - `pnpm --filter backend test` — **Passed** (`36/36` test files, `211/211` tests passed against SQL Server).
  - `git diff --stat -- tests/` — Clean (0 existing test files modified).
- Follow-up: Start `docker compose up -d` (SQL Server + Mosquitto) and run live end-to-end UAT with `EDGE_GO_ENABLED=true`.

## UAT (User Acceptance Test) Verification

| # | Test | Result |
| --- | --- | --- |
| 1 | `edge-go` Mosquitto MQTT connection (`GET /api/v1/iot-gateway/status`) | Pass (`connected: true` on `mqtt://localhost:1883`) |
| 2 | `POST /api/v1/iot-gateway/simulate-euromap77` -> SQL Server persistence & snapshot (`GET /api/v1/telemetry/machines/IMM-01/latest`) | Pass (`PROCESSED`, `IMM-01` updated to `RUNNING`, `currentCycleTime: 21.5`) |
| 3 | `POST /api/v1/simulator/speed` (10x), `start`, `stop` + Go -> NestJS Socket.IO bridge (`GET /health`) | Pass (`bridgeDelivered: 2`, `bridgeDropped: 0`) |
