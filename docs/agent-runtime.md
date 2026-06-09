# Agent Runtime Enforcement (Phase 4)

Fake AI agent entry point with authorization, OPA policy gating, Temporal workflow, and execution.

## Flow

```
Agent Request (POST /agent/execute)
    ↓
Authorization (optional JWT with AI-Agent role)
    ↓
OPA Policy Check (policies/agent-enforcement.rego)
    ↓
Need Approval? (amount > $500)
    ↓
Temporal Refund Workflow
    ↓
Approver Decision (if required)
    ↓
Execution
```

## OPA policy

File: `policies/agent-enforcement.rego` (package `authorization`)

| Condition | Result |
|-----------|--------|
| `issue_refund` and amount ≤ 500 | Auto-execute |
| `issue_refund` and amount > 500 | Human approval required |
| Other tools | Denied |

## Endpoint

`POST /agent/execute` (alias: `POST /api/v1/agent/execute`)

### Request

```json
{
  "agent": "billing-agent",
  "tool": "issue_refund",
  "amount": 1000,
  "organization_slug": "acme"
}
```

### Auto-execute response (amount ≤ 500)

```json
{
  "status": "executed",
  "decision": "allow",
  "policy": "agent_auto_refund",
  "needs_approval": false,
  "agent": "billing-agent",
  "tool": "issue_refund",
  "amount": 250,
  "refund_id": "...",
  "workflow_id": "refund-..."
}
```

### Approval required (amount > 500)

```json
{
  "status": "pending_approval",
  "decision": "allow",
  "policy": "agent_refund_approval",
  "needs_approval": true,
  "refund_id": "...",
  "workflow_id": "refund-..."
}
```

### Denied

```json
{
  "status": "denied",
  "decision": "deny",
  "reason": "tool_not_allowed"
}
```

## PowerShell demo

**Prerequisite:** create org (see [refund-workflow.md](refund-workflow.md))

**Auto-execute ($250):**

```powershell
Invoke-RestMethod -Method POST -Uri http://localhost:8081/agent/execute `
  -ContentType "application/json" `
  -Body '{"agent":"billing-agent","tool":"issue_refund","amount":250,"organization_slug":"acme"}'
```

**Requires approval ($1000):**

```powershell
Invoke-RestMethod -Method POST -Uri http://localhost:8081/agent/execute `
  -ContentType "application/json" `
  -Body '{"agent":"billing-agent","tool":"issue_refund","amount":1000,"organization_slug":"acme"}'
```

Then approve via `POST /api/v1/refunds/{id}/decide` (see refund workflow docs).

**Restart OPA** after adding policies:

```powershell
docker restart agentguard-opa
make -C docker build
make -C docker up
```
