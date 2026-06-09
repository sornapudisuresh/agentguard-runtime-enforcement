# Runtime Authorization Engine

Phase 3 policy evaluation via OPA.

## Endpoint

`POST /authorize` (alias: `POST /api/v1/authorize`)

### Request

```json
{
  "user": "doctor1",
  "action": "view_patient",
  "resource": "patient123",
  "context": {
    "assigned": true,
    "consent": true
  },
  "organization_slug": "acme"
}
```

| Field | Description |
|-------|-------------|
| `user` | Email, email local-part, or username (e.g. `doctor1`) |
| `action` | Action being requested |
| `resource` | Target resource identifier |
| `context` | Policy-specific attributes (`assigned`, `consent`, optional `role`) |
| `organization_slug` | Tenant scope when not using JWT |

If a Bearer JWT is present, the organization is taken from the token and `organization_slug` is ignored.

### Allow response

```json
{
  "decision": "allow",
  "policy": "patient_access"
}
```

### Deny response

```json
{
  "decision": "deny",
  "reason": "consent_missing"
}
```

Deny reasons from `policies/healthcare.rego`:

| Reason | When |
|--------|------|
| `consent_missing` | Doctor, assigned, but no consent |
| `not_assigned` | Doctor, not assigned to patient |
| `invalid_role` | Action requires doctor role |
| `access_denied` | Default fallback |

## OPA policies

- `policies/healthcare.rego` — package `authorization` (healthcare patient access)
- `policies/example.rego` — package `agentguard.authz` (generic examples)

Evaluation path: `POST {OPA_URL}/v1/data/authorization`

## PowerShell examples

**Allow:**

```powershell
Invoke-RestMethod -Method POST -Uri http://localhost:8081/authorize `
  -ContentType "application/json" `
  -Body '{"user":"doctor1","action":"view_patient","resource":"patient123","context":{"assigned":true,"consent":true}}'
```

**Deny (missing consent):**

```powershell
Invoke-RestMethod -Method POST -Uri http://localhost:8081/authorize `
  -ContentType "application/json" `
  -Body '{"user":"doctor1","action":"view_patient","resource":"patient123","context":{"assigned":true,"consent":false}}'
```

## User → role resolution

1. JWT org + DB lookup by user identifier → roles from `user_roles`
2. Optional `context.role` override
3. Username heuristic (`doctor1` → `doctor`) for demos without DB users

Registered **Doctor** users in PostgreSQL are mapped to OPA role `doctor`.
