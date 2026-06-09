import type { Metadata } from "next";
import "./globals.css";
import { AppShell } from "../components/AppShell";
import { AuthProvider } from "../lib/auth-context";

export const metadata: Metadata = {
  title: "AgentGuard",
  description: "Runtime Authorization and AI Agent Enforcement Platform",
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <body>
        <AuthProvider>
          <AppShell>{children}</AppShell>
        </AuthProvider>
      </body>
    </html>
  );
}
