# Frontend (Phase 9)

Next.js demo UI for AgentGuard runtime enforcement.

## Pages

| Route | Description |
|-------|-------------|
| `/` | Dashboard — total decisions, allowed, denied, pending approvals |
| `/playground` | **Agent Playground** — demo screen for `issue_refund` policy enforcement |
| `/policies` | Policy Explorer — policies, rules, Rego viewer |
| `/approvals` | Approval Queue — approve/reject pending refunds |
| `/audit` | Audit Logs — search, filter, timeline/table views |
| `/vault` | Credential Vault — create and rotate secrets |

## Agent Playground demo

1. Open **http://localhost:3001/playground**
2. Default payload: `{ "tool": "issue_refund", "amount": 1000 }`
3. Click **Execute**

| Amount | Result |
|--------|--------|
| ≤ 500 | **Executed** (auto-approve) |
| > 500 | **Approval Requested** |
| Unknown tool | **Denied by Policy** |

Then open **Approval Queue** (Approver JWT) to approve/reject pending requests.

## Login

Demo accounts (org `acme`, password `demopass`):

| Role | Email |
|------|-------|
| Admin | `admin@acme.com` |
| Doctor | `doctor@acme.com` |
| AI Agent | `agent@acme.com` |
| Approver | `approver@acme.com` |

Use the quick-role buttons in the login bar, or see [docs/demo-data.md](../docs/demo-data.md).

## Local development

```powershell
cd frontend
$env:NEXT_PUBLIC_API_URL="http://localhost:8081"
npm install
npm run dev
```

## Docker

```powershell
make -C docker up
```

Frontend: **http://localhost:3001** (or `WEB_PORT` from `.env`)
