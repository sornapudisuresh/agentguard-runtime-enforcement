"use client";

import { useCallback, useEffect, useState } from "react";
import { api } from "../../lib/api";
import { useAuth } from "../../lib/auth-context";
import { Badge, btnDanger, btnSuccess, Card, PageHeader } from "../../components/ui";

type Refund = {
  id: string;
  agent: string;
  order_id: string;
  amount: number;
  status: string;
  needs_approval: boolean;
  created_at: string;
};

export default function ApprovalsPage() {
  const { token, hasRole } = useAuth();
  const [refunds, setRefunds] = useState<Refund[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [busyId, setBusyId] = useState<string | null>(null);

  const canDecide = hasRole("Approver");

  const load = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const data = await api<{ refunds: Refund[] }>("/api/v1/refunds?organization_slug=acme", {
        token: token ?? undefined,
      });
      setRefunds((data.refunds ?? []).filter((r) => r.status === "PENDING"));
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to load queue");
      setRefunds([]);
    } finally {
      setLoading(false);
    }
  }, [token]);

  useEffect(() => {
    load();
    const id = setInterval(load, 5000);
    return () => clearInterval(id);
  }, [load]);

  async function decide(id: string, approved: boolean) {
    if (!token || !canDecide) return;
    setBusyId(id);
    try {
      await api(`/api/v1/refunds/${id}/decide`, {
        method: "POST",
        token,
        body: { approved, comment: approved ? "Approved via UI" : "Rejected via UI" },
      });
      await load();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Decision failed");
    } finally {
      setBusyId(null);
    }
  }

  return (
    <>
      <PageHeader
        title="Approval Queue"
        subtitle="Pending refund requests awaiting human approver decision."
      />

      {!canDecide && token && (
        <Card style={{ marginBottom: "1rem", borderColor: "var(--pending)" }}>
          Signed in as non-approver. View queue read-only — sign in with an Approver role to act.
        </Card>
      )}

      {error && (
        <p style={{ color: "var(--deny)", marginBottom: "1rem" }} role="alert">
          {error}
        </p>
      )}

      <Card>
        <div style={{ display: "flex", justifyContent: "space-between", marginBottom: "1rem" }}>
          <span style={{ color: "var(--muted)", fontSize: "0.875rem" }}>
            {loading ? "Loading…" : `${refunds.length} pending`}
          </span>
          <button
            type="button"
            onClick={load}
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

        {refunds.length === 0 ? (
          <p style={{ color: "var(--muted)", margin: 0 }}>
            No pending approvals. Run the Agent Playground with amount &gt; 500 to create one.
          </p>
        ) : (
          <div style={{ display: "flex", flexDirection: "column", gap: "0.75rem" }}>
            {refunds.map((r) => (
              <div
                key={r.id}
                style={{
                  display: "flex",
                  justifyContent: "space-between",
                  alignItems: "center",
                  padding: "1rem",
                  background: "var(--bg)",
                  borderRadius: 8,
                  border: "1px solid var(--border)",
                  flexWrap: "wrap",
                  gap: "0.75rem",
                }}
              >
                <div>
                  <div style={{ fontWeight: 600 }}>
                    ${r.amount.toFixed(2)} · {r.agent}
                  </div>
                  <div style={{ fontSize: "0.8125rem", color: "var(--muted)" }}>
                    Order {r.order_id} · {new Date(r.created_at).toLocaleString()}
                  </div>
                </div>
                <div style={{ display: "flex", gap: "0.5rem", alignItems: "center" }}>
                  <Badge variant="pending">PENDING</Badge>
                  <button
                    type="button"
                    disabled={!canDecide || busyId === r.id}
                    onClick={() => decide(r.id, true)}
                    style={btnSuccess()}
                  >
                    Approve
                  </button>
                  <button
                    type="button"
                    disabled={!canDecide || busyId === r.id}
                    onClick={() => decide(r.id, false)}
                    style={btnDanger()}
                  >
                    Reject
                  </button>
                </div>
              </div>
            ))}
          </div>
        )}
      </Card>
    </>
  );
}
