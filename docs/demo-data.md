# Demo Data (Phase 12)

Pre-seeded organization, users, and sample policies for demos and local development.

## Organization

| Field | Value |
|-------|-------|
| Name | Acme Health |
| Slug | `acme` |

## Demo users

All accounts use password **`demopass`**.

| User | Email | Role | Use case |
|------|-------|------|----------|
| **Admin** | `admin@acme.com` | Admin | Credential vault, audit logs, dashboard |
| **Doctor** | `doctor@acme.com` | Doctor | Patient access authorization |
| **AI Agent** | `agent@acme.com` | AI-Agent | Agent runtime JWT (optional) |
| **Approver** | `approver@acme.com` | Approver | Approval queue approve/reject |

### PowerShell login

```powershell
$body = @{
  organization_slug = "acme"
  email             = "doctor@acme.com"
  password          = "demopass"
} | ConvertTo-Json

$login = Invoke-RestMethod -Method POST -Uri http://localhost:8081/api/v1/auth/login `
  -Body $body -ContentType "application/json"

$headers = @{ Authorization = "Bearer $($login.tokens.access_token)" }
```

Use the **Login** bar in the UI (http://localhost:3001) — quick-role buttons pre-fill each demo account.

## Sample policies

| Policy | Rego file | Package | Summary |
|--------|-----------|---------|---------|
| **Patient Access** | `policies/healthcare.rego` | `authorization` | Doctor views patient when assigned + consent |
| **Refund Approval** | `policies/refund.rego` | `refund` | AI-agent refunds; amount > $100 needs approval |
| **Credential Access** | `policies/credential-access.rego` | `credential` | Admin full vault; Doctor verify/use service creds |
| **Agent Tool Access** | `policies/agent-enforcement.rego` | `authorization` | Auto-refund ≤ $500; > $500 needs approval |

### Patient Access demo

```powershell
Invoke-RestMethod -Method POST -Uri http://localhost:8081/authorize `
  -Body '{"user":"doctor@acme.com","action":"view_patient","resource":"patient:101","context":{"role":"doctor","assigned":true,"consent":true},"organization_slug":"acme"}' `
  -ContentType "application/json"
```

### Agent Tool Access demo

Open **Agent Playground** or:

```powershell
Invoke-RestMethod -Method POST -Uri http://localhost:8081/api/v1/agent/execute `
  -Body '{"agent":"billing-bot","tool":"issue_refund","amount":1000,"organization_slug":"acme"}' `
  -ContentType "application/json"
```

Sign in as **Approver** to act on the approval queue.

## Apply seed on existing database

Init scripts run only on first volume create. Apply manually:

```powershell
Get-Content docker/postgres/init/06-demo-data.sql | docker compose exec -T postgres psql -U agentguard -d agentguard
```

Or after a clean start:

```powershell
make -C docker up
```

## Seed script location

`docker/postgres/init/06-demo-data.sql` — runs automatically on fresh Postgres volumes after auth schema (`02-auth.sql`).
