"use client";

import { useRouter } from "next/navigation";
import { AppShell } from "@/components/layout/app-shell";
import { DashboardProvider, useDashboard } from "@/components/dashboard/provider";
import { LoginGate } from "@/components/dashboard/login-gate";
import { OnboardingGate } from "@/components/dashboard/onboarding-gate";
import { ToastProvider } from "@/components/ui/toast";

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
    mustChangePassword,
    loginEmail,
    setLoginEmail,
    loginName,
    setLoginName,
    loginPassword,
    setLoginPassword,
    handlePasswordLogin,
    handleRegister,
    handleCompleteOnboarding,
    teamBusy,
    loginError,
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
    return (
      <LoginGate
        email={loginEmail}
        name={loginName}
        password={loginPassword}
        onEmailChange={setLoginEmail}
        onNameChange={setLoginName}
        onPasswordChange={setLoginPassword}
        busy={teamBusy}
        error={
          loginError ||
          (state === "error"
            ? error || "Control plane unreachable. Run make bootstrap."
            : "")
        }
        onLogin={() => {
          void handlePasswordLogin().then((ok: boolean) => {
            if (ok) router.replace("/");
          });
        }}
        onRegister={() => {
          void handleRegister().then((ok: boolean) => {
            if (ok) router.replace("/");
          });
        }}
      />
    );
  }

  if (mustChangePassword) {
    return (
      <OnboardingGate
        email={authUser.email}
        initialName={authUser.name}
        requireName={!authUser.name || authUser.name === authUser.email.split("@")[0]}
        busy={teamBusy}
        error={loginError}
        onSubmit={async (payload) => {
          const ok = await handleCompleteOnboarding(payload);
          if (ok) router.replace("/");
          return ok;
        }}
      />
    );
  }

  const active = teams.find((t: { slug: string }) => t.slug === currentTeam);
  return (
    <AppShell
      email={authUser.email}
      team={currentTeam}
      teamName={active?.name}
      teams={teams}
      onSwitchTeam={(slug: string) => {
        void handleSwitchTeam(slug);
      }}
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
      <ToastProvider>
        <ShellWithAuth>{children}</ShellWithAuth>
      </ToastProvider>
    </DashboardProvider>
  );
}
