# 049 — Final Decommission of NestJS Backend (Phase 8)

Date: 2026-12-01

## Checklist

- [x] Created `feature/go-decommission-nestjs` branch and Workflow `024-go-final-decommission-nestjs.md`
- [x] Preserved all 3 SQL Server DDL migrations in `edge-go/migrations/`
- [x] Implemented Go SQL Server migration runner (`edge-go/internal/migrate/migrate.go`, `cmd/migrate`) and Go seeder (`cmd/seed`)
- [x] Removed `backend/` (NestJS + Prisma) completely
- [x] Updated `pnpm-workspace.yaml`, `package.json`, `frontend/vite.config.ts`, `docker-compose.yml`, and `.env.example` so `edge-go` is the sole default backend
- [x] Verified `go test -race -count=1 ./...`, all 3 Go CLI builds (`cmd/edge`, `cmd/migrate`, `cmd/seed`), and `docker compose config --quiet`

## Change Description

Completed the full Technology Stack Migration from NestJS to Go by removing `backend/`, preserving SQL Server DDL migrations in `edge-go/migrations/` with Go `cmd/migrate` and `cmd/seed` CLIs, and configuring `edge-go` as the sole default backend across `package.json`, `frontend/vite.config.ts`, and `docker-compose.yml`.

## Modified Files

- `backend/` — delete (NestJS & Prisma removed)
- `edge-go/migrations/001_init_foundation.sql`, `002_add_rbac_auth_security.sql`, `003_add_calendar_shift_schedules.sql` — add
- `edge-go/internal/migrate/migrate.go` — add
- `edge-go/cmd/migrate/main.go` — add
- `edge-go/cmd/seed/main.go` — add
- `pnpm-workspace.yaml` — edit
- `package.json` — edit
- `frontend/vite.config.ts` — edit
- `docker-compose.yml` — edit
- `.env.example` — edit
- `.agent-knowledge/dynamic/workflows/024-go-final-decommission-nestjs.md` — add

## Review

- Result: NestJS decommissioned; Go (`edge-go/`) is now the sole backend.
- Verification:
  - `cd edge-go && go test -race -count=1 ./...` — Passed (all 10 packages).
  - `go build ./cmd/edge && go build ./cmd/migrate && go build ./cmd/seed` — Passed.
  - `docker compose config --quiet` — Passed (`compose config valid`).
- Follow-up: Commit, push, and merge `feature/go-decommission-nestjs` into `develop` upon user approval.

## UAT (User Acceptance Test) Verification

| # | Test | Result |
| --- | --- | --- |
| 1 | Go test suite, 3 CLI binaries, and Docker Compose validation without `backend/` | Pass |
