# Implementation Workflow 023: Go Integration & Standalone Cutover (Phase 7)

**Status:** `COMPLETE`  
**Target Outcome:** Port the final NestJS module (`integration`: ERP, PPSS, PLM, QMS, webhooks, service accounts) into `edge-go/` and enable standalone Go + React execution (`pnpm dev:go-only`) without requiring NestJS at runtime.  
**Owner:** Backend & Integration Engineering  
**References:**

- [integration.controller.ts](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/backend/src/modules/integration/integration.controller.ts)
- [022-go-shopfloor-execution-migration.md](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/.agent-knowledge/dynamic/workflows/022-go-shopfloor-execution-migration.md)

---

## 1. Objective and Scope

### Objective

Complete 100% API parity for all 18 backend modules in `edge-go/` so the React 19 frontend can run exclusively against `edge-go` (`:8080`).

### In Scope

- `edge-go/internal/integration/service.go` & `integration_test.go` — `RecipeMaster`, `IntegrationWebhookConfig`, ERP work order ingestion/listing, PPSS inbound order sync/capabilities, PLM recipe sync, QMS QC release, HMAC-SHA256 webhook signing & dispatch, and `service-accounts` listing.
- `edge-go/internal/handler/phase7_routes.go` — Mount `/api/v1/integration/*`.
- `frontend/vite.config.ts` — Route all `/api` and `/ws/telemetry` traffic to `edge-go` when `EDGE_GO_ENABLED=true`.
- `package.json` — Add `dev:go-only` script (`edge-go` + `frontend` with zero NestJS runtime).

---

## 2. Verification and Acceptance Criteria

| Check | Method | Acceptance Criteria |
| --- | --- | --- |
| Integration & HMAC Webhook Tests | `cd edge-go && go test -race -count=1 ./...` | All 10 Go test packages pass |
| Build & Regression | `go build ./cmd/edge`, `pnpm --filter backend test`, `pnpm --filter frontend build` | All checks pass with `git diff --stat -- tests/` empty |
