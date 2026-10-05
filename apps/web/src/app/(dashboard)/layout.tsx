"use client";

import { useRouter } from "next/navigation";
import { AppShell } from "@/components/layout/app-shell";
import { DashboardProvider, useDashboard } from "@/components/dashboard/provider";
import { LoginGate } from "@/components/dashboard/login-gate";

function ShellWithAuth({ children }: { children: React.ReactNode }) {
  const router = useRouter();
  const {
    authUser,
    currentTeam,
    teams,
    handleSwitchTeam,
    handleLogout,
    sessionReady,
    needsLogin,
    loginEmail,
    setLoginEmail,
    loginName,
    setLoginName,
    handleDevLogin,
    teamBusy,
    loginError,
    getStoredEmail,
    state,
    error,
  } = useDashboard();

  if (!sessionReady) {
    return (
      <div className="atmosphere-glow flex h-dvh items-center justify-center overflow-y-auto px-4 text-foreground">
        <p className="text-sm text-muted-foreground" role="status">
          Checking session...
        </p>
      </div>
    );
  }

  if (needsLogin || !authUser) {
    const remembered = getStoredEmail?.() || "";
    return (
      <LoginGate
        email={loginEmail}
        name={loginName}
        onEmailChange={setLoginEmail}
        onNameChange={setLoginName}
        busy={teamBusy}
        error={
          loginError ||
          (state === "error"
            ? error || "Control plane unreachable. Run make bootstrap."
            : "")
        }
        storedEmail={remembered || undefined}
        onContinueAsStored={
          remembered
            ? () => {
                void handleDevLogin({
                  email: remembered,
                  name: loginName.trim() || remembered.split("@")[0] || "You",
                }).then((ok: boolean) => {
                  if (ok) router.replace("/");
                });
              }
            : undefined
        }
        onContinue={() => {
          void handleDevLogin().then((ok: boolean) => {
            if (ok) router.replace("/");
          });
        }}
      />
    );
  }

  const active = teams.find((t: { slug: string }) => t.slug === currentTeam);
  return (
    <AppShell
      email={authUser?.email}
      team={currentTeam || undefined}
      teamName={active?.name || currentTeam || undefined}
      teams={teams}
      onSwitchTeam={(slug) => void handleSwitchTeam(slug)}
      onSignOut={handleLogout}
    >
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
