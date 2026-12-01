# Implementation Workflow 022: Go Shop-Floor Execution Migration (Phase 6)

**Status:** `COMPLETE`  
**Target Outcome:** Port the 7 core shop-floor execution modules (`production`, `quality`, `materials`, `packaging`, `maintenance`, `scheduling`, `traveler`) into `edge-go/` with GORM SQL Server mappings, native WebSocket broadcasts, and `EDGE_GO_ENABLED=true` proxy routing.  
**Owner:** Backend & Shop-Floor Engineering  
**References:**

- [production.controller.ts](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/backend/src/modules/production/production.controller.ts)
- [quality.controller.ts](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/backend/src/modules/quality/quality.controller.ts)
- [materials.controller.ts](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/backend/src/modules/materials/materials.controller.ts)
- [packaging.controller.ts](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/backend/src/modules/packaging/packaging.controller.ts)
- [maintenance.controller.ts](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/backend/src/modules/maintenance/maintenance.controller.ts)
- [scheduling.controller.ts](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/backend/src/modules/scheduling/scheduling.controller.ts)
- [traveler.controller.ts](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/backend/src/modules/traveler/traveler.controller.ts)

---

## 1. Objective and Scope

### Objective

Complete the Go migration of all shop-floor execution, traceability, quality gating, packaging/ZPL, maintenance, scheduling, and digital traveler APIs under `/api/v1/*`.

### In Scope

- `edge-go/internal/model/execution_models.go` — GORM models for orders, runs, steps, serialized units, quality plans/checks/hydraulic tests, materials/lots/consumptions, packaging units, maintenance work orders, mold changeover rules, and traveler records.
- `edge-go/internal/execution/` — Modular domain services (`ProductionService`, `QualityService`, `MaterialsService`, `PackagingService`, `MaintenanceService`, `SchedulingService`, `TravelerService`) + unit tests (`execution_test.go`).
- Route registration in `edge-go/internal/handler/routes.go` and Vite proxy rules in `frontend/vite.config.ts`.

---

## 2. Verification and Acceptance Criteria

| Check | Method | Acceptance Criteria |
| --- | --- | --- |
| Go Unit & Race Tests | `cd edge-go && go test -race -count=1 ./...` | All packages including `internal/execution` pass |
| Build & Regression | `go build ./cmd/edge`, `pnpm --filter backend test`, `pnpm --filter frontend build` | All checks pass with `git diff --stat -- tests/` empty |
