# 048 — Implement Go Integration & Standalone Cutover (Phase 7)

Date: 2026-12-01

## Checklist

- [x] Merged Phase 6 (`PR #6`) into `develop` and created `feature/go-integration-standalone-cutover`
- [x] Created Workflow `023-go-integration-standalone-cutover.md`
- [x] Ported `integration` (ERP work orders, PPSS inbound/capabilities/webhooks with HMAC-SHA256, PLM recipes, QMS QC release, service accounts) in `edge-go/internal/integration/service.go` + `integration_test.go`
- [x] Mounted `/api/v1/integration/*` in `edge-go/internal/handler/phase7_routes.go`
- [x] Updated `frontend/vite.config.ts` to route all `/api` and `/ws/telemetry` to `edge-go` when `EDGE_GO_ENABLED=true`, and added `dev:go-only` to `package.json`
- [x] Verified `go test -race -count=1 ./...`, `go build ./cmd/edge`, `pnpm --filter backend test`, and `pnpm --filter frontend build`

## Change Description

Completed the final backend domain migration (`integration`) into `edge-go/`, achieving 100% API coverage across all 18 MES domains and enabling standalone Go + React execution via `pnpm dev:go-only` without running NestJS.

## Modified Files

- `edge-go/internal/integration/service.go` — add
- `edge-go/internal/integration/integration_test.go` — add
- `edge-go/internal/handler/phase7_routes.go` — add
- `edge-go/internal/handler/routes.go` — edit
- `edge-go/cmd/edge/main.go` — edit
- `frontend/vite.config.ts` — edit (all `/api` routes to `edge-go` under `EDGE_GO_ENABLED=true`)
- `package.json` — edit (added `dev:go-only`)
- `.agent-knowledge/dynamic/workflows/023-go-integration-standalone-cutover.md` — add

## Review

- Result: All 18 backend modules are now ported to `edge-go/` and verified.
- Verification:
  - `cd edge-go && go test -race -count=1 ./...` — Passed (all 10 test packages).
  - `cd edge-go && go build ./cmd/edge` — Passed.
  - `pnpm --filter backend test` — Passed (`36/36` suites, `211/211` tests).
  - `pnpm --filter frontend build` — Passed.
  - `git diff --stat -- tests/` — Clean.
- Follow-up: Commit, push, and merge Phase 7 into `develop` upon user approval.

## UAT (User Acceptance Test) Verification

| # | Test | Result |
| --- | --- | --- |
| 1 | HMAC-SHA256 webhook payload signing | Pass (`integration_test.go` with `-race`) |
