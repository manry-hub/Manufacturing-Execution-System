# Implementation Workflow 024: Final Decommission of NestJS Backend (Phase 8)

**Status:** `COMPLETE`  
**Target Outcome:** Remove `backend/` (NestJS + Prisma) completely, preserve SQL Server DDL migrations in `edge-go/migrations/`, add Go `cmd/migrate` and `cmd/seed` CLIs, and make `edge-go` the sole default backend in `package.json`, `frontend/vite.config.ts`, and `docker-compose.yml`.  
**Owner:** Backend & Platform Engineering  
**References:**

- [023-go-integration-standalone-cutover.md](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/.agent-knowledge/dynamic/workflows/023-go-integration-standalone-cutover.md)

---

## 1. Objective and Scope

### Objective

Complete the full Technology Stack Migration from NestJS to Go so `edge-go/` is the sole backend runtime, migration runner, and seeder in the repository.

### In Scope

- Copy SQL Server migrations from `backend/prisma/migrations/` to `edge-go/migrations/`.
- Add `edge-go/internal/migrate/migrate.go`, `edge-go/cmd/migrate/main.go`, and `edge-go/cmd/seed/main.go`.
- Remove `backend/` directory and update `pnpm-workspace.yaml`, `package.json`, `frontend/vite.config.ts`, `docker-compose.yml`, and `.env.example`.

---

## 2. Verification and Acceptance Criteria

| Check | Method | Acceptance Criteria |
| --- | --- | --- |
| Go Tests & All 3 Binaries | `cd edge-go && go test -race -count=1 ./... && go build ./cmd/edge && go build ./cmd/migrate && go build ./cmd/seed` | All tests and builds pass |
| Frontend Build | `pnpm --filter frontend build` | Builds cleanly with default Go proxy |
| Docker Compose | `docker compose config --quiet` | Valid configuration with `edge-go` active by default |
