# ADR-001: Strangler Fig Migration of Edge, Telemetry, and Simulator Domains to Go

**Status:** `ACCEPTED`  
**Date:** `2026-12-01`  
**Decision Owners:** Backend & Industrial IoT Engineering  
**Supersedes:** `None`  
**Superseded By:** `None`  

---

## Context

The MES backend (`backend/`) is currently a NestJS v12 TypeScript monolith with 18 domain modules backed by Microsoft SQL Server 2022 via Prisma v6 (`backend/prisma/schema.prisma`, 956 lines), Socket.IO (`socket.io` / `socket.io-client`), MQTT (`eclipse-mosquitto:2.0`), OPC-UA (`node-opcua-client`), and Modbus TCP.

Three modules—`iot-gateway`, `telemetry`, and `simulator`—are concurrency-bound industrial edge workloads (parallel PLC polling, MQTT/OPC-UA ingestion, virtual machine tick loops, and high-frequency telemetry projection). Rewriting all 18 NestJS modules at once carries high business-logic regression risk (IAM scoped-RBAC, ISO 22400-2 OEE, production execution, ERP integrations) and breaks `socket.io-client` compatibility in `frontend/`.

## Decision

Adopt a **Strangler Fig** migration starting with Phase 1: extract `iot-gateway`, `telemetry`, and `simulator` into a standalone Go 1.24 service (`edge-go/`) using:
1. **HTTP & Data Stack:** `gin-gonic/gin` + `gorm.io/gorm` + `gorm.io/driver/sqlserver` (`go-mssqldb`).
2. **Database DDL Ownership:** `backend/prisma/schema.prisma` remains the **sole source of truth for DDL and migrations**. `edge-go` must never execute `gorm.AutoMigrate()`.
3. **Socket.IO Transition Bridge:** `edge-go` forwards processed telemetry events over a bounded async channel to NestJS (`POST /api/v1/telemetry/internal/broadcast`), allowing `TelemetryGateway` (`/ws/telemetry`) to continue serving the unmodified React 19 frontend (`socket.io-client`).
4. **Single-Writer Cutover Guard:** NestJS gates its local `IotGatewayModule` and `SimulatorModule` background daemons behind `EDGE_GO_ENABLED=true` so both services never double-poll PLCs or double-consume Mosquitto topics.

## Considered Options

| Option | Summary | Decision |
| --- | --- | --- |
| Strangler Fig: Go Edge/Telemetry + NestJS Core | Extract `iot-gateway`, `telemetry`, `simulator` into `edge-go/`; bridge Socket.IO via NestJS; keep Prisma as DDL owner | **Selected** — isolates concurrency gains with minimal blast radius and instant rollback |
| Big-Bang Full Rewrite to Go | Rewrite all 18 NestJS modules and 956-line Prisma schema simultaneously | Rejected — high regression risk and prolonged feature freeze |
| Stay 100% NestJS | Keep all edge polling and simulation inside Node.js event loop | Rejected — inferior concurrency isolation and memory footprint for industrial edge workloads |

## Consequences

### Positive

- Goroutines and `context.Context` supervision provide deterministic concurrency and lower memory usage for Modbus TCP, OPC-UA, MQTT, and simulator loops.
- Zero changes required in `frontend/` (`socket.io-client`) or core NestJS business modules (`iam`, `production`, `oee`, `quality`).
- Instant rollback by stopping `edge-go` and unsetting `EDGE_GO_ENABLED`.

### Negative or Trade-offs

- Two backend runtimes (`backend/` Node.js + `edge-go/` Go) must be coordinated in local dev and Docker Compose.
- Telemetry tables (`machines`, `production_areas`, `machine_current_states`, `machine_event_logs`, `machine_time_segments`, `downtime_reasons`) are read/written by both services, requiring strict contract parity.

### Follow-up

- Execute Workflow `017-go-edge-telemetry-strangler-migration.md` across Stages 1–5.
- Update `.agent-knowledge/dynamic/docs/` living architecture documentation upon Stage 5 completion.

## References

- [017-go-edge-telemetry-strangler-migration.md](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/.agent-knowledge/dynamic/workflows/017-go-edge-telemetry-strangler-migration.md)
- [schema.prisma](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/backend/prisma/schema.prisma)
