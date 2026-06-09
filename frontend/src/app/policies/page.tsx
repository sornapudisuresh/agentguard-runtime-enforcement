"use client";

import { useState } from "react";
import { POLICIES } from "../../lib/policies";
import { Card, PageHeader } from "../../components/ui";

export default function PoliciesPage() {
  const [selected, setSelected] = useState(POLICIES[0].id);
  const policy = POLICIES.find((p) => p.id === selected) ?? POLICIES[0];

  return (
    <>
      <PageHeader
        title="Policy Explorer"
        subtitle="Browse Rego policies, rules, and source definitions loaded into OPA."
      />

      <div style={{ display: "grid", gridTemplateColumns: "280px 1fr", gap: "1.5rem", alignItems: "start" }}>
        <Card style={{ padding: 0, overflow: "hidden" }}>
          <div style={{ padding: "1rem", borderBottom: "1px solid var(--border)", fontWeight: 600 }}>
            Policies
          </div>
          {POLICIES.map((p) => (
            <button
              key={p.id}
              type="button"
              onClick={() => setSelected(p.id)}
              style={{
                display: "block",
                width: "100%",
                textAlign: "left",
                padding: "0.875rem 1rem",
                background: selected === p.id ? "var(--surface-2)" : "transparent",
                border: "none",
                borderBottom: "1px solid var(--border)",
                color: selected === p.id ? "var(--text)" : "var(--muted)",
                cursor: "pointer",
              }}
            >
              <div style={{ fontWeight: 500 }}>{p.name}</div>
              <div style={{ fontSize: "0.8125rem", marginTop: 2 }}>package {p.package}</div>
            </button>
          ))}
        </Card>

        <div style={{ display: "flex", flexDirection: "column", gap: "1rem" }}>
          <Card>
            <h2 style={{ margin: "0 0 0.5rem", fontSize: "1.25rem" }}>{policy.name}</h2>
            <p style={{ color: "var(--muted)", margin: "0 0 1rem" }}>{policy.description}</p>
            <h3 style={{ fontSize: "0.875rem", textTransform: "uppercase", color: "var(--muted)", margin: "0 0 0.5rem" }}>
              Rules
            </h3>
            <ul style={{ margin: 0, paddingLeft: "1.25rem", color: "var(--text)" }}>
              {policy.rules.map((rule) => (
                <li key={rule} style={{ marginBottom: "0.375rem", fontSize: "0.9375rem" }}>
                  {rule}
                </li>
              ))}
            </ul>
          </Card>

          <Card>
            <h3 style={{ margin: "0 0 0.75rem", fontSize: "1rem" }}>Rego Viewer</h3>
            <pre
              style={{
                margin: 0,
                padding: "1rem",
                background: "var(--bg)",
                border: "1px solid var(--border)",
                borderRadius: 6,
                fontSize: "0.8125rem",
                lineHeight: 1.55,
                overflow: "auto",
                maxHeight: 480,
                color: "#a5d6ff",
              }}
            >
              {policy.rego}
            </pre>
          </Card>
        </div>
      </div>
    </>
  );
}
