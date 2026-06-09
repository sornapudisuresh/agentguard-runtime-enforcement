"use client";

import { useState, type CSSProperties } from "react";
import { useAuth } from "../lib/auth-context";

const DEMO_USERS = [
  { label: "Admin", email: "admin@acme.com" },
  { label: "Doctor", email: "doctor@acme.com" },
  { label: "Agent", email: "agent@acme.com" },
  { label: "Approver", email: "approver@acme.com" },
] as const;

const DEMO_PASSWORD = "demopass";

export function LoginBar() {
  const { token, user, login, logout } = useAuth();
  const [email, setEmail] = useState("admin@acme.com");
  const [password, setPassword] = useState(DEMO_PASSWORD);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function handleLogin(e?: React.FormEvent, asEmail?: string) {
    e?.preventDefault();
    setBusy(true);
    setError(null);
    const loginEmail = asEmail ?? email;
    try {
      await login(loginEmail, password);
      setEmail(loginEmail);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Login failed");
    } finally {
      setBusy(false);
    }
  }

  if (token && user) {
    return (
      <header
        style={{
          padding: "0.5rem 2rem",
          borderBottom: "1px solid var(--border)",
          background: "var(--surface)",
          display: "flex",
          justifyContent: "flex-end",
          alignItems: "center",
          gap: "1rem",
          fontSize: "0.875rem",
        }}
      >
        <span style={{ color: "var(--muted)" }}>
          {user.email} · {user.roles.join(", ")}
        </span>
        <button
          type="button"
          onClick={logout}
          style={{
            padding: "0.375rem 0.875rem",
            background: "transparent",
            border: "1px solid var(--border)",
            borderRadius: 6,
            color: "var(--text)",
          }}
        >
          Sign out
        </button>
      </header>
    );
  }

  return (
    <header
      style={{
        padding: "0.75rem 2rem",
        borderBottom: "1px solid var(--border)",
        background: "var(--surface)",
      }}
    >
      <form
        onSubmit={handleLogin}
        style={{ display: "flex", gap: "0.5rem", alignItems: "center", flexWrap: "wrap" }}
      >
        <span style={{ fontSize: "0.875rem", color: "var(--muted)", marginRight: "0.25rem" }}>
          Demo login (org: acme · password: {DEMO_PASSWORD})
        </span>
        {DEMO_USERS.map((u) => (
          <button
            key={u.email}
            type="button"
            disabled={busy}
            onClick={() => handleLogin(undefined, u.email)}
            style={demoBtnStyle}
          >
            {u.label}
          </button>
        ))}
        <span style={{ color: "var(--border)", margin: "0 0.25rem" }}>|</span>
        <input
          value={email}
          onChange={(e) => setEmail(e.target.value)}
          placeholder="Email"
          style={inputStyle}
        />
        <input
          type="password"
          value={password}
          onChange={(e) => setPassword(e.target.value)}
          placeholder="Password"
          style={inputStyle}
        />
        <button
          type="submit"
          disabled={busy}
          style={{
            padding: "0.4375rem 1rem",
            background: "var(--accent)",
            border: "none",
            borderRadius: 6,
            color: "#fff",
            fontWeight: 600,
          }}
        >
          {busy ? "…" : "Login"}
        </button>
        {error && <span style={{ color: "var(--deny)", fontSize: "0.875rem" }}>{error}</span>}
      </form>
    </header>
  );
}

const inputStyle: CSSProperties = {
  padding: "0.4375rem 0.625rem",
  background: "var(--bg)",
  border: "1px solid var(--border)",
  borderRadius: 6,
  color: "var(--text)",
  width: 160,
};

const demoBtnStyle: CSSProperties = {
  padding: "0.35rem 0.65rem",
  background: "var(--surface-2)",
  border: "1px solid var(--border)",
  borderRadius: 6,
  color: "var(--text)",
  fontSize: "0.8125rem",
};
