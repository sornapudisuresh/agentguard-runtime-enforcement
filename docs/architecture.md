# Architecture

![AgentGuard system architecture](./architecture.png)

## Request path

Every user and agent request flows through the enforcement stack:

```
Next.js Frontend
       ↓
Go Enforcement Gateway  (Trace → Authorize → Audit)
       ↓
OPA Policy Engine       (gateway.rego + domain policies)
       ↓
Target Handler          (refunds, credentials, agent runtime, …)
       ↓
Temporal Workflows      (approval flows, when required)
       ↓
PostgreSQL              (auth, refunds, audit logs, credentials)
```

## Gateway middleware

| Layer | Role |
|-------|------|
| **Trace** | `X-Request-ID`, `X-Trace-ID`, OpenTelemetry spans |
| **Authorize** | JWT parsing + OPA route policy (`policies/gateway.rego`) |
| **Audit** | Immutable `gateway.access` entries in `app.audit_logs` |

## Observability

| Signal | Stack | Endpoint / sink |
|--------|-------|-----------------|
| **Audit** | Backend → Postgres | `app.audit_logs` (immutable trigger) |
| **Metrics** | Backend → Prometheus → Grafana | `GET /metrics` |
| **Tracing** | Backend → OTel Collector | OTLP gRPC `:4317` |

## Repository layout

```
agentguard/
├── backend/          Go API + enforcement gateway
├── frontend/         Next.js dashboard & Agent Playground
├── opa/              OPA server config
├── policies/         Rego policies
├── temporal/         Temporal dynamic config
├── docker/           Postgres init, observability, Makefile
├── docs/             Documentation (+ architecture.png)
├── docker-compose.yml
└── README.md
```

## Docker services

| Service | Port (host) | Role |
|---------|-------------|------|
| frontend | 3001 | Next.js UI |
| backend | 8081 | Go gateway + API |
| opa | — | Policy evaluation |
| temporal | — | Workflow engine |
| temporal-ui | 8080 | Workflow dashboard |
| postgres | — | Primary datastore |
| prometheus | 9090 | Metrics scrape |
| grafana | 3002 | Dashboards |
| otel-collector | — | Trace ingestion |

## Network topology

```mermaid
flowchart TB
  Browser --> FE[Next.js Frontend]
  Browser --> BE[Go Gateway :8081]
  FE --> BE

  BE --> GW[Trace / Authorize / Audit]
  GW --> OPA[OPA :8181]
  GW --> H[Handlers]
  H --> TMP[Temporal :7233]
  H --> PG[(PostgreSQL :5432)]
  TMP --> PG

  GW -.-> AUD[(Audit Logs)]
  AUD --> PG
  BE -->|/metrics| PROM[Prometheus :9090]
  PROM --> GRAF[Grafana :3002]
  BE -->|OTLP| OTEL[OTel Collector :4317]
```

## Startup order

1. **postgres** becomes healthy
2. **opa** loads policies from `./policies` (including `gateway.rego`)
3. **temporal** connects to postgres and becomes healthy
4. **temporal-ui** connects to temporal
5. **otel-collector** starts (tracing)
6. **backend** waits for postgres, opa, and temporal
7. **prometheus** scrapes backend after it is healthy
8. **grafana** provisions dashboards from `./docker/observability/grafana`
9. **frontend** waits for backend

## Health checks

- **`GET /health/live`** — Docker liveness (bypasses gateway)
- **`GET /health`** — Full dependency status (postgres, opa, temporal)

## Environment

Copy `.env.example` to `.env` at the repo root. Docker Compose reads it automatically.
