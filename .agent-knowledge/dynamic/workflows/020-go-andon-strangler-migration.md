# Implementation Workflow 020: Go Andon Execution Migration (Phase 4)

**Status:** `COMPLETE`  
**Target Outcome:** Port the `andon` shop-floor execution module (ticket CRUD, acknowledge/resolve state machine, automated fault ticket hook on `FAULT_STARTED`, Pareto & MTTR analytics, and native WebSocket `andon:*` broadcasts) into `edge-go/`.  
**Owner:** Backend & Shop-Floor Engineering  
**References:**

- [andon.controller.ts](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/backend/src/modules/andon/andon.controller.ts)
- [andon.service.ts](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/backend/src/modules/andon/services/andon.service.ts)
- [andon.service.spec.ts](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/backend/src/modules/andon/services/andon.service.spec.ts)
- [019-go-native-websocket-cutover.md](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/.agent-knowledge/dynamic/workflows/019-go-native-websocket-cutover.md)

---

## 1. Objective and Scope

### Objective

Move `andon` into `edge-go/` so automated fault ticket creation happens directly in the Go telemetry pipeline (no NestJS round-trip) and Andon board updates stream natively over `/ws/telemetry`.

### In Scope

- `edge-go/internal/andon/` — Ticket CRUD (`findAll`, `findOne`, `createTicket`, `acknowledgeTicket`, `resolveTicket`), automated fault ticket creation (`HandleAutomatedFault`), Pareto & MTTR analytics, and unit tests (`andon_test.go`).
- Direct hook in `edge-go/internal/telemetry/service.go` calling `FaultHandler` on `FAULT_STARTED` events.
- Mount `/api/v1/andon/*` in `edge-go/internal/handler/routes.go` and `/api/v1/andon` proxy in `frontend/vite.config.ts` under `EDGE_GO_ENABLED=true`.

---

## 2. Verification and Acceptance Criteria

| Check | Method | Acceptance Criteria |
| --- | --- | --- |
| Andon State Machine & Automated Fault | `cd edge-go && go test -race -count=1 ./...` | `OPEN -> ACKNOWLEDGED -> RESOLVED` transitions, duplicate open-ticket guard, Pareto & MTTR pass |
| Build & Regression | `go build ./cmd/edge`, `pnpm --filter backend test`, `pnpm --filter frontend build` | All checks pass with `git diff --stat -- tests/` empty |
