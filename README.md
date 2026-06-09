# AgentGuard

Open-source Runtime Authorization and AI Agent Enforcement Platform.

> **Disclaimer:** AgentGuard is a reference implementation of runtime AI agent enforcement. Run it locally with Docker in a few commands. The architecture follows industry patterns (OPA, Temporal, audit, observability). Production deployment would require a separate security and scaling hardening phase.

Policy-driven enforcement for AI agents: every request passes through an OPA-backed gateway, Temporal workflows for human approval, immutable audit logs, and observability out of the box.

---

## Get started (local)

**Full step-by-step guide:** **[docs/local-setup.md](docs/local-setup.md)** — prerequisites, startup, demo walkthrough, and troubleshooting.

### Quick start (3 commands)

**Windows (PowerShell)**

```powershell
Copy-Item .env.example .env
make -C docker up
make -C docker health
```

**Linux / macOS**

```bash
cp .env.example .env
make -C docker up
make -C docker health
```

Then open **http://localhost:3001** and sign in with `admin@acme.com` / `demopass` (org: `acme`).

| Service | URL | Credentials |
|---------|-----|-------------|
| **Frontend (main UI)** | http://localhost:3001 | Demo users — see [demo-data.md](docs/demo-data.md) |
| **Backend API** | http://localhost:8081 | — |
| **Grafana** | http://localhost:3002 | `admin` / `admin` |
| **Prometheus** | http://localhost:9090 | — |
| **Temporal UI** | http://localhost:8080 | — |

Demo password for all UI accounts: **`demopass`**

---

## Screenshots

### Architecture

![AgentGuard system architecture](docs/architecture.png)

### Dashboard

![AgentGuard dashboard](docs/screenshots/dashboard.png)

### Agent Playground

![Agent Playground](docs/screenshots/playground.png)

### Approval Queue

![Approval Queue](docs/screenshots/approvals.png)

### Policy Explorer

![Policy Explorer](docs/screenshots/policies.png)

### Audit Logs

![Audit Logs](docs/screenshots/audit.png)

### Credential Vault

![Credential Vault](docs/screenshots/vault.png)

### Grafana

![Grafana observability dashboard](docs/screenshots/grafana.png)

---

## Stack

| Directory | Description |
|-----------|-------------|
| **backend/** | Go API + enforcement gateway |
| **frontend/** | Next.js dashboard & Agent Playground |
| **policies/** | Rego authorization policies (OPA) |
| **opa/** | OPA server configuration |
| **temporal/** | Temporal dynamic config |
| **docker/** | Compose helpers, Postgres init, observability, Makefile |

---

## Documentation

### Setup & demo

| Document | Description |
|----------|-------------|
| **[local-setup.md](docs/local-setup.md)** | **Start here** — prerequisites, install, health checks, 10-min demo, troubleshooting |
| [demo-data.md](docs/demo-data.md) | Pre-seeded users, org `acme`, API login examples |
| [frontend.md](docs/frontend.md) | UI routes, Agent Playground, local dev |

### Architecture & platform

| Document | Description |
|----------|-------------|
| [architecture.md](docs/architecture.md) | System diagram, request path, startup order, network topology |
| [enforcement-gateway.md](docs/enforcement-gateway.md) | Trace → Authorize → Audit middleware |
| [observability.md](docs/observability.md) | Prometheus, Grafana, OpenTelemetry |

### Features

| Document | Description |
|----------|-------------|
| [authentication.md](docs/authentication.md) | JWT auth, signup, login, refresh, RBAC |
| [authorization-engine.md](docs/authorization-engine.md) | OPA policy evaluation (`POST /authorize`) |
| [agent-runtime.md](docs/agent-runtime.md) | AI agent entry point (`POST /agent/execute`) |
| [refund-workflow.md](docs/refund-workflow.md) | Temporal refund approval workflow |
| [credential-vault.md](docs/credential-vault.md) | Encrypted secrets, rotate, usage tracking |
| [audit-trail.md](docs/audit-trail.md) | Immutable audit log API & explorer |

---

## Services

| Service | Host port | Role |
|---------|-----------|------|
| Frontend | 3001 | Next.js UI |
| Backend | 8081 | Go gateway + API |
| Temporal UI | 8080 | Workflow dashboard |
| Prometheus | 9090 | Metrics |
| Grafana | 3002 | Dashboards |
| PostgreSQL | — (internal) | Primary datastore |
| OPA | — (internal) | Policy engine |
| Temporal | — (internal) | Workflow engine |
| OTel Collector | — (internal) | Trace ingestion |

Internal services communicate over the `agentguard` Docker network. See [architecture.md](docs/architecture.md) for startup order and health checks.

---

## Docker commands

Run from the repo root:

```bash
make -C docker help      # list targets
make -C docker up        # start stack
make -C docker health    # wait for healthy
make -C docker down      # stop containers
make -C docker logs      # tail logs
make -C docker clean     # stop + remove volumes (wipes DB)
```

Windows alternative: `.\docker\compose.ps1 up` / `health`

---

## What AgentGuard demonstrates

- **Enforcement gateway** — every API request authorized by OPA before reaching handlers
- **Agent runtime** — policy-gated tool execution with auto-approve vs human approval
- **Temporal workflows** — refund approval queue with persisted states
- **Audit trail** — immutable log of authorization and agent actions
- **Credential vault** — encrypted secrets with RBAC
- **Observability** — Prometheus metrics, Grafana dashboard, OpenTelemetry traces
