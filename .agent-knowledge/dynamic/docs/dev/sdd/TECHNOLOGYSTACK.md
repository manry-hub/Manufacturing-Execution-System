# Technology Stack — Manufacturing Execution System (MES)

> **Status:** `IMPLEMENTED` — Canonical Technology Registry & Declared Versions  
> **Output:** `.agent-knowledge/dynamic/docs/dev/sdd/TECHNOLOGYSTACK.md`  
> **Purpose:** Canonical registry of technologies, declared versions, and system roles.

| Layer                         | Technology                | Version                     | Role                                                                                                |
| ----------------------------- | ------------------------- | --------------------------- | --------------------------------------------------------------------------------------------------- |
| **Monorepo & Workspace**      | pnpm Workspaces + Go Mod  | pnpm 12.6.0 / Go 1.25.0     | Frontend workspace management (`frontend/`) and Go backend module (`backend/`)                      |
| **Backend Runtime & Language**| Go                        | 1.25.0 (`go1.26.11` toolchain) | Concurrent goroutine-based backend runtime for IoT ingestion, execution, OEE, analytics, and API |
| **Backend Framework**         | Gin (`gin-gonic/gin`)     | v1.12.0                     | High-performance HTTP router, middleware pipeline, and REST API server (`:8080`)                    |
| **Database ORM & Migrations** | GORM + `go-mssqldb`       | gorm v1.31.2 / mssqldb v1.9.6 | Relational SQL Server access + SQL migration runner (`backend/cmd/migrate` & `backend/migrations/`) |
| **Database Engine**           | Microsoft SQL Server      | 2022                        | Enterprise relational database for master data, production transactions, and time-series event logs |
| **Frontend Framework**        | React                     | ^19.3.1                     | Single-Page Application (SPA) library for operator HMI and management dashboards                    |
| **Frontend Routing**          | React Router DOM          | ^7.18.5                     | Client-side declarative routing, browser history, route params (`/machines/:code`), and 404 fallback |
| **Frontend Build Tool**       | Vite                      | ^8.3.4                      | Development server proxying `/api` and `/ws/telemetry` to `backend` (`:8080`) + production bundling |
| **Real-Time Communication**   | Native WebSocket          | `gorilla/websocket` v1.5.3  | Room-scoped native WebSocket hub (`/ws/telemetry`) replacing Socket.IO                              |
| **Frontend Language**         | TypeScript                | ~6.0.3                      | Static type safety across React UI components, hooks, and API contracts                             |
| **Test Runner (Backend)**     | Go Test + `goleak`        | `go test -race` / v1.3.0    | Race-checked unit & concurrency verification with goroutine-leak detection                          |
| **Linter & Code Quality**     | Oxlint                    | ^1.89.0                     | Fast Rust-based static analysis for the `frontend/` workspace                                       |
| **Code Formatter**            | Prettier                  | ^3.4.2                      | Unified code style enforcement for frontend and repository documentation                            |
| **Process Concurrency**       | Concurrently              | ^9.0.0                      | Orchestrates parallel execution of `backend` and `frontend` dev servers under `pnpm dev`            |
| **Design System**             | Atlassian Design System   | Reference `DESIGN.md`       | Production tokens, accessible lozenges, surface colors, dialog blanket, and type scale floor        |
| **Barcode & QR Generation**   | bwip-js                   | ^4.11.4                     | High-performance barcode (Code 128, EAN-13, QR) generation for packaging labels and travelers       |
| **Industrial IoT (MQTT)**     | `paho.mqtt.golang`        | v1.5.2                      | Concurrent MQTT subscriber/publisher for plant edge brokers (`eclipse-mosquitto:2.0`)               |
| **Industrial IoT (Modbus)**   | `simonvetter/modbus`      | v1.6.4                      | Goroutine-per-machine poller and register writer for Ethernet Modbus TCP PLCs                       |
| **Industrial IoT (OPC UA)**   | `gopcua/opcua`            | v0.9.4                      | Industrial OPC-UA client daemon for Euromap 77 injection molding machines                           |
