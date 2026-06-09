import type { ReactNode } from "react";

export function PageHeader({ title, subtitle }: { title: string; subtitle?: string }) {
  return (
    <header style={{ marginBottom: "1.5rem" }}>
      <h1 style={{ margin: 0, fontSize: "1.75rem", fontWeight: 700 }}>{title}</h1>
      {subtitle && (
        <p style={{ margin: "0.375rem 0 0", color: "var(--muted)", fontSize: "0.9375rem" }}>
          {subtitle}
        </p>
      )}
    </header>
  );
}

export function Card({ children, style }: { children: ReactNode; style?: React.CSSProperties }) {
  return (
    <div
      style={{
        background: "var(--surface)",
        border: "1px solid var(--border)",
        borderRadius: "var(--radius)",
        padding: "1.25rem",
        ...style,
      }}
    >
      {children}
    </div>
  );
}

export function StatCard({
  label,
  value,
  color,
}: {
  label: string;
  value: number | string;
  color?: string;
}) {
  return (
    <Card>
      <div style={{ fontSize: "0.8125rem", color: "var(--muted)", textTransform: "uppercase", letterSpacing: "0.04em" }}>
        {label}
      </div>
      <div style={{ fontSize: "2.25rem", fontWeight: 700, marginTop: "0.375rem", color: color ?? "var(--text)" }}>
        {value}
      </div>
    </Card>
  );
}

export function Badge({
  children,
  variant = "default",
}: {
  children: ReactNode;
  variant?: "allow" | "deny" | "pending" | "default";
}) {
  const colors = {
    allow: { bg: "rgba(34,197,94,0.15)", fg: "var(--allow)" },
    deny: { bg: "rgba(239,68,68,0.15)", fg: "var(--deny)" },
    pending: { bg: "rgba(245,158,11,0.15)", fg: "var(--pending)" },
    default: { bg: "var(--surface-2)", fg: "var(--muted)" },
  };
  const c = colors[variant];
  return (
    <span
      style={{
        display: "inline-block",
        padding: "0.25rem 0.625rem",
        borderRadius: 999,
        fontSize: "0.8125rem",
        fontWeight: 600,
        background: c.bg,
        color: c.fg,
      }}
    >
      {children}
    </span>
  );
}

export function btnPrimary(disabled?: boolean): React.CSSProperties {
  return {
    padding: "0.5rem 1.25rem",
    background: disabled ? "var(--border)" : "var(--accent)",
    border: "none",
    borderRadius: 6,
    color: "#fff",
    fontWeight: 600,
    cursor: disabled ? "not-allowed" : "pointer",
  };
}

export function btnDanger(): React.CSSProperties {
  return {
    padding: "0.4375rem 0.875rem",
    background: "transparent",
    border: "1px solid var(--deny)",
    borderRadius: 6,
    color: "var(--deny)",
    fontWeight: 600,
  };
}

export function btnSuccess(): React.CSSProperties {
  return {
    padding: "0.4375rem 0.875rem",
    background: "var(--allow)",
    border: "none",
    borderRadius: 6,
    color: "#fff",
    fontWeight: 600,
  };
}

export const fieldStyle: React.CSSProperties = {
  width: "100%",
  padding: "0.5rem 0.625rem",
  background: "var(--bg)",
  border: "1px solid var(--border)",
  borderRadius: 6,
  color: "var(--text)",
};

export const labelStyle: React.CSSProperties = {
  display: "block",
  fontSize: "0.75rem",
  fontWeight: 600,
  textTransform: "uppercase",
  letterSpacing: "0.04em",
  color: "var(--muted)",
  marginBottom: 4,
};
