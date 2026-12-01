# 045 — Implement Go Andon Execution Migration (Phase 4)

Date: 2026-12-01

## Checklist

- [x] Created `feature/go-andon-migration` branch and Workflow `020-go-andon-strangler-migration.md`
- [x] Aligned `AndonTicket` GORM model (`oee_analytics_models.go`) and `FmeaService` (`fmea.go`) with exact `schema.prisma` columns (`ticket_number`, `report_time`, `response_time`, `resolution_time`, `confirmed_root_cause`, `corrective_action`)
- [x] Implemented `edge-go/internal/andon/service.go` (CRUD, `OPEN -> ACKNOWLEDGED -> RESOLVED` transitions, automated fault hook `OnFaultEvent`, Pareto & MTTR analytics, native WS broadcasts) and `andon_test.go`
- [x] Wired `telemetry.FaultHandler` -> `andonSvc.OnFaultEvent` in `telemetry/service.go` and `cmd/edge/main.go`
- [x] Mounted `/api/v1/andon/*` in `routes.go` and `/api/v1/andon` proxy in `frontend/vite.config.ts`
- [x] Verified `go test -race -count=1 ./...`, `go build ./cmd/edge`, `pnpm --filter backend test`, and `pnpm --filter frontend build`

## Change Description

Ported the `andon` shop-floor execution module into `edge-go/` and connected it directly to Go's `TelemetryIngestionService` fault pipeline so `FAULT_STARTED` events automatically open deduplicated `MAINTENANCE` Andon tickets and broadcast updates over the native WebSocket hub (`/ws/telemetry`).

## Modified Files

- `edge-go/internal/andon/service.go` — add
- `edge-go/internal/andon/andon_test.go` — add
- `edge-go/internal/model/oee_analytics_models.go` — edit (aligned `AndonTicket` columns with `schema.prisma`)
- `edge-go/internal/analytics/fmea.go` — edit (aligned `AndonTicket` field references)
- `edge-go/internal/analytics/analytics_test.go` — edit (updated `AndonTicket` test fixture)
- `edge-go/internal/telemetry/service.go` — edit (added `FaultHandler` hook)
- `edge-go/internal/handler/routes.go` — edit (mounted `/api/v1/andon/*`)
- `edge-go/cmd/edge/main.go` — edit (wired `andon.Service`)
- `frontend/vite.config.ts` — edit (added `/api/v1/andon` proxy under `EDGE_GO_ENABLED=true`)
- `.agent-knowledge/dynamic/workflows/020-go-andon-strangler-migration.md` — add

## Review

- Result: Phase 4 Andon migration implemented and verified.
- Verification:
  - `cd edge-go && go test -race -count=1 ./...` — Passed (all 7 packages: `analytics`, `andon`, `iot`, `oee`, `simulator`, `telemetry`, `ws`).
  - `cd edge-go && go build ./cmd/edge` — Passed.
  - `pnpm --filter backend test` — Passed (`36/36` suites, `211/211` tests).
  - `pnpm --filter frontend build` — Passed.
  - `git diff --stat -- tests/` — Clean.
- Follow-up: Commit and push `feature/go-andon-migration` upon user approval.

## UAT (User Acceptance Test) Verification

| # | Test | Result |
| --- | --- | --- |
| 1 | Automated fault deduplication, `OPEN -> ACKNOWLEDGED -> RESOLVED` lifecycle, Pareto & MTTR | Pass (`andon_test.go` with `-race`) |
