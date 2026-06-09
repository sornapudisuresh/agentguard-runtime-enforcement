"use client";

import { useState, type CSSProperties } from "react";
import { Badge, btnPrimary, Card, fieldStyle, labelStyle, PageHeader } from "../../components/ui";

type ExecuteResult = {
  status: string;
  decision?: string;
  policy?: string;
  reason?: string;
  needs_approval?: boolean;
  refund_id?: string;
  amount?: number;
  tool?: string;
};

type Outcome = "idle" | "denied" | "approval" | "executed" | "error";

export default function PlaygroundPage() {
  const [payload, setPayload] = useState('{\n  "tool": "issue_refund",\n  "amount": 1000\n}');
  const [outcome, setOutcome] = useState<Outcome>("idle");
  const [result, setResult] = useState<ExecuteResult | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  async function execute() {
    setBusy(true);
    setError(null);
    setResult(null);
    setOutcome("idle");

    let parsed: { tool?: string; amount?: number };
    try {
      parsed = JSON.parse(payload);
    } catch {
      setError("Invalid JSON payload");
      setOutcome("error");
      setBusy(false);
      return;
    }

    if (!parsed.tool || parsed.amount === undefined) {
      setError('Payload must include "tool" and "amount"');
      setOutcome("error");
      setBusy(false);
      return;
    }

    try {
      const res = await fetch(`${process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8081"}/api/v1/agent/execute`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          agent: "demo-agent",
          tool: parsed.tool,
          amount: Number(parsed.amount),
          organization_slug: "acme",
          order_id: `demo-${Date.now()}`,
        }),
      });

      const text = await res.text();
      const data = text ? JSON.parse(text) : {};

      if (res.status === 403 && (data.status === "denied" || data.decision === "deny")) {
        setResult(data);
        setOutcome("denied");
        return;
      }

      if (!res.ok) {
        throw new Error(data.error ?? `HTTP ${res.status}`);
      }

      const resData = data as ExecuteResult;
      setResult(resData);

      if (resData.status === "denied" || resData.decision === "deny") {
        setOutcome("denied");
      } else if (resData.status === "pending_approval" || resData.needs_approval) {
        setOutcome("approval");
      } else if (resData.status === "executed" || resData.status === "approved") {
        setOutcome("executed");
      } else {
        setOutcome("approval");
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : "Execution failed");
      setOutcome("error");
    } finally {
      setBusy(false);
    }
  }

  const outcomeConfig = {
    idle: null,
    denied: {
      title: "Denied by Policy",
      variant: "deny" as const,
      desc: result?.reason ?? "The agent action was blocked by OPA policy.",
    },
    approval: {
      title: "Approval Requested",
      variant: "pending" as const,
      desc: "Amount exceeds auto-execute threshold. A human approver must decide.",
    },
    executed: {
      title: "Executed",
      variant: "allow" as const,
      desc: "Policy allowed auto-execution. Refund workflow completed.",
    },
    error: {
      title: "Error",
      variant: "deny" as const,
      desc: error ?? "Request failed",
    },
  };

  const oc = outcome !== "idle" ? outcomeConfig[outcome] : null;

  return (
    <>
      <PageHeader
        title="Agent Playground"
        subtitle="Demo screen — simulate an AI agent calling issue_refund. Watch policy enforcement in real time."
      />

      <div style={{ display: "grid", gridTemplateColumns: "1fr 1fr", gap: "1.5rem", alignItems: "start" }}>
        <Card>
          <label style={labelStyle}>Agent payload (JSON)</label>
          <textarea
            value={payload}
            onChange={(e) => setPayload(e.target.value)}
            rows={8}
            style={{
              ...fieldStyle,
              fontFamily: "var(--mono)",
              fontSize: "0.875rem",
              resize: "vertical",
            }}
          />
          <p style={{ fontSize: "0.8125rem", color: "var(--muted)", margin: "0.75rem 0" }}>
            Try amount ≤ 500 for auto-execute, &gt; 500 for approval, or an unknown tool for deny.
          </p>
          <button type="button" onClick={execute} disabled={busy} style={btnPrimary(busy)}>
            {busy ? "Executing…" : "Execute"}
          </button>
        </Card>

        <Card style={{ minHeight: 280 }}>
          <label style={labelStyle}>Result</label>
          {!oc ? (
            <div
              style={{
                display: "flex",
                alignItems: "center",
                justifyContent: "center",
                height: 200,
                color: "var(--muted)",
                fontSize: "0.9375rem",
              }}
            >
              Click Execute to run the agent through the enforcement gateway → OPA → workflow.
            </div>
          ) : (
            <div>
              <div style={{ marginBottom: "1rem" }}>
                <Badge variant={oc.variant}>{oc.title}</Badge>
              </div>
              <p style={{ color: "var(--muted)", marginTop: 0 }}>{oc.desc}</p>
              {result && (
                <pre
                  style={{
                    background: "var(--bg)",
                    border: "1px solid var(--border)",
                    borderRadius: 6,
                    padding: "1rem",
                    fontSize: "0.8125rem",
                    overflow: "auto",
                    margin: 0,
                  }}
                >
                  {JSON.stringify(result, null, 2)}
                </pre>
              )}
            </div>
          )}
        </Card>
      </div>

      <Card style={{ marginTop: "1.5rem" }}>
        <h3 style={{ margin: "0 0 0.75rem", fontSize: "1rem" }}>Policy reference</h3>
        <pre
          style={{
            margin: 0,
            fontSize: "0.8125rem",
            color: "var(--muted)",
            lineHeight: 1.6,
          }}
        >
          {`allow { input.tool == "issue_refund"; input.amount <= 500 }
needs_approval { input.tool == "issue_refund"; input.amount > 500 }`}
        </pre>
      </Card>
    </>
  );
}
