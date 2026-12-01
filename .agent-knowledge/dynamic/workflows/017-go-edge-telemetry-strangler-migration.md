# Implementation Workflow 017: Go Edge & Telemetry Strangler Fig Migration

**Status:** `PROPOSED`  
**Target Outcome:** Extract `iot-gateway`, `telemetry`, and `simulator` from the NestJS monolith into a standalone Go 1.24 service (`edge-go/`) using Gin, GORM (`go-mssqldb`), and bounded goroutine pipelines, bridged to NestJS `TelemetryGateway` (Socket.IO) with verified behavioral parity and zero frontend regressions.  
**Owner:** Backend & Industrial IoT Engineering  
**References:**

- [schema.prisma](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/backend/prisma/schema.prisma)
- [iot-gateway.controller.ts](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/backend/src/modules/iot-gateway/iot-gateway.controller.ts)
- [telemetry.service.ts](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/backend/src/modules/telemetry/telemetry.service.ts)
- [telemetry.gateway.ts](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/backend/src/modules/telemetry/telemetry.gateway.ts)
- [simulator.service.ts](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/backend/src/modules/simulator/simulator.service.ts)
- [virtual-edge-gateway.ts](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/backend/scripts/virtual-edge-gateway.ts)
- [modbus-plc-simulator.ts](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/backend/scripts/modbus-plc-simulator.ts)
- [docker-compose.yml](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/docker-compose.yml)

---

## 1. Objective and Scope

### Objective

Deliver a production-grade Strangler Fig migration of the MES edge ingestion, telemetry projection, and machine simulation domains (`iot-gateway`, `telemetry`, `simulator`) from NestJS (`backend/`) into `edge-go/`, achieving deterministic concurrency via goroutines and channels while preserving 100% REST API compatibility, SQL Server schema ownership in Prisma, and live Socket.IO delivery to the React 19 frontend.

### In Scope

- Golden-fixture baseline capture from the existing NestJS `iot-gateway`, `telemetry`, and `simulator` modules (REST payloads, SQL Server row projections, and Socket.IO broadcast events).
- New Go 1.24 module (`edge-go/`) using Gin, GORM (`gorm.io/driver/sqlserver`), `paho.mqtt.golang`, `gopcua/opcua`, `simonvetter/modbus`, and `golang-jwt/jwt/v5`.
- Bounded goroutine & `context.Context` lifecycle management for MQTT ingestion, Modbus TCP polling/writes, OPC-UA client daemon, Euromap 77 mapping, and virtual machine simulator ticks.
- Telemetry ingestion parity: idempotency on `machine_event_logs.event_id`, `machine_current_states` upsert, and `machine_time_segments` duration/downtime slicing.
- Non-blocking HTTP/MQTT bridge from `edge-go` to NestJS `TelemetryGateway` (`/ws/telemetry` Socket.IO rooms) so `frontend/` requires zero changes.
- Feature-flag isolation (`EDGE_GO_ENABLED=true`) in NestJS to disable duplicate local daemons during cutover, plus Vite/reverse-proxy routing.
- Architecture Decision Record (`ADR-001`) documenting the Strangler Fig boundary and Prisma-as-DDL-owner invariant.

### Out of Scope

- Migrating core MES business domains (`auth`, `iam`, `production`, `oee`, `quality`, `maintenance`, `materials`, `packaging`, `scheduling`, `traveler`, `andon`, `integration`, `analytics`, `master-data`, `audit`).
- Running `gorm.AutoMigrate()` or altering SQL Server DDL from Go (`backend/prisma/schema.prisma` remains the sole DDL owner).
- Replacing `socket.io-client` in `frontend/` with native WebSockets (deferred to a later phase).

### Assumptions and Open Questions

- **Branching Discipline:** Execution will occur on a dedicated `feature/go-edge-telemetry-migration` branch created from `develop`.
- **Test Integrity:** Existing NestJS tests under `backend/` will not be weakened or modified to force a pass (`git diff --stat -- tests/` must remain clean).
- **Shared Secrets:** `edge-go` will share `JWT_SECRET` (for `JwtAuthGuard` parity) and a dedicated internal bridge secret (for `POST /api/v1/telemetry/internal/broadcast`) via environment variables.

---

## 2. Staged Execution Plan

### Stage 1: Baseline Capture, Branch Setup & ADR

**Objective:** Lock down the behavioral baseline from the raw NestJS source and SQL Server schema before writing Go code.

1. Create branch `feature/go-edge-telemetry-migration` from `develop`.
2. Record `ADR-001` in `.agent-knowledge/dynamic/docs/notes/` defining the Strangler Fig boundary, Prisma DDL ownership, and `EDGE_GO_ENABLED` cutover flag.
3. Inspect raw source contracts (`telemetry.service.ts`, `euromap77-mapper.service.ts`, `modbus-tcp-gateway.service.ts`, `mqtt-ingestion.service.ts`, `opcua-client-daemon.service.ts`, `simulator.service.ts`, `schema.prisma`) and capture golden fixtures using `virtual-edge-gateway.ts`, `modbus-plc-simulator.ts`, and existing `*.spec.ts` cases.

**Exit Criteria:**

- [ ] `feature/go-edge-telemetry-migration` branch is active and clean.
- [ ] `ADR-001` is recorded and synced.
- [ ] Golden fixture dataset (REST requests/responses, Euromap 77 payloads, expected `machine_time_segments` / `machine_current_states` / `machine_event_logs` rows) is documented.

### Stage 2: Go Service Foundation & SQL Server Mapping (`edge-go/`)

**Objective:** Establish the `edge-go/` Go 1.24 module, configuration, JWT middleware, and GORM models mapped to existing SQL Server tables.

1. Initialize `edge-go/go.mod` (`go 1.24.4`) with `gin`, `gorm`, `gorm.io/driver/sqlserver`, `golang-jwt/jwt/v5`, `paho.mqtt.golang`, `gopcua/opcua`, `simonvetter/modbus`, and `go.uber.org/goleak`.
2. Implement `edge-go/internal/config/` and `edge-go/internal/middleware/jwt_auth.go` matching NestJS `JwtAuthGuard` claim validation.
3. Implement `edge-go/internal/model/telemetry_models.go` mapping `areas`, `machines`, `machine_current_states`, `machine_event_logs`, `machine_time_segments`, and `downtime_reasons` with exact SQL Server column names and types (no `AutoMigrate`).
4. Add `GET /health` and `net/http/pprof` debug endpoints (gated for non-production/internal use).

**Exit Criteria:**

- [ ] `cd edge-go && go build ./cmd/edge` succeeds cleanly.
- [ ] GORM connects to SQL Server 2022 (`docker-compose.yml`) and resolves machines by `id` and `code`.

### Stage 3: Telemetry Ingestion & NestJS Socket.IO Bridge

**Objective:** Implement idempotent telemetry ingestion, time-segment slicing, and the async bridge to NestJS `TelemetryGateway`.

1. Implement `edge-go/internal/telemetry/service.go` with `sync.RWMutex`-protected machine lookup and state-start-time caches, `eventId` idempotency check, status-to-category mapping, `machine_time_segments` creation on state transitions, `machine_current_states` upsert, and `machine_event_logs` insert inside a single DB transaction.
2. Implement `edge-go/internal/telemetry/bridge.go` with a bounded buffered channel and worker goroutine delivering processed events to NestJS `POST /api/v1/telemetry/internal/broadcast` with retry/drop-metrics so slow WebSocket clients never stall ingestion.
3. Add `POST /api/v1/telemetry/internal/broadcast` in `backend/src/modules/telemetry/telemetry.controller.ts` (protected by internal shared secret) calling `TelemetryGateway.broadcastTelemetry`.

**Exit Criteria:**

- [ ] `go test -race ./internal/telemetry/...` passes all golden-fixture parity tests (idempotency, state transition slicing, snapshot query).
- [ ] Bridge delivers events to NestJS Socket.IO `/ws/telemetry` without blocking ingestion.

### Stage 4: Concurrent IoT Gateway & Simulator Pipelines

**Objective:** Port `iot-gateway` and `simulator` to bounded goroutine pipelines with clean cancellation.

1. Port `Euromap77MapperService` (`edge-go/internal/iot/euromap77.go`) and `IngestSourceSelectorService` (`edge-go/internal/iot/ingest_selector.go`).
2. Port `MqttIngestionService` (`edge-go/internal/iot/mqtt_ingestion.go`) using `paho.mqtt.golang` with bounded ring buffer for recent packets and auto-reconnect.
3. Port `ModbusTcpGatewayService` (`edge-go/internal/iot/modbus_gateway.go`) and `OpcUaClientDaemonService` (`edge-go/internal/iot/opcua_daemon.go`) with per-machine `context.Context` cancellation and worker supervision.
4. Port `SimulatorService` (`edge-go/internal/simulator/simulator.go`) with `time.Ticker` scaled by `speedMultiplier`, deterministic seed reset, and scenario triggers.
5. Expose all matching Gin routes under `/api/v1/iot-gateway/*`, `/api/v1/telemetry/*`, and `/api/v1/simulator/*`.

**Exit Criteria:**

- [ ] `go test -race ./...` passes with `goleak` confirming zero leaked goroutines on start/stop/disconnect cycles.
- [ ] `virtual-edge-gateway.ts` and `modbus-plc-simulator.ts` successfully ingest data through `edge-go`.

### Stage 5: Cutover Routing, Daemon Isolation & End-to-End Verification

**Objective:** Route edge/telemetry/simulator traffic to `edge-go` safely while keeping NestJS daemons disabled.

1. Gate NestJS `IotGatewayModule` and `SimulatorModule` background daemons behind `EDGE_GO_ENABLED=true` in `backend/` so NestJS does not double-poll PLCs or double-subscribe to Mosquitto.
2. Update `frontend/vite.config.ts` (and/or reverse proxy config) to route `/api/v1/iot-gateway`, `/api/v1/telemetry`, and `/api/v1/simulator` to `edge-go` (`:8080`) when `EDGE_GO_ENABLED=true`, leaving all other `/api/v1/*` and `/ws/telemetry` on NestJS (`:3000`).
3. Run full Go race/leak tests, NestJS Vitest regression suite, frontend build, and end-to-end parity verification against SQL Server + Mosquitto + React UI.

**Exit Criteria:**

- [ ] `go test -race ./...` passes 100%.
- [ ] `pnpm --filter backend test` and `pnpm --filter frontend build` pass with `git diff --stat -- tests/` empty.
- [ ] End-to-end live flow (`modbus-plc-simulator.ts` / `simulate-euromap77` -> `edge-go` -> SQL Server -> NestJS Socket.IO -> React UI) verified.

---

## 3. Dependencies, Risks, and Rollback

### Dependencies

- Docker services running (`mssql` on `:1433`, `mosquitto` on `:1883`) via `docker-compose.yml`.
- Go `1.24.4` toolchain installed locally (`/usr/bin/go`).
- Shared `JWT_SECRET` and internal bridge secret configured in environment.

### Risks and Mitigations

| Risk | Impact | Mitigation |
| --- | --- | --- |
| Double-polling PLCs or double-consuming MQTT by both NestJS and `edge-go` | Duplicate `machine_time_segments`, port conflicts, noisy logs | Enforce `EDGE_GO_ENABLED=true` guard in NestJS to disable local MQTT/Modbus/OPC-UA/Simulator daemons at startup. |
| SQL Server timestamp/decimal precision mismatch between Prisma and GORM | Incorrect `durationSeconds` or `currentCycleTime` values | Verify against golden fixtures from NestJS and use explicit UTC `DATETIME2` and `DECIMAL` GORM column mappings. |
| Goroutine leaks on PLC/OPC-UA/MQTT disconnect | Unbounded memory growth over long runs | Enforce `context.WithCancel` per worker and assert zero leaks in tests using `go.uber.org/goleak`. |
| Slow NestJS Socket.IO bridge blocking telemetry ingestion | Backpressure stalls MQTT/Modbus consumers | Decouple bridge via bounded Go channel with non-blocking drop/metric policy on overflow. |

### Rollback or Recovery

Because `backend/prisma/schema.prisma` remains untouched and all NestJS modules remain intact behind `EDGE_GO_ENABLED=true`, rollback is instantaneous:
1. Stop `edge-go`.
2. Set `EDGE_GO_ENABLED=false` (or unset) in NestJS and remove the proxy route override in `frontend/vite.config.ts`.
3. Restart NestJS; all 18 modules resume full ownership with zero database migration rollback needed.

---

## 4. Verification and Acceptance Criteria

| Check | Method | Acceptance Criteria |
| --- | --- | --- |
| Go Concurrency & Leak Safety | `cd edge-go && go test -race ./...` (with `goleak`) | Zero data races, zero leaked goroutines after daemon start/stop cycles. |
| Go Binary Build | `cd edge-go && go build ./cmd/edge` | Compiles cleanly with exit code 0. |
| Telemetry & Segment Parity | Replay golden fixtures (`virtual-edge-gateway.ts`, `modbus-plc-simulator.ts`) and inspect SQL Server rows | `machine_current_states`, `machine_event_logs`, and `machine_time_segments` match NestJS baseline for identical inputs. |
| NestJS Regression & Test Integrity | `pnpm --filter backend test` and `git diff --stat -- tests/` | All existing Vitest tests pass; zero existing test files modified. |
| Frontend Build & Live UI | `pnpm --filter frontend build` + manual UI check on `/ws/telemetry` | Frontend builds cleanly and displays live machine updates from `edge-go` via NestJS Socket.IO with zero console errors. |

---

## 5. Completion and Handoff

- [ ] All staged exit criteria and acceptance criteria are met.
- [ ] `ADR-001` and affected living documents under `.agent-knowledge/dynamic/docs/` are updated.
- [ ] Numbered task report under `.agent-knowledge/dynamic/reports/tasks/` is created per `TASKS-TEMPLATE.md`.

Next transition: Upon approval of Workflow 017, create branch `feature/go-edge-telemetry-migration` from `develop` and begin Stage 1.
