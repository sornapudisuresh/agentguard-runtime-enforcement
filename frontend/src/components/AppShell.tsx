"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import type { ReactNode } from "react";
import { useAuth } from "../lib/auth-context";
import { LoginBar } from "./LoginBar";

const NAV: { href: string; label: string; icon: string; external?: boolean }[] = [
  { href: "/", label: "Dashboard", icon: "◫" },
  { href: "/playground", label: "Agent Playground", icon: "▶" },
  { href: "/policies", label: "Policy Explorer", icon: "⬡" },
  { href: "/approvals", label: "Approval Queue", icon: "☑" },
  { href: "/audit", label: "Audit Logs", icon: "☰" },
  { href: "/vault", label: "Credential Vault", icon: "🔐" },
  { href: "http://localhost:3002", label: "Grafana", icon: "📊", external: true },
];

export function AppShell({ children }: { children: ReactNode }) {
  const pathname = usePathname();
  const { user } = useAuth();

  return (
    <div style={{ display: "flex", minHeight: "100vh" }}>
      <aside
        style={{
          width: 240,
          background: "var(--surface)",
          borderRight: "1px solid var(--border)",
          padding: "1.25rem 0",
          flexShrink: 0,
        }}
      >
        <div style={{ padding: "0 1.25rem 1.5rem" }}>
          <Link href="/" style={{ textDecoration: "none", color: "var(--text)" }}>
            <div style={{ fontWeight: 700, fontSize: "1.125rem" }}>AgentGuard</div>
            <div style={{ fontSize: "0.75rem", color: "var(--muted)", marginTop: 2 }}>
              Runtime Enforcement
            </div>
          </Link>
        </div>
        <nav>
          {NAV.map((item) => {
            const active = !item.external && (pathname === item.href || (item.href !== "/" && pathname.startsWith(item.href)));
            const style = {
              display: "flex",
              alignItems: "center",
              gap: "0.625rem",
              padding: "0.625rem 1.25rem",
              color: active ? "var(--text)" : "var(--muted)",
              background: active ? "var(--surface-2)" : "transparent",
              borderLeft: active ? "3px solid var(--accent)" : "3px solid transparent",
              textDecoration: "none",
              fontSize: "0.9375rem",
              fontWeight: active ? 600 : 400,
            };
            if (item.external) {
              return (
                <a key={item.href} href={item.href} target="_blank" rel="noopener noreferrer" style={style}>
                  <span style={{ opacity: 0.7, fontSize: "0.875rem" }}>{item.icon}</span>
                  {item.label}
                </a>
              );
            }
            return (
              <Link key={item.href} href={item.href} style={style}>
                <span style={{ opacity: 0.7, fontSize: "0.875rem" }}>{item.icon}</span>
                {item.label}
              </Link>
            );
          })}
        </nav>
        {user && (
          <div
            style={{
              margin: "1.5rem 1.25rem 0",
              padding: "0.75rem",
              background: "var(--surface-2)",
              borderRadius: "var(--radius)",
              fontSize: "0.8125rem",
            }}
          >
            <div style={{ color: "var(--muted)" }}>Signed in</div>
            <div style={{ fontWeight: 500 }}>{user.email}</div>
            <div style={{ color: "var(--muted)", marginTop: 4 }}>{user.roles.join(", ")}</div>
          </div>
        )}
      </aside>
      <div style={{ flex: 1, display: "flex", flexDirection: "column", minWidth: 0 }}>
        <LoginBar />
        <main style={{ flex: 1, padding: "1.5rem 2rem", overflow: "auto" }}>{children}</main>
      </div>
    </div>
  );
}
