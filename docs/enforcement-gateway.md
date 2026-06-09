# Enforcement Gateway (Phase 8)

The enforcement gateway sits in front of every API route. All traffic flows through OPA before reaching a handler.

```
Client
  ↓
Gateway (Trace → Authorize → Audit)
  ↓
OPA (gateway.rego)
  ↓
Target handler
```

## Middleware

| Middleware | Purpose |
|------------|---------|
| **Trace()** | `X-Request-ID`, `X-Trace-ID`, `X-Gateway`, request timing |
| **Authorize()** | JWT parsing + OPA route policy; blocks denied requests |
| **Audit()** | Immutable `gateway.access` audit entry for every request |

## Response headers

| Header | Description |
|--------|-------------|
| `X-Request-ID` | Correlation ID (echoed from client or generated) |
| `X-Trace-ID` | Distributed trace span ID |
| `X-Gateway` | Always `agentguard` |
| `X-Gateway-Decision` | `allow` or `deny` |
| `X-Gateway-Policy` | OPA policy name (e.g. `gateway_public`, `gateway_authenticated`) |
| `X-Gateway-Duration-Ms` | Handler duration in milliseconds |

## Policy (`policies/gateway.rego`)

Route rules enforce who may call each endpoint:

| Route | Access |
|-------|--------|
| `GET /health`, `GET /` | Public |
| `POST /api/v1/auth/signup\|login\|refresh` | Public |
| `POST /authorize`, `POST /api/v1/authorize` | Public |
| `POST /agent/execute`, refunds CRUD | Public (org-scoped) or JWT |
| `GET /api/v1/auth/me` | Authenticated |
| `GET /api/v1/admin/ping` | Admin |
| `POST /api/v1/refunds/{id}/decide` | Approver |
| `/api/v1/credentials/*` | Admin (verify: any authenticated) |
| `/api/v1/audit/logs*` | Admin or Support |

Denied requests return `401 authentication_required` or `403 insufficient_permissions`.

## PowerShell demo

```powershell
# Public route — allowed without JWT
Invoke-WebRequest -Uri http://localhost:8081/ -UseBasicParsing | Select-Object -ExpandProperty Headers

# Protected route — denied without JWT
try {
  Invoke-RestMethod -Uri http://localhost:8081/api/v1/auth/me
} catch {
  $_.ErrorDetails.Message  # authentication_required
}

# With Admin JWT — allowed
$login = Invoke-RestMethod -Method POST -Uri http://localhost:8081/api/v1/auth/login `
  -Body '{"organization_slug":"acme","email":"admin@acme.com","password":"securepass"}' `
  -ContentType "application/json"
$headers = @{ Authorization = "Bearer $($login.tokens.access_token)" }
Invoke-RestMethod -Uri http://localhost:8081/api/v1/auth/me -Headers $headers

# Audit trail shows gateway.access entries
Invoke-RestMethod -Uri "http://localhost:8081/api/v1/audit/logs?action=gateway.access&limit=10" -Headers $headers
```

## Code

- `backend/internal/gateway/` — Trace, Authorize, Audit middleware
- `policies/gateway.rego` — route authorization rules
- Wired in `backend/cmd/server/main.go` via `gw.Handler(mux)`

After adding `gateway.rego`, restart OPA so policies reload:

```powershell
docker compose restart opa
```
