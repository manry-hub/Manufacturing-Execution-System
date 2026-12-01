# Implementation Workflow 021: Go Auth, IAM, Audit & Master Data Migration (Phase 5)

**Status:** `COMPLETE`  
**Target Outcome:** Port `auth` (login, refresh, logout, client credentials, `/me`, `users`), `iam` (permissions, roles, scope tree, assignments, effective access, `check`), `audit` (paginated logs, stats, entities, actions), and `master-data` (`plants`, `areas`, `machines`, `products`, `molds`, `toolings`) into `edge-go/` with bcrypt/JWT parity and `EDGE_GO_ENABLED=true` proxy routing.  
**Owner:** Backend & Security Engineering  
**References:**

- [auth.controller.ts](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/backend/src/modules/auth/auth.controller.ts)
- [users.controller.ts](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/backend/src/modules/auth/users.controller.ts)
- [iam.controller.ts](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/backend/src/modules/iam/iam.controller.ts)
- [audit.controller.ts](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/backend/src/modules/audit/audit.controller.ts)
- [schema.prisma](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/backend/prisma/schema.prisma)

---

## 1. Objective and Scope

### Objective

Migrate identity, hierarchical scoped-RBAC, audit trail, and factory master-data read/write APIs from NestJS into `edge-go/` while preserving `schema.prisma` as the DDL owner and maintaining exact JWT/cookie/RBAC contracts.

### In Scope

- `edge-go/internal/model/auth_iam_models.go` — GORM models for `users`, `roles`, `permissions`, `role_permissions`, `scope_nodes`, `role_assignments`, `user_role_assignments`, `refresh_tokens`, `service_accounts`, `audit_logs`, `plants`, `toolings`.
- `edge-go/internal/audit/` — `AuditService` (`Log`, `GetPaginatedLogs`, `GetStats`, `GetDistinctEntityTypes`, `GetDistinctActions`).
- `edge-go/internal/auth/` — `AuthService` (`Login` with `golang.org/x/crypto/bcrypt`, `Refresh` with token rotation, `Logout`, `AuthenticateServiceAccount`, `GetProfile`) + `UsersService` (`/api/v1/users/*`).
- `edge-go/internal/iam/` — `IamService` (permissions, roles, scope tree, assignments, `Can` path-segment boundary check, `GetEffectiveAccess`, last-admin lockout protection) + `iam_test.go`.
- `edge-go/internal/masterdata/` — `Plants`, `Areas`, `Machines`, `Products`, `Molds`, `Toolings` handlers.
- Route registration in `edge-go/internal/handler/routes.go` and Vite proxy rules in `frontend/vite.config.ts`.

---

## 2. Verification and Acceptance Criteria

| Check | Method | Acceptance Criteria |
| --- | --- | --- |
| Auth & Scoped-RBAC Parity | `cd edge-go && go test -race -count=1 ./...` | Bcrypt/JWT login, refresh rotation, segment-boundary `Can()` (`/global/plant-01/` vs `/global/plant-010/`), and last-admin lockout pass |
| Build & Regression | `go build ./cmd/edge`, `pnpm --filter backend test`, `pnpm --filter frontend build` | All checks pass with `git diff --stat -- tests/` empty |
