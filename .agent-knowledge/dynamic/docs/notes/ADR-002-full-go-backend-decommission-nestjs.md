# ADR-002: Complete Migration to Go Backend and Decommission of NestJS

**Status:** `ACCEPTED`  
**Date:** `2026-12-01`  
**Decision Owners:** Backend & Platform Engineering  
**Supersedes:** [ADR-001](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/.agent-knowledge/dynamic/docs/notes/ADR-001-go-edge-telemetry-strangler-fig.md)  
**Superseded By:** `None`  

---

## Context

Following the incremental Strangler Fig migration across Phases 1–7, all 18 MES backend modules (`iot-gateway`, `telemetry`, `simulator`, `oee`, `analytics`, `andon`, `auth`, `iam`, `audit`, `master-data`, `production`, `quality`, `materials`, `packaging`, `maintenance`, `scheduling`, `traveler`, `integration`) and the native WebSocket hub (`/ws/telemetry`) were ported to `edge-go/` and verified.

## Decision

Decommission and remove `backend/` (NestJS + Prisma + Socket.IO) completely, making `edge-go/` the sole backend runtime, SQL Server migration runner (`edge-go/cmd/migrate` + `edge-go/migrations/`), and seeder (`edge-go/cmd/seed`).

## Considered Options

| Option | Summary | Decision |
| --- | --- | --- |
| Full Go Backend (`edge-go/`) | Remove `backend/`; manage SQL Server DDL via `edge-go/migrations/` and run `edge-go` + `frontend/` | **Selected** — eliminates dual-runtime maintenance and Node.js/Prisma footprint |
| Keep NestJS alongside `edge-go` | Retain `backend/` solely for Prisma DDL/seeds | Rejected — unnecessary dual-stack complexity once 18/18 modules are in Go |

## Consequences

### Positive

- Single compiled Go binary (`edge-go`) serves all REST, WebSocket, and industrial IoT workloads.
- `go test -race` + `goleak` verifies concurrency safety across all packages.

### Negative or Trade-offs

- Future schema changes must be authored as SQL scripts in `edge-go/migrations/`.

## References

- [024-go-final-decommission-nestjs.md](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/.agent-knowledge/dynamic/workflows/024-go-final-decommission-nestjs.md)
- [TECHNOLOGYSTACK.md](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/.agent-knowledge/dynamic/docs/dev/sdd/TECHNOLOGYSTACK.md)
