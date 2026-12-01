# Implementation Workflow 018: Go OEE & Analytics Strangler Fig Migration (Phase 2)

**Status:** `COMPLETE`  
**Target Outcome:** Port ISO 22400-2 OEE calculation & aggregation (`oee`) and SPC/FMEA/Cycle-Time analytics (`analytics`) into `edge-go/`, preserving exact NestJS REST contracts (`/api/v1/oee/*`, `/api/v1/analytics/*`), golden math parity, and Vite/proxy routing under `EDGE_GO_ENABLED=true`.  
**Owner:** Backend & Industrial Analytics Engineering  
**References:**

- [oee-calculator.ts](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/backend/src/modules/oee/oee-calculator.ts)
- [oee.service.ts](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/backend/src/modules/oee/oee.service.ts)
- [oee.controller.ts](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/backend/src/modules/oee/oee.controller.ts)
- [analytics.controller.ts](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/backend/src/modules/analytics/analytics.controller.ts)
- [spc-calculator.service.ts](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/backend/src/modules/analytics/services/spc-calculator.service.ts)
- [fmea-analytics.service.ts](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/backend/src/modules/analytics/services/fmea-analytics.service.ts)
- [017-go-edge-telemetry-strangler-migration.md](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/.agent-knowledge/dynamic/workflows/017-go-edge-telemetry-strangler-migration.md)

---

## 1. Objective and Scope

### Objective

Move heavy numerical computation and time-series aggregation (`oee` and `analytics`) from NestJS into `edge-go/` using Go goroutines for parallel multi-machine/area aggregation while maintaining exact ISO 22400-2, SEMI E10, and SPC Nelson-rule parity.

### In Scope

- `edge-go/internal/oee/` — `OeeCalculator` (ISO 22400-2 single & weighted aggregation, multi-cavity performance parity, Non-Scheduled Time exclusion from PPT) + `OeeService` (`GET /api/v1/oee/runs/:runId`, `/machines/:identifier`, `/plant`, `/executive`).
- `edge-go/internal/analytics/` — `SpcCalculator` (X-bar / R control limits, Cp/Cpk, Nelson Rules 1–4) + `FmeaAnalytics` (`GET /api/v1/analytics/spc`, `/fmea`, `/cycle-time-distribution`).
- Additional read/write GORM models in `edge-go/internal/model/oee_analytics_models.go` (`production_runs`, `production_orders`, `products`, `molds`, `mold_product_compatibilities`, `oee_results`, `factory_calendar_days`, `shift_definitions`, `machine_operating_schedules`, `quality_checks`, `andon_tickets`).
- Vite proxy routing for `/api/v1/oee` and `/api/v1/analytics` when `EDGE_GO_ENABLED=true`.
- Golden-fixture unit & concurrency tests (`go test -race ./...`) matching `oee-calculator.spec.ts`, `spc-calculator.service.spec.ts`, and `fmea-analytics.service.spec.ts`.

### Out of Scope

- Modifying `backend/prisma/schema.prisma` or running `gorm.AutoMigrate()`.
- Modifying existing NestJS test files under `backend/`.

### Assumptions and Open Questions

- `edge-go` continues to share SQL Server 2022 (`DATABASE_URL`) and `JWT_SECRET` with NestJS.

---

## 2. Staged Execution Plan

### Stage 1: Raw Contract Inspection & GORM Models

**Objective:** Map the OEE and Analytics SQL Server tables and capture golden math fixtures.

1. Inspect `oee-calculator.ts`, `oee.service.ts`, `spc-calculator.service.ts`, `fmea-analytics.service.ts`, and `schema.prisma`.
2. Add GORM models in `edge-go/internal/model/oee_analytics_models.go` without `AutoMigrate`.

**Exit Criteria:**

- [x] `oee-calculator.ts` & `spc-calculator.service.ts` contracts captured.
- [ ] `oee_analytics_models.go` compiles cleanly.

### Stage 2: Port OEE & Analytics Engines to Go

**Objective:** Implement ISO 22400-2 OEE, SPC, and FMEA/Cycle-Time engines with golden-fixture tests.

1. Implement `edge-go/internal/oee/calculator.go` and `calculator_test.go` (matching all 4 `oee-calculator.spec.ts` assertions).
2. Implement `edge-go/internal/oee/service.go` (`CalculateRunOee`, `CalculateMachineOee`, `CalculatePlantOee`, `GetExecutiveAnalytics`).
3. Implement `edge-go/internal/analytics/spc.go`, `fmea.go`, and `analytics_test.go`.

**Exit Criteria:**

- [ ] `go test -race ./internal/oee/... ./internal/analytics/...` passes 100%.

### Stage 3: HTTP Routes, Proxy Wiring & Verification

**Objective:** Expose `/api/v1/oee/*` and `/api/v1/analytics/*` in `edge-go`, wire Vite proxy, and verify full suite.

1. Register `/api/v1/oee/*` and `/api/v1/analytics/*` (JWT-protected) in `edge-go/internal/handler/routes.go`.
2. Add `/api/v1/oee` and `/api/v1/analytics` proxy rules in `frontend/vite.config.ts` under `EDGE_GO_ENABLED=true`.
3. Run `go test -race -count=1 ./...`, `go build ./cmd/edge`, `pnpm --filter backend test`, and `pnpm --filter frontend build`.

**Exit Criteria:**

- [ ] All Go, NestJS, and Frontend checks pass.

---

## 3. Dependencies, Risks, and Rollback

### Dependencies

- Phase 1 `edge-go/` foundation on `feature/go-edge-telemetry-migration`.

### Risks and Mitigations

| Risk | Impact | Mitigation |
| --- | --- | --- |
| Multi-cavity or PPT calendar-time mismatch in OEE | Wrong Availability or Performance % | Port exact `OeeCalculator` & `OeeService` formulas and verify against `oee-calculator.spec.ts` golden cases |
| SPC control limit / Cp / Cpk rounding drift | Chart & Nelson rule mismatch | Port exact `SPC_FACTORS` & `PARAMETER_SPECS` tables and verify against `spc-calculator.service.spec.ts` |

### Rollback or Recovery

Remove `/api/v1/oee` and `/api/v1/analytics` from the `EDGE_GO_ENABLED=true` proxy block in `frontend/vite.config.ts`; NestJS continues serving both modules identically.

---

## 4. Verification and Acceptance Criteria

| Check | Method | Acceptance Criteria |
| --- | --- | --- |
| OEE & SPC Math Parity | `cd edge-go && go test -race -count=1 ./...` | Golden cases match `oee-calculator.spec.ts` & `spc-calculator.service.spec.ts` |
| Binary Build | `cd edge-go && go build ./cmd/edge` | Exit code 0 |
| Regression & Test Integrity | `pnpm --filter backend test` & `pnpm --filter frontend build` | All 36 NestJS suites pass; frontend builds cleanly |

---

## 5. Completion and Handoff

- [ ] All staged exit criteria and acceptance criteria are met.
- [ ] Numbered task report created under `.agent-knowledge/dynamic/reports/tasks/`.

Next transition: Upon completion, proceed to Phase 3 (remaining core modules or native WebSocket cutover).
