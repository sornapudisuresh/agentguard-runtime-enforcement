# Audit Trail (Phase 7)

Every platform action creates an **immutable** audit entry. Rows in `app.audit_logs` cannot be updated or deleted (enforced by a PostgreSQL trigger).

## Schema

| Column | Description |
|--------|-------------|
| `id` | UUID primary key |
| `organization_id` | Tenant scope |
| `actor` | User email, agent name, or `anonymous` |
| `action` | Event type (see below) |
| `resource` | Target entity (`patient:…`, `refund:…`, `credential:…`) |
| `decision` | Policy outcome or status |
| `policy` | Policy package or reason |
| `request_id` | Correlation ID (`X-Request-ID` header or auto-generated) |
| `created_at` | Timestamp (exposed as `timestamp` in API) |

## Action types

| Action | Source | Example |
|--------|--------|---------|
| `patient.view` | `POST /authorize` | Doctor viewed patient record |
| `refund.issue` | `POST /agent/execute` | Agent issued refund |
| `approval.granted` | `POST /api/v1/refunds/{id}/decide` | Approver approved refund |
| `approval.rejected` | Same | Approver rejected refund |
| `credential.created` | `POST /api/v1/credentials` | Admin created credential |
| `credential.rotated` | `POST /api/v1/credentials/{id}/rotate` | Credential rotated |
| `credential.deactivated` | `POST /api/v1/credentials/{id}/deactivate` | Credential deactivated |
| `credential.used` | `POST /api/v1/credentials/{id}/use` | Credential usage recorded |

Other authorization checks are logged as `authorize.{action}`.

## API

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET | `/api/v1/audit/logs` | Admin or Support JWT | List audit entries |
| GET | `/api/v1/audit/logs/{id}` | Admin or Support JWT | Get single entry |

Query parameters for list: `actor`, `action`, `resource`, `decision`, `request_id`, `limit` (max 500, default 100).

All responses include `X-Request-ID` for correlation.

## Audit Explorer (dashboard)

Open **http://localhost:3001/audit** (or your `WEB_PORT`). Paste an Admin or Support JWT, filter by actor/action/decision, and search.

## PowerShell demo

After signup/login (see other phase docs), generate audit events:

```powershell
$headers = @{ Authorization = "Bearer $($login.tokens.access_token)" }

# Doctor viewed patient
Invoke-RestMethod -Method POST -Uri http://localhost:8081/authorize `
  -Body '{"user":"doctor1","action":"view","resource":"patient:123","context":{"role":"doctor"}}' `
  -ContentType "application/json"

# Agent issued refund (requires AI-Agent JWT or no JWT with org slug)
Invoke-RestMethod -Method POST -Uri http://localhost:8081/agent/execute `
  -Body '{"agent":"billing-bot","tool":"issue_refund","amount":50,"organization_slug":"acme","order_id":"ord-99"}' `
  -ContentType "application/json"

# List audit trail
Invoke-RestMethod -Method GET -Uri "http://localhost:8081/api/v1/audit/logs?limit=20" -Headers $headers
```

## Migration on existing database

Init scripts run only on first volume create. Apply manually:

```powershell
Get-Content docker/postgres/init/05-audit.sql | docker compose exec -T postgres psql -U agentguard -d agentguard
```

Then rebuild/restart the backend:

```powershell
make -C docker up
```
