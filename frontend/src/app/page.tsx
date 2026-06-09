"use client";

import { useCallback, useEffect, useState } from "react";
import { api } from "../lib/api";
import { useAuth } from "../lib/auth-context";
import { Badge, Card, PageHeader, StatCard } from "../components/ui";

type AuditLog = {
  id: string;
  actor: string;
  action: string;
  resource: string;
  decision?: string;
  policy?: string;
  timestamp: string;
};

type Refund = {
  id: string;
  status: string;
  amount: number;
  agent: string;
};

export default function DashboardPage() {
  const { token } = useAuth();
  const [stats, setStats] = useState({ total: 0, allowed: 0, denied: 0, pending: 0 });
  const [recent, setRecent] = useState<AuditLog[]>([]);
  const [loading, setLoading] = useState(false);

  const load = useCallback(async () => {
    if (!token) return;
    setLoading(true);
    try {
      const [auditRes, refundRes] = await Promise.all([
        api<{ audit_logs: AuditLog[] }>("/api/v1/audit/logs?limit=500", { token }),
        api<{ refunds: Refund[] }>("/api/v1/refunds?organization_slug=acme", { token }),
      ]);

      const logs = auditRes.audit_logs ?? [];
      const decisionLogs = logs.filter(
        (l) => l.action === "refund.issue" || l.action === "patient.view" || l.action.startsWith("authorize."),
      );

      let allowed = 0;
      let denied = 0;
      for (const log of decisionLogs) {
        const d = (log.decision ?? "").toLowerCase();
        if (d.includes("allow") || d.includes("executed") || d.includes("pending")) allowed++;
        else if (d.includes("deny")) denied++;
      }

      const pending = (refundRes.refunds ?? []).filter((r) => r.status === "PENDING").length;

      setStats({
        total: decisionLogs.length,
        allowed,
        denied,
        pending,
      });
      setRecent(logs.slice(0, 8));
    } catch {
      setStats({ total: 0, allowed: 0, denied: 0, pending: 0 });
      setRecent([]);
    } finally {
      setLoading(false);
    }
  }, [token]);

  useEffect(() => {
    load();
  }, [load]);

  return (
    <>
      <PageHeader
        title="Dashboard"
        subtitle="Runtime authorization overview — decisions, approvals, and recent activity."
      />

      {!token && (
        <Card style={{ marginBottom: "1.5rem", borderColor: "var(--pending)" }}>
          Sign in above to load live metrics from the backend.
        </Card>
      )}

      <div
        style={{
          display: "grid",
          gridTemplateColumns: "repeat(auto-fill, minmax(200px, 1fr))",
          gap: "1rem",
          marginBottom: "2rem",
        }}
      >
        <StatCard label="Total Decisions" value={loading ? "…" : stats.total} />
        <StatCard label="Allowed" value={loading ? "…" : stats.allowed} color="var(--allow)" />
        <StatCard label="Denied" value={loading ? "…" : stats.denied} color="var(--deny)" />
        <StatCard label="Pending Approvals" value={loading ? "…" : stats.pending} color="var(--pending)" />
      </div>

      <Card>
        <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginBottom: "1rem" }}>
          <h2 style={{ margin: 0, fontSize: "1.125rem" }}>Recent Activity</h2>
          <button
            type="button"
            onClick={load}
            disabled={!token || loading}
            style={{
              padding: "0.375rem 0.75rem",
              background: "var(--surface-2)",
              border: "1px solid var(--border)",
              borderRadius: 6,
              color: "var(--text)",
              fontSize: "0.875rem",
            }}
          >
            Refresh
          </button>
        </div>
        {recent.length === 0 ? (
          <p style={{ color: "var(--muted)", margin: 0 }}>
            {token ? "No audit entries yet. Try the Agent Playground." : "Login to view activity."}
          </p>
        ) : (
          <div style={{ display: "flex", flexDirection: "column", gap: "0.625rem" }}>
            {recent.map((log) => (
              <div
                key={log.id}
                style={{
                  display: "flex",
                  justifyContent: "space-between",
                  alignItems: "center",
                  padding: "0.625rem 0",
                  borderBottom: "1px solid var(--border)",
                  fontSize: "0.875rem",
                }}
              >
                <div>
                  <code style={{ color: "var(--accent)" }}>{log.action}</code>
                  <span style={{ color: "var(--muted)", marginLeft: 8 }}>{log.actor}</span>
                </div>
                <div style={{ display: "flex", gap: "0.75rem", alignItems: "center" }}>
                  {log.decision && (
                    <Badge variant={log.decision.includes("deny") ? "deny" : "allow"}>{log.decision}</Badge>
                  )}
                  <span style={{ color: "var(--muted)", fontSize: "0.8125rem" }}>
                    {new Date(log.timestamp).toLocaleString()}
                  </span>
                </div>
              </div>
            ))}
          </div>
        )}
      </Card>
    </>
  );
}
