# Observability (Phase 10)

OpenTelemetry tracing, Prometheus metrics, and Grafana dashboards for runtime enforcement visibility.

## Stack

| Service | Host port | Purpose |
|---------|-----------|---------|
| **OpenTelemetry Collector** | — (internal) | Receives OTLP traces from backend |
| **Prometheus** | 9090 | Scrapes `/metrics` from backend |
| **Grafana** | 3002 | Pre-provisioned AgentGuard dashboard |

## Metrics (`GET /metrics`)

| Metric | Description |
|--------|-------------|
| `agentguard_policy_decisions_total` | Policy outcomes by engine, policy, decision |
| `agentguard_http_request_duration_seconds` | Request latency histogram |
| `agentguard_workflow_executions_total` | Temporal activity executions |
| `agentguard_approval_duration_seconds` | Refund request → approver decision time |
| `agentguard_denied_requests_total` | Gateway and policy denials |

### Labels

- **engine**: `gateway`, `authorization`, `agent`, `refund`
- **decision**: `allow`, `deny`, `needs_approval`
- **layer** (denied): `gateway`, `policy`

## Tracing

The backend exports spans via OTLP/gRPC to the collector:

- `http.request` — every HTTP request
- `opa.evaluate` — OPA policy calls

Trace IDs are also exposed as `X-Trace-ID` response headers (gateway middleware).

## Grafana dashboard

1. Start the stack: `make -C docker up`
2. Open **http://localhost:3002** (login: `admin` / `admin`)
3. Navigate to **Dashboards → AgentGuard → AgentGuard Observability**

Panels: Policy Decisions, Latency (p50/p95), Workflow Executions, Approval Time, Denied Requests, stat tiles.

## Prometheus

Direct UI: **http://localhost:9090**

Example queries:

```promql
sum by (engine, decision) (rate(agentguard_policy_decisions_total[5m]))
histogram_quantile(0.95, rate(agentguard_http_request_duration_seconds_bucket[5m]))
sum by (layer) (rate(agentguard_denied_requests_total[5m]))
```

## Generate demo metrics

Use the Agent Playground and Approval Queue to produce traffic:

```powershell
# Auto-execute (allow)
Invoke-RestMethod -Method POST -Uri http://localhost:8081/api/v1/agent/execute `
  -Body '{"agent":"demo","tool":"issue_refund","amount":50,"organization_slug":"acme"}' `
  -ContentType "application/json"

# Needs approval
Invoke-RestMethod -Method POST -Uri http://localhost:8081/api/v1/agent/execute `
  -Body '{"agent":"demo","tool":"issue_refund","amount":1000,"organization_slug":"acme"}' `
  -ContentType "application/json"

# Denied (no JWT)
Invoke-RestMethod -Uri http://localhost:8081/api/v1/auth/me
```

Then refresh Grafana or query Prometheus.

## Configuration

| Variable | Default | Description |
|----------|---------|-------------|
| `OTEL_ENABLED` | `true` | Enable OTLP trace export |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | `otel-collector:4317` | Collector gRPC endpoint |
| `OTEL_SERVICE_NAME` | `agentguard-backend` | Service name in traces |
| `PROMETHEUS_PORT` | `9090` | Host port for Prometheus |
| `GRAFANA_PORT` | `3002` | Host port for Grafana |

After updating `policies/gateway.rego` (includes `/metrics` public route), restart OPA:

```powershell
docker compose restart opa backend
```
