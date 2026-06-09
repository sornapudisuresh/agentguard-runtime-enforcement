export type PolicyDef = {
  id: string;
  name: string;
  package: string;
  description: string;
  rules: string[];
  rego: string;
};

export const POLICIES: PolicyDef[] = [
  {
    id: "healthcare",
    name: "Patient Access",
    package: "authorization",
    description: "Doctor patient record access with assignment and consent checks.",
    rules: [
      "allow doctor + view_patient when assigned and consent=true",
      "deny with consent_missing, not_assigned, or invalid_role",
    ],
    rego: `package authorization

default allow = false

allow {
\tinput.role == "doctor"
\tinput.action == "view_patient"
\tinput.context.assigned == true
\tinput.context.consent == true
}

policy := "patient_access" {
\tallow
\tinput.action == "view_patient"
}`,
  },
  {
    id: "refund",
    name: "Refund Approval",
    package: "refund",
    description: "AI-agent refund requests; amounts over $100 need approval.",
    rules: [
      "allow ai-agent request_refund",
      "needs_approval when amount > 100",
    ],
    rego: `package refund

default allow = false
default needs_approval = false

allow {
\tinput.role == "ai-agent"
\tinput.action == "request_refund"
}

needs_approval {
\tallow
\tinput.amount > 100
}`,
  },
  {
    id: "credential-access",
    name: "Credential Access",
    package: "credential",
    description: "Admin full vault access; Doctor may verify/use service credentials.",
    rules: [
      "Admin: create, rotate, deactivate, list credentials",
      "Doctor: verify and use service_credential only",
    ],
    rego: `package credential

default allow = false

allow {
\tinput.role == "Admin"
}

allow {
\tinput.role == "Doctor"
\tinput.action == "verify"
}

allow {
\tinput.role == "Doctor"
\tinput.action == "use"
\tinput.credential_type == "service_credential"
}`,
  },
  {
    id: "agent-enforcement",
    name: "Agent Tool Access",
    package: "authorization",
    description: "Auto-execute issue_refund up to $500; above requires human approval.",
    rules: [
      "allow when tool=issue_refund and amount ≤ 500",
      "needs_approval when tool=issue_refund and amount > 500",
      "deny unknown tools or invalid amounts",
    ],
    rego: `package authorization

allow {
\tinput.tool == "issue_refund"
\tinput.amount <= 500
}

needs_approval {
\tinput.tool == "issue_refund"
\tinput.amount > 500
}

policy := "agent_auto_refund" { allow; input.tool == "issue_refund" }
policy := "agent_refund_approval" { needs_approval }`,
  },
  {
    id: "gateway",
    name: "Enforcement Gateway",
    package: "gateway",
    description: "Route-level access control for every API endpoint.",
    rules: [
      "Public: health, auth bootstrap, authorize, agent/refunds",
      "Admin: credentials, admin ping",
      "Approver: refund decide",
      "Admin/Support: audit logs",
    ],
    rego: `package gateway

default allow = false

allow {
\tinput.method == "GET"
\tinput.path == "/health"
}

allow {
\tinput.authenticated
\tinput.method == "POST"
\tglob.match("/api/v1/refunds/*/decide", ["/"], input.path)
\thas_role("Approver")
}

has_role(r) {
\tr == input.roles[_]
}`,
  },
];
