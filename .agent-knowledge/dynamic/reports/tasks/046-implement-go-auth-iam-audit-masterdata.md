# 046 — Implement Go Auth, IAM, Audit & Master Data Migration (Phase 5)

Date: 2026-12-01

## Checklist

- [x] Created `feature/go-auth-iam-masterdata-migration` branch and Workflow `021-go-auth-iam-masterdata-migration.md`
- [x] Added GORM models in `edge-go/internal/model/auth_iam_models.go` (`users`, `roles`, `permissions`, `role_permissions`, `scope_nodes`, `role_assignments`, `user_role_assignments`, `refresh_tokens`, `service_accounts`, `audit_logs`, `plants`, `toolings`)
- [x] Ported `AuditService`, `AuthService` (bcrypt + HS256 JWT + refresh rotation + service accounts + `/users/*`), `IamService` (scoped-RBAC `Can()`, segment-boundary safety, last-admin lockout), and `MasterDataService` (`plants`, `areas`, `machines`, `products`, `molds`, `toolings`)
- [x] Mounted all Phase 5 routes in `edge-go/internal/handler/routes.go` and proxy paths in `frontend/vite.config.ts`
- [x] Verified `go test -race -count=1 ./...`, `go build ./cmd/edge`, `pnpm --filter backend test`, and `pnpm --filter frontend build`

## Change Description

Implemented Phase 5 of the Strangler Fig migration, moving `auth`, `users`, `iam`, `audit`, and `master-data` into `edge-go/` with bcrypt/JWT parity, strict hierarchical scope-path segment boundary checks, and audit trail recording.

## Modified Files

- `edge-go/internal/model/auth_iam_models.go` — add
- `edge-go/internal/audit/service.go` — add
- `edge-go/internal/auth/service.go` — add
- `edge-go/internal/iam/service.go` — add
- `edge-go/internal/iam/iam_test.go` — add
- `edge-go/internal/masterdata/service.go` — add
- `edge-go/internal/handler/routes.go` — edit (mounted `/auth/*`, `/users/*`, `/iam/*`, `/audit/*`, `/plants/*`, `/areas/*`, `/machines/*`, `/products/*`, `/molds/*`, `/toolings/*`)
- `edge-go/cmd/edge/main.go` — edit (wired `Audit`, `Auth`, `IAM`, `MasterData` services)
- `frontend/vite.config.ts` — edit (added Phase 5 proxy paths under `EDGE_GO_ENABLED=true`)
- `.agent-knowledge/dynamic/workflows/021-go-auth-iam-masterdata-migration.md` — add

## Review

- Result: Phase 5 Auth, IAM, Audit, and Master Data migration implemented and verified.
- Verification:
  - `cd edge-go && go test -race -count=1 ./...` — Passed (all 8 test packages).
  - `cd edge-go && go build ./cmd/edge` — Passed.
  - `pnpm --filter backend test` — Passed (`36/36` suites, `211/211` tests).
  - `pnpm --filter frontend build` — Passed.
  - `git diff --stat -- tests/` — Clean.
- Follow-up: Commit, push, and PR `feature/go-auth-iam-masterdata-migration` to `develop` upon user approval.

## UAT (User Acceptance Test) Verification

| # | Test | Result |
| --- | --- | --- |
| 1 | Scoped-RBAC segment boundary (`/global/plant-01/` vs `/global/plant-010/`), union of roles, and inactive node denial | Pass (`iam_test.go` with `-race`) |
