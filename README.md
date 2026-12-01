# Manufacturing Execution System (MES) — Injection Molding Plant

Unified Manufacturing Execution System (MES) platform built for discrete injection molding manufacturing. Designed according to the **Hybrid ISA-95 Work Center Architecture**, seamlessly interconnecting multi-machine telemetry (MQTT / OPC-UA / Modbus TCP), production orders, real-time ISO 22400-2 OEE, Digital Andon dispatch, SPC/FMEA analytics, material lot genealogy, quality gates, mold preventive maintenance, and visual drag-and-drop Gantt scheduling.

---

## 🛠️ Technology Stack

| Layer | Technologies |
|---|---|
| **Monorepo** | [pnpm workspaces](https://pnpm.io/), Node.js $\ge 20$, [Oxlint](https://oxc.rs/) (frontend) |
| **Backend** | [Go 1.25](https://go.dev/) (`backend/`), [Gin](https://gin-gonic.com/), [Gorilla WebSocket](https://github.com/gorilla/websocket), [Paho MQTT](https://github.com/eclipse/paho.mqtt.golang), [gopcua](https://github.com/gopcua/opcua), [simonvetter/modbus](https://github.com/simonvetter/modbus) |
| **Database & Migrations** | [Microsoft SQL Server 2022](https://www.microsoft.com/sql-server/) (Docker), [GORM](https://gorm.io/) (`gorm.io/driver/sqlserver`), SQL migrations (`backend/migrations/` + `cmd/migrate`) |
| **Message Broker** | [Eclipse Mosquitto 2.0](https://mosquitto.org/) (MQTT over TCP `:1883`, WebSockets `:9001`) |
| **Frontend** | [React 19](https://react.dev/), [Vite 8](https://vitejs.dev/), [Tailwind CSS 4](https://tailwindcss.com/), [Lucide React](https://lucide.dev/) |
| **Design System** | [Atlassian Design System](https://atlassian.design/) tokens (Neutral `#292A2E`, Brand `#1868DB`, WCAG AA) |
| **Testing** | `go test -race -count=1 ./...` (Go unit/integration suites with `testify` & `goleak`) |

---

## 📋 Prerequisites

Before starting, ensure you have the following installed on your workstation:

- **Go**: `1.25.x` or later (`go version`)
- **Node.js**: `v20.x` or later (`node -v`)
- **pnpm**: `v9.x` or later (`pnpm -v`, project specifies `pnpm@12.6.0`)
- **Docker & Docker Compose**: For running the local Microsoft SQL Server 2022 and Eclipse Mosquitto containers (`docker compose version`)

---

## 🚀 Local Development Setup

Follow these step-by-step instructions to get the entire MES running locally:

### 1. Clone & Install Dependencies

```bash
# Clone the repository
git clone https://github.com/manry-hub/Manufacturing-Execution-System.git
cd Manufacturing-Execution-System

# Install workspace JS dependencies
pnpm install

# Download Go module dependencies
cd backend && go mod download && cd ..
```

### 2. Configure Environment Variables

Copy the example environment configuration into `.env`:

```bash
cp .env.example .env
```

Review `.env` settings (default configuration works out-of-the-box for local Docker development):

```env
# Database Settings (MS SQL Server)
MSSQL_SA_PASSWORD=YourStrong!Password2026
MSSQL_PORT=1433
MSSQL_DB=MES_DB
DATABASE_URL="sqlserver://localhost:1433;database=MES_DB;user=sa;password=YourStrong!Password2026;trustServerCertificate=true;encrypt=true"

# Go Backend & JWT
EDGE_GO_PORT=8080
EDGE_GO_URL=http://localhost:8080
JWT_SECRET=mes_dev_super_secret_jwt_key_at_least_32_characters_long
JWT_EXPIRATION=8h

# Industrial IoT Gateway (MQTT Broker / Euromap 77)
MQTT_ENABLED=true
MQTT_BROKER_URL=mqtt://localhost:1883
MQTT_PORT=1883

# Frontend Port
VITE_PORT=5173
```

### 3. Start Infrastructure Containers (MS SQL Server 2022 & Mosquitto)

Start the local database and MQTT broker containers via Docker Compose:

```bash
docker compose up -d mssql mosquitto
```

Verify the containers are healthy:

```bash
docker ps --filter name=mes-
```

*(Alternatively, run `docker compose up -d` to also build and start the containerized `mes-backend` service.)*

### 4. Run SQL Migrations & Seed Initial Master Data

Apply the SQL Server migrations in `backend/migrations/` and populate initial master data (plants, areas, 10 injection machines, molds, products, changeover matrix, backlog orders, RBAC roles/permissions, and demo users):

```bash
# Apply SQL Server migrations
pnpm db:migrate

# Populate seed data
pnpm db:seed
```

### 5. Launch the Development Servers

You can start both the Go backend and Vite frontend concurrently using the root script:

```bash
# Run both Go Backend (:8080) and Frontend (:5173) concurrently
pnpm dev
```

Alternatively, run them in separate terminal tabs:

```bash
# Terminal 1: Go Backend API, IoT Gateway & Simulator Engine
pnpm dev:be

# Terminal 2: Vite Frontend Application
pnpm dev:fe
```

---

## 🌐 Endpoints & Ports

| Service | URL / Port | Description |
|---|---|---|
| **Frontend Web HMI** | [http://localhost:5173](http://localhost:5173) | Interactive shop floor dashboard & Gantt board (proxies `/api` and `/ws` to `:8080`) |
| **Go Backend REST API** | [http://localhost:8080/api/v1](http://localhost:8080/api/v1) | Gin RESTful API endpoints & `/health` check |
| **WebSocket Telemetry** | `ws://localhost:8080/ws/telemetry` | Native WebSocket real-time machine event stream |
| **MS SQL Server** | `localhost:1433` | Relational database (`sa` user) |
| **Mosquitto MQTT** | `mqtt://localhost:1883` | Industrial IoT MQTT broker (`ws://localhost:9001` for MQTT over WS) |

---

## 👥 Default Roles & Test Credentials

The system comes pre-seeded with canonical manufacturing roles. You can test role-based views using the login screen or role switcher:

| Role | Username | Password | Scope / Permissions |
|---|---|---|---|
| **Supervisor** | `supervisor` | `Password123!` | Full shop floor oversight, order dispatch, Andon triage |
| **Operator** | `operator` | `Password123!` | Machine workstation view, scrap logging, manual Andon trigger |
| **Technician** | `technician` | `Password123!` | Maintenance work orders, mold PM reset, fault diagnostics |
| **Planner** | `planner` | `Password123!` | Production orders, Gantt drag-and-drop scheduling, mold matrix |
| **Quality** | `quality` | `Password123!` | First-piece approval checks, inspection plans, quarantine |
| **Admin** | `admin` | `Password123!` | Full administrative access, IAM/RBAC, audit logs, system configuration |

---

## 🧰 Development Commands

| Command | Description |
|---|---|
| `pnpm dev` | Starts Go backend (`:8080`) and Vite frontend (`:5173`) concurrently |
| `pnpm dev:be` | Starts only the Go backend (`go run ./cmd/edge`) |
| `pnpm dev:fe` | Starts only the Vite frontend dev server |
| `pnpm db:migrate` | Runs SQL Server migrations (`go run ./cmd/migrate`) |
| `pnpm db:seed` | Seeds initial master data and demo users (`go run ./cmd/seed`) |
| `pnpm lint` | Runs Oxlint across frontend TypeScript/TSX files |
| `pnpm test` | Executes all Go tests with race detector (`go test -race -count=1 ./...`) |
| `pnpm build` | Builds Go binary (`backend/bin/edge`) and frontend Vite bundle |
| `pnpm format` | Formats frontend codebase using Prettier |

---

## 📁 Repository Structure

```text
├── backend/
│   ├── cmd/
│   │   ├── edge/               # Main Go HTTP/WebSocket API & IoT/Simulator entrypoint
│   │   ├── migrate/            # SQL Server migration runner CLI
│   │   └── seed/               # Deterministic database seeder CLI
│   ├── internal/
│   │   ├── analytics/          # SPC, FMEA, cycle-time distribution analytics
│   │   ├── andon/              # Digital Andon ticketing, MTTR & Pareto analytics
│   │   ├── audit/              # Audit log trail & query endpoints
│   │   ├── auth/               # JWT authentication & user accounts
│   │   ├── config/             # Environment configuration loader
│   │   ├── execution/          # Production orders, scheduling, quality, maintenance, materials, packaging
│   │   ├── handler/            # Gin HTTP & WebSocket route registration
│   │   ├── iam/                # Hierarchical RBAC, scope nodes & permission checks
│   │   ├── integration/        # ERP/WMS integration adapters & sync logs
│   │   ├── iot/                # MQTT, OPC-UA, Modbus TCP & Euromap 77 gateway
│   │   ├── masterdata/         # Plants, areas, machines, molds, products, shift calendars
│   │   ├── middleware/         # Auth, RBAC, CORS & request middleware
│   │   ├── migrate/            # SQL migration runner package
│   │   ├── model/              # GORM domain models
│   │   ├── oee/                # ISO 22400-2 OEE calculation engine
│   │   ├── simulator/          # 10 virtual injection molding machines simulator
│   │   ├── telemetry/          # Telemetry ingestion & persistence pipeline
│   │   └── ws/                 # Native Gorilla WebSocket hub
│   ├── migrations/             # Ordered MS SQL Server DDL scripts (001–003)
│   ├── Dockerfile              # Multi-stage Go container image
│   └── go.mod                  # Go module definition (mes/backend, Go 1.25)
├── frontend/
│   ├── src/
│   │   ├── components/         # Feature UI modules (admin, analytics, andon, iam, integration,
│   │   │                       # layout, machines, maintenance, materials, oee, packaging,
│   │   │                       # production, quality, scheduling, traveler, common)
│   │   ├── hooks/              # Native WebSocket telemetry & React hooks
│   │   ├── pages/              # Route-level views
│   │   ├── services/           # Typed REST API client
│   │   └── types/              # Domain TypeScript interfaces
├── .agent-knowledge/           # Dynamic workflows, task reports, architecture docs
├── docker-compose.yml          # MS SQL Server 2022, Mosquitto MQTT & Go Backend services
└── package.json                # Monorepo scripts & workspaces
```

---

## 🧪 Verifying the Setup

To verify that your local environment is completely healthy:

```bash
# 1. Run Go backend test suite with race detector
pnpm test

# 2. Run frontend linter
pnpm lint

# 3. Test full production build (Go binary + Vite client)
pnpm build
```

---

## 📄 License

Internal project / Proprietary. All rights reserved.
