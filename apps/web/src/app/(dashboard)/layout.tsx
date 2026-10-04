"use client";

import { AppShell } from "@/components/layout/app-shell";
import { DashboardProvider, useDashboard } from "@/components/dashboard/provider";

function ShellWithAuth({ children }: { children: React.ReactNode }) {
  const { authUser, currentTeam } = useDashboard();
  return (
    <AppShell email={authUser?.email} team={currentTeam || undefined}>
      {children}
    </AppShell>
  );
}

export default function DashboardLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <DashboardProvider>
      <ShellWithAuth>{children}</ShellWithAuth>
    </DashboardProvider>
  );
}
