# Credential Vault (Phase 6)

Encrypted credential storage with usage tracking for API keys, secrets, and service credentials.

## Credential types

| Type | Prefix | Use case |
|------|--------|----------|
| `api_key` | `agk_` | External API access |
| `secret` | `ags_` | Application secrets |
| `service_credential` | `agsc_` | Service-to-service auth |

Secret values are shown **once** on create and rotate. Only metadata and prefix are stored in list responses.

## Endpoints (Admin JWT required unless noted)

| Method | Path | Description |
|--------|------|-------------|
| POST | `/api/v1/credentials` | Create credential |
| GET | `/api/v1/credentials` | List credentials |
| GET | `/api/v1/credentials/{id}` | Get credential metadata |
| POST | `/api/v1/credentials/{id}/rotate` | Rotate credential |
| POST | `/api/v1/credentials/{id}/deactivate` | Deactivate credential |
| POST | `/api/v1/credentials/{id}/use` | Record usage by ID |
| GET | `/api/v1/credentials/{id}/usage` | Usage audit log |
| POST | `/api/v1/credentials/verify` | Verify value + track usage (any authenticated user) |

## PowerShell demo

**Login as admin:**

```powershell
$login = Invoke-RestMethod -Method POST -Uri http://localhost:8081/api/v1/auth/login `
  -ContentType "application/json" `
  -Body '{"organization_slug":"acme","email":"admin@acme.com","password":"securepass"}'

$headers = @{ Authorization = "Bearer $($login.tokens.access_token)" }
```

**Create API key:**

```powershell
# Login first — $headers is required (Admin role)
$login = Invoke-RestMethod -Method POST -Uri http://localhost:8081/api/v1/auth/login `
  -ContentType "application/json" `
  -Body '{"organization_slug":"acme","email":"admin@acme.com","password":"securepass"}'

$headers = @{ Authorization = "Bearer $($login.tokens.access_token)" }

Invoke-RestMethod -Method POST -Uri http://localhost:8081/api/v1/credentials `
  -ContentType "application/json" -Headers $headers `
  -Body '{"name":"billing-integration","type":"api_key"}'
```

Each `(name, type)` pair must be unique per organization. Use a new name or deactivate the existing credential first.

**Get credential id** (replace `{id}` in examples below with a real UUID from this list):

```powershell
$list = Invoke-RestMethod -Uri http://localhost:8081/api/v1/credentials -Headers $headers
$id = $list.credentials[0].id
```

**Rotate:**

```powershell
Invoke-RestMethod -Method POST -Uri "http://localhost:8081/api/v1/credentials/$id/rotate" `
  -Headers $headers
```

**Record usage:**

```powershell
Invoke-RestMethod -Method POST -Uri "http://localhost:8081/api/v1/credentials/$id/use" `
  -ContentType "application/json" -Headers $headers `
  -Body '{"purpose":"agent refund call"}'
```

**Verify (tracks usage by secret value):**

```powershell
Invoke-RestMethod -Method POST -Uri http://localhost:8081/api/v1/credentials/verify `
  -ContentType "application/json" -Headers $headers `
  -Body '{"value":"agk_....","purpose":"service bootstrap"}'
```

**Deactivate:**

```powershell
Invoke-RestMethod -Method POST -Uri "http://localhost:8081/api/v1/credentials/$id/deactivate" `
  -Headers $headers
```

## Database

- `app.credentials` — encrypted values, prefix, version, usage counters
- `app.credential_usage` — audit log (created, rotated, deactivated, used, verified)

Migration: `docker/postgres/init/04-credentials.sql`

Apply on existing DB:

```powershell
Get-Content docker/postgres/init/04-credentials.sql | docker exec -i agentguard-postgres psql -U agentguard -d agentguard
```

## Environment

| Variable | Description |
|----------|-------------|
| `VAULT_ENCRYPTION_KEY` | AES-GCM encryption key (defaults to `JWT_SECRET` in dev) |
