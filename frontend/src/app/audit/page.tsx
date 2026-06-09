"use client";

import { useCallback, useEffect, useState } from "react";
import { api } from "../../lib/api";
import { useAuth } from "../../lib/auth-context";
import { Badge, btnPrimary, Card, fieldStyle, labelStyle, PageHeader } from "../../components/ui";

type AuditLog = {
  id: string;
  actor: string;
  action: string;
  resource: string;
  decision?: string;
  policy?: string;
  request_id: string;
  timestamp: string;
};

const ACTIONS = [
  "",
  "gateway.access",
  "refund.issue",
  "patient.view",
  "approval.granted",
  "approval.rejected",
  "credential.created",
  "credential.rotated",
];

export default function AuditPage() {
  const { token } = useAuth();
  const [actor, setActor] = useState("");
  const [action, setAction] = useState("");
  const [decision, setDecision] = useState("");
  const [logs, setLogs] = useState<AuditLog[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [view, setView] = useState<"table" | "timeline">("timeline");

  const fetchLogs = useCallback(async () => {
    if (!token) {
      setError("Sign in to view audit logs (Admin or Support role)");
      return;
    }
    setLoading(true);
    setError(null);
    try {
      const params = new URLSearchParams({ limit: "200" });
      if (actor) params.set("actor", actor);
      if (action) params.set("action", action);
      if (decision) params.set("decision", decision);

      const data = await api<{ audit_logs: AuditLog[] }>(`/api/v1/audit/logs?${params}`, { token });
      setLogs(data.audit_logs ?? []);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to load audit logs");
      setLogs([]);
    } finally {
      setLoading(false);
    }
  }, [token, actor, action, decision]);

  useEffect(() => {
    if (token) fetchLogs();
  }, [token, fetchLogs]);

  return (
    <>
      <PageHeader
        title="Audit Logs"
        subtitle="Immutable audit trail — search, filter, and timeline view."
      />

      <Card style={{ marginBottom: "1rem" }}>
        <div
          style={{
            display: "grid",
            gridTemplateColumns: "repeat(auto-fill, minmax(160px, 1fr))",
            gap: "0.75rem",
            alignItems: "end",
          }}
        >
          <div>
            <label style={labelStyle}>Actor</label>
            <input value={actor} onChange={(e) => setActor(e.target.value)} style={fieldStyle} placeholder="email" />
          </div>
          <div>
            <label style={labelStyle}>Action</label>
            <select value={action} onChange={(e) => setAction(e.target.value)} style={fieldStyle}>
              {ACTIONS.map((a) => (
                <option key={a || "all"} value={a}>
                  {a || "All actions"}
                </option>
              ))}
            </select>
          </div>
          <div>
            <label style={labelStyle}>Decision</label>
            <input value={decision} onChange={(e) => setDecision(e.target.value)} style={fieldStyle} placeholder="allow / deny" />
          </div>
          <button type="button" onClick={fetchLogs} disabled={loading || !token} style={btnPrimary(loading || !token)}>
            {loading ? "Searching…" : "Search"}
          </button>
          <div style={{ display: "flex", gap: "0.5rem" }}>
            <button
              type="button"
              onClick={() => setView("timeline")}
              style={tabStyle(view === "timeline")}
            >
              Timeline
            </button>
            <button type="button" onClick={() => setView("table")} style={tabStyle(view === "table")}>
              Table
            </button>
          </div>
        </div>
      </Card>

      {error && (
        <p style={{ color: "var(--deny)", marginBottom: "1rem" }} role="alert">
          {error}
        </p>
      )}

      {view === "timeline" ? (
        <div style={{ position: "relative", paddingLeft: "1.5rem" }}>
          <div
            style={{
              position: "absolute",
              left: 6,
              top: 0,
              bottom: 0,
              width: 2,
              background: "var(--border)",
            }}
          />
          {logs.length === 0 && !loading && (
            <p style={{ color: "var(--muted)" }}>No entries. Run actions in the playground first.</p>
          )}
          {logs.map((log) => (
            <Card key={log.id} style={{ marginBottom: "0.75rem", marginLeft: "0.5rem" }}>
              <div style={{ fontSize: "0.8125rem", color: "var(--muted)" }}>
                {new Date(log.timestamp).toLocaleString()}
              </div>
              <div style={{ fontWeight: 600, marginTop: 4 }}>
                <code style={{ color: "var(--accent)" }}>{log.action}</code>
                <span style={{ color: "var(--muted)", fontWeight: 400 }}> · {log.actor}</span>
              </div>
              <div style={{ fontSize: "0.875rem", marginTop: 4 }}>{log.resource}</div>
              <div style={{ display: "flex", gap: "0.5rem", marginTop: 8, flexWrap: "wrap" }}>
                {log.decision && (
                  <Badge variant={log.decision.includes("deny") ? "deny" : "default"}>{log.decision}</Badge>
                )}
                {log.policy && <Badge>{log.policy}</Badge>}
                <span style={{ fontSize: "0.75rem", color: "var(--muted)", fontFamily: "var(--mono)" }}>
                  {log.request_id}
                </span>
              </div>
            </Card>
          ))}
        </div>
      ) : (
        <Card style={{ padding: 0, overflow: "auto" }}>
          <table style={{ width: "100%", borderCollapse: "collapse", fontSize: "0.875rem" }}>
            <thead>
              <tr style={{ background: "var(--surface-2)", textAlign: "left" }}>
                {["Timestamp", "Actor", "Action", "Resource", "Decision", "Policy"].map((h) => (
                  <th key={h} style={{ padding: "0.75rem" }}>
                    {h}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody>
              {logs.map((log) => (
                <tr key={log.id} style={{ borderTop: "1px solid var(--border)" }}>
                  <td style={{ padding: "0.75rem", whiteSpace: "nowrap" }}>{new Date(log.timestamp).toLocaleString()}</td>
                  <td style={{ padding: "0.75rem" }}>{log.actor}</td>
                  <td style={{ padding: "0.75rem" }}>
                    <code>{log.action}</code>
                  </td>
                  <td style={{ padding: "0.75rem" }}>{log.resource}</td>
                  <td style={{ padding: "0.75rem" }}>{log.decision ?? "—"}</td>
                  <td style={{ padding: "0.75rem" }}>{log.policy ?? "—"}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </Card>
      )}
    </>
  );
}

function tabStyle(active: boolean): React.CSSProperties {
  return {
    padding: "0.4375rem 0.875rem",
    background: active ? "var(--accent)" : "var(--surface-2)",
    border: "1px solid var(--border)",
    borderRadius: 6,
    color: active ? "#fff" : "var(--text)",
    fontSize: "0.875rem",
  };
}
