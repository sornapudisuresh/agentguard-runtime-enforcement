# Local Setup Guide

> **Disclaimer:** AgentGuard is a reference implementation of runtime AI agent enforcement. Run it locally with Docker in a few commands. The architecture follows industry patterns (OPA, Temporal, audit, observability). Production deployment would require a separate security and scaling hardening phase.

Step-by-step instructions to run AgentGuard on your machine. Estimated time: **10–15 minutes** (first run may take longer while Docker images build).

## Prerequisites

| Requirement | Details |
|-------------|---------|
| **Docker** | Docker Desktop 4.x+ (Windows/macOS) or Docker Engine + Compose v2 (Linux) |
| **RAM** | 4 GB minimum; 8 GB recommended |
| **Disk** | ~2 GB free for images |
| **Ports** | These host ports must be free: **3001**, **8081**, **8080**, **9090**, **3002** |

Optional but recommended:

- **Make** — for shorthand commands (`make -C docker up`). Not required on Windows if you use `compose.ps1`.
- **Git** — to clone the repository.

## 1. Get the code

```powershell
git clone <repository-url>
cd agentguard-runtime-enforcement
```

## 2. Create environment file

Copy the example env file. Docker Compose reads `.env` from the repo root automatically.

**Windows (PowerShell)**

```powershell
Copy-Item .env.example .env
```

**Linux / macOS / Git Bash**

```bash
cp .env.example .env
```

You can leave defaults for local demo. Key variables:

| Variable | Default | Purpose |
|----------|---------|---------|
| `WEB_PORT` | `3001` | Frontend URL |
| `API_PORT` | `8081` | Backend API |
| `NEXT_PUBLIC_API_URL` | `http://localhost:8081` | Browser → API (must match `API_PORT`) |
| `CORS_ALLOWED_ORIGINS` | `http://localhost:3001` | Required for UI login |
| `GRAFANA_PORT` | `3002` | Grafana dashboards |

> **Note:** `.env` is git-ignored. Never commit secrets. Change `JWT_SECRET` and `VAULT_ENCRYPTION_KEY` before any non-local deployment.

## 3. Start the stack

**Windows (PowerShell) — option A (Make)**

```powershell
make -C docker up
```

**Windows (PowerShell) — option B (script)**

```powershell
.\docker\compose.ps1 up
```

**Linux / macOS**

```bash
make -C docker up
```

First run builds backend and frontend images and may take several minutes.

## 4. Wait for healthy services

```powershell
make -C docker health
```

Expected output:

```
  postgres:     healthy
  opa:          healthy
  temporal:     healthy
  temporal-ui:  healthy
  backend:      healthy
  frontend:     healthy
All services are healthy.
```

If any service is unhealthy, see [Troubleshooting](#troubleshooting) below.

### Manual health checks

```powershell
# Backend liveness (bypasses gateway)
Invoke-RestMethod http://localhost:8081/health/live

# Full dependency status
Invoke-RestMethod http://localhost:8081/health

# OPA policies valid
docker exec agentguard-opa /opa test /policies --verbose
```

## 5. Open the application

| What | URL | Login |
|------|-----|-------|
| **Main UI** | http://localhost:3001 | See demo users below |
| **Backend API** | http://localhost:8081 | — |
| **Grafana** | http://localhost:3002 | `admin` / `admin` |
| **Prometheus** | http://localhost:9090 | None (local dev) |
| **Temporal UI** | http://localhost:8080 | None (local dev) |

### Demo users

Organization: **`acme`** · Password for all: **`demopass`**

| Role | Email | Use for |
|------|-------|---------|
| Admin | `admin@acme.com` | Dashboard, audit logs, credential vault |
| Doctor | `doctor@acme.com` | Patient authorization demo |
| AI Agent | `agent@acme.com` | Agent JWT scenarios |
| Approver | `approver@acme.com` | Approval queue approve/reject |

On the UI login bar, use the quick-role buttons (Admin, Doctor, Agent, Approver) — they pre-fill email and password.

### Seed demo users (if login fails)

Init scripts run only on a **fresh** Postgres volume. If users are missing:

**Windows**

```powershell
Get-Content docker/postgres/init/06-demo-data.sql | docker compose exec -T postgres psql -U agentguard -d agentguard
```

**Linux / macOS**

```bash
docker compose exec -T postgres psql -U agentguard -d agentguard < docker/postgres/init/06-demo-data.sql
```

## 6. Ten-minute demo walkthrough

Follow this sequence to see the full platform flow.

### Step A — Dashboard

1. Open http://localhost:3001
2. Click **Admin** in the login bar (or sign in as `admin@acme.com` / `demopass`)
3. Review decision counts on the **Dashboard**

### Step B — Agent Playground (policy enforcement)

1. Go to **Agent Playground** (`/playground`)
2. Default payload: `{ "tool": "issue_refund", "amount": 1000 }`
3. Click **Execute** → expect **Approval Requested** (amount > $500)
4. Change amount to `250`, execute again → expect **Executed** (auto-approved)
5. Try `{ "tool": "delete_database", "amount": 100 }` → expect **Denied by Policy**

### Step C — Approval Queue (Temporal workflow)

1. Sign out, sign in as **Approver** (`approver@acme.com`)
2. Open **Approval Queue** (`/approvals`)
3. Approve or reject the pending $1000 refund

### Step D — Audit trail

1. Sign in as **Admin**
2. Open **Audit Logs** (`/audit`) → click **Search**
3. Review entries for agent execution and approval actions

> **Role note:** Audit logs require **Admin** or **Support**. Other roles see `insufficient_permissions`.

### Step E — Policy Explorer & Vault

1. **Policy Explorer** (`/policies`) — browse Rego policies and rules
2. **Credential Vault** (`/vault`) — create a secret as Admin; try again as Doctor to see RBAC

### Step F — Observability

1. Open http://localhost:3002 → login `admin` / `admin`
2. Go to **Dashboards → AgentGuard → AgentGuard Observability**
3. Or open http://localhost:9090 for raw Prometheus queries

Direct dashboard link: http://localhost:3002/d/agentguard-obs/agentguard-observability

## Makefile commands

Run from the **repo root**:

| Command | Description |
|---------|-------------|
| `make -C docker help` | List all targets |
| `make -C docker up` | Start all services |
| `make -C docker health` | Wait until services are healthy |
| `make -C docker down` | Stop containers |
| `make -C docker logs` | Tail all service logs |
| `make -C docker ps` | Show container status |
| `make -C docker build` | Rebuild app images |
| `make -C docker clean` | Stop containers and **remove volumes** (wipes DB) |

Windows equivalent: `.\docker\compose.ps1 <command>` where supported.

## Troubleshooting

### OPA unhealthy / `dependency failed to start: agentguard-opa`

OPA healthcheck runs `opa test /policies`. A Rego syntax error blocks startup.

```powershell
docker logs agentguard-opa --tail 30
docker exec agentguard-opa /opa test /policies --verbose
```

After editing policy files:

```powershell
docker compose restart opa
```

### Postgres unhealthy

Usually a timing issue on first start. Wait 30s and run `make -C docker health` again.

For a clean database ( **destroys all data** ):

```powershell
make -C docker clean
make -C docker up
make -C docker health
```

### UI shows "Failed to fetch" on login

The browser calls the API on a different port (`3001` → `8081`). Ensure:

1. Backend is healthy: `Invoke-RestMethod http://localhost:8081/health/live`
2. `.env` has `CORS_ALLOWED_ORIGINS=http://localhost:3001`
3. Rebuild backend after env changes: `docker compose up -d --build backend`
4. Hard-refresh the browser (`Ctrl+Shift+R`)

### Login fails / unknown user

Demo seed may not have run. Apply [step 5 seed command](#seed-demo-users-if-login-fails) above.

### Audit Logs: `insufficient_permissions`

Sign in as **Admin** (`admin@acme.com`). Audit access is restricted to Admin and Support roles.

### Empty Grafana dashboard

Generate traffic via Agent Playground and Approval Queue, wait ~30 seconds, then refresh Grafana.

### Port already in use

Change ports in `.env` (e.g. `WEB_PORT=3002` conflicts with Grafana — use `3003` instead) and update `CORS_ALLOWED_ORIGINS` and `NEXT_PUBLIC_API_URL` to match.

### After editing `gateway.rego`

Restart OPA and backend:

```powershell
docker compose restart opa backend
```

## Stop and clean up

**Stop containers (keep data)**

```powershell
make -C docker down
```

**Stop and wipe database volumes**

```powershell
make -C docker clean
```

## Optional: run frontend locally (without Docker)

For UI development only — backend must still run in Docker.

```powershell
cd frontend
$env:NEXT_PUBLIC_API_URL="http://localhost:8081"
npm install
npm run dev
```

Open http://localhost:3000 (Next.js dev server). Ensure `CORS_ALLOWED_ORIGINS` in `.env` includes that origin if you use a non-default port.

## Next steps

| Topic | Document |
|-------|----------|
| System architecture | [architecture.md](./architecture.md) |
| Demo users & API examples | [demo-data.md](./demo-data.md) |
| UI pages & playground | [frontend.md](./frontend.md) |
| All documentation | [README](../README.md#documentation) |
