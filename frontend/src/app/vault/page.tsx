"use client";

import { useCallback, useEffect, useState } from "react";
import { api } from "../../lib/api";
import { useAuth } from "../../lib/auth-context";
import { Badge, btnPrimary, Card, fieldStyle, labelStyle, PageHeader } from "../../components/ui";

type Credential = {
  id: string;
  name: string;
  type: string;
  prefix: string;
  status: string;
  version: number;
  usage_count: number;
};

export default function VaultPage() {
  const { token, hasRole } = useAuth();
  const [credentials, setCredentials] = useState<Credential[]>([]);
  const [name, setName] = useState("demo-secret");
  const [type, setType] = useState("secret");
  const [revealed, setRevealed] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [busyId, setBusyId] = useState<string | null>(null);

  const isAdmin = hasRole("Admin");

  const load = useCallback(async () => {
    if (!token || !isAdmin) return;
    setLoading(true);
    try {
      const data = await api<{ credentials: Credential[] }>("/api/v1/credentials", { token });
      setCredentials(data.credentials ?? []);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to load credentials");
    } finally {
      setLoading(false);
    }
  }, [token, isAdmin]);

  useEffect(() => {
    load();
  }, [load]);

  async function createSecret() {
    if (!token) return;
    setError(null);
    try {
      const data = await api<{ credential: Credential; value: string }>("/api/v1/credentials", {
        method: "POST",
        token,
        body: { name, type, organization_slug: "acme" },
      });
      setRevealed(data.value);
      await load();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Create failed");
    }
  }

  async function rotateSecret(id: string) {
    if (!token) return;
    setBusyId(id);
    setError(null);
    try {
      const data = await api<{ credential: Credential; value: string }>(`/api/v1/credentials/${id}/rotate`, {
        method: "POST",
        token,
      });
      setRevealed(data.value);
      await load();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Rotate failed");
    } finally {
      setBusyId(null);
    }
  }

  return (
    <>
      <PageHeader
        title="Credential Vault"
        subtitle="Create and rotate encrypted secrets. Values shown once on create/rotate."
      />

      {!isAdmin && token && (
        <Card style={{ marginBottom: "1rem", borderColor: "var(--pending)" }}>
          Admin role required for credential management.
        </Card>
      )}

      {error && (
        <p style={{ color: "var(--deny)", marginBottom: "1rem" }} role="alert">
          {error}
        </p>
      )}

      <div style={{ display: "grid", gridTemplateColumns: "1fr 1fr", gap: "1.5rem", marginBottom: "1.5rem" }}>
        <Card>
          <h2 style={{ margin: "0 0 1rem", fontSize: "1.125rem" }}>Create Secret</h2>
          <div style={{ marginBottom: "0.75rem" }}>
            <label style={labelStyle}>Name</label>
            <input value={name} onChange={(e) => setName(e.target.value)} style={fieldStyle} />
          </div>
          <div style={{ marginBottom: "1rem" }}>
            <label style={labelStyle}>Type</label>
            <select value={type} onChange={(e) => setType(e.target.value)} style={fieldStyle}>
              <option value="secret">secret (ags_)</option>
              <option value="api_key">api_key (agk_)</option>
              <option value="service_credential">service_credential (agsc_)</option>
            </select>
          </div>
          <button type="button" onClick={createSecret} disabled={!isAdmin} style={btnPrimary(!isAdmin)}>
            Create Secret
          </button>
        </Card>

        {revealed && (
          <Card style={{ borderColor: "var(--allow)" }}>
            <h2 style={{ margin: "0 0 0.5rem", fontSize: "1.125rem", color: "var(--allow)" }}>
              Secret value (copy now)
            </h2>
            <pre
              style={{
                margin: 0,
                padding: "0.75rem",
                background: "var(--bg)",
                borderRadius: 6,
                fontSize: "0.8125rem",
                wordBreak: "break-all",
              }}
            >
              {revealed}
            </pre>
            <button
              type="button"
              onClick={() => setRevealed(null)}
              style={{ marginTop: "0.75rem", fontSize: "0.875rem", color: "var(--muted)", background: "none", border: "none" }}
            >
              Dismiss
            </button>
          </Card>
        )}
      </div>

      <Card>
        <h2 style={{ margin: "0 0 1rem", fontSize: "1.125rem" }}>Stored Credentials</h2>
        {loading ? (
          <p style={{ color: "var(--muted)" }}>Loading…</p>
        ) : credentials.length === 0 ? (
          <p style={{ color: "var(--muted)" }}>No credentials yet.</p>
        ) : (
          <div style={{ display: "flex", flexDirection: "column", gap: "0.625rem" }}>
            {credentials.map((c) => (
              <div
                key={c.id}
                style={{
                  display: "flex",
                  justifyContent: "space-between",
                  alignItems: "center",
                  padding: "0.875rem",
                  background: "var(--bg)",
                  borderRadius: 8,
                  border: "1px solid var(--border)",
                  flexWrap: "wrap",
                  gap: "0.5rem",
                }}
              >
                <div>
                  <div style={{ fontWeight: 600 }}>{c.name}</div>
                  <div style={{ fontSize: "0.8125rem", color: "var(--muted)" }}>
                    {c.prefix}… · v{c.version} · {c.usage_count} uses
                  </div>
                </div>
                <div style={{ display: "flex", gap: "0.5rem", alignItems: "center" }}>
                  <Badge variant={c.status === "active" ? "allow" : "default"}>{c.status}</Badge>
                  {c.status === "active" && (
                    <button
                      type="button"
                      disabled={!isAdmin || busyId === c.id}
                      onClick={() => rotateSecret(c.id)}
                      style={{
                        padding: "0.375rem 0.75rem",
                        background: "var(--surface-2)",
                        border: "1px solid var(--border)",
                        borderRadius: 6,
                        color: "var(--text)",
                        fontSize: "0.875rem",
                      }}
                    >
                      {busyId === c.id ? "…" : "Rotate Secret"}
                    </button>
                  )}
                </div>
              </div>
            ))}
          </div>
        )}
      </Card>
    </>
  );
}
