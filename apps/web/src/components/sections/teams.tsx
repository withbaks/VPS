"use client";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { useDashboard } from "@/components/dashboard/provider";
import { PageHeader } from "@/components/layout/page-header";

export function TeamsSection() {
  const {
    authUser, currentTeam, members, loginEmail, setLoginEmail, loginName, setLoginName, inviteEmail, setInviteEmail, newTeamName, setNewTeamName, teamBusy, teams, status, handleDevLogin, handleSwitchTeam, handleInviteMember, handleCreateTeam, handleLogout, getStoredToken,
  } = useDashboard();

  return (
    <div className="animate-rise space-y-4">
      <PageHeader
        title="Teams"
        description="Multi-user access with owner/member roles. Apps, addons, and models stay scoped to the active team."
      />
          <div className="mb-4 flex justify-end"><Badge variant="outline" className="w-fit rounded-md font-mono text-[11px]">
              {authUser
                ? `${authUser.email} · ${currentTeam || "no team"}`
                : "signed out"}
            </Badge>
          </div>

          <div className="mt-5 grid gap-4 sm:grid-cols-2">
            <div className="space-y-3">
              <label className="block text-xs font-medium text-muted-foreground">
                Dev login (email + name)
              </label>
              <div className="flex flex-wrap gap-2">
                <input
                  value={loginEmail}
                  onChange={(e) => setLoginEmail(e.target.value)}
                  className="min-w-[12rem] flex-1 rounded-none border border-border bg-background px-3 py-2 font-mono text-sm"
                  placeholder="you@example.com"
                  aria-label="Email"
                />
                <input
                  value={loginName}
                  onChange={(e) => setLoginName(e.target.value)}
                  className="min-w-[8rem] flex-1 rounded-none border border-border bg-background px-3 py-2 font-mono text-sm"
                  placeholder="You"
                  aria-label="Name"
                />
                <Button
                  disabled={teamBusy || !loginEmail.trim() || !loginName.trim()}
                  onClick={() => void handleDevLogin()}
                  className="rounded-none"
                >
                  {teamBusy ? "..." : "Sign in"}
                </Button>
                {authUser ? (
                  <Button
                    variant="outline"
                    className="rounded-none"
                    onClick={handleLogout}
                  >
                    Sign out
                  </Button>
                ) : null}
              </div>
              <p className="font-mono text-[11px] text-muted-foreground">
                token {getStoredToken() ? "stored" : "none"} · default{" "}
                {status?.auth?.defaultToken ? "baks_dev_token_..." : "-"}
              </p>
            </div>

            <div className="space-y-3">
              <label className="block text-xs font-medium text-muted-foreground">
                Active team
              </label>
              <select
                value={currentTeam}
                onChange={(e) => void handleSwitchTeam(e.target.value)}
                className="w-full rounded-none border border-border bg-background px-3 py-2 font-mono text-sm"
                disabled={teamBusy || teams.length === 0}
              >
                {teams.length === 0 ? (
                  <option value="">No teams</option>
                ) : (
                  teams.map((t) => (
                    <option key={t.id} value={t.slug}>
                      {t.slug} · {t.role || "member"} · {t.name}
                    </option>
                  ))
                )}
              </select>
              <div className="flex flex-wrap gap-2">
                <input
                  value={newTeamName}
                  onChange={(e) => setNewTeamName(e.target.value)}
                  className="min-w-[10rem] flex-1 rounded-none border border-border bg-background px-3 py-2 text-sm"
                  placeholder="New team name"
                />
                <Button
                  variant="outline"
                  className="rounded-none"
                  disabled={teamBusy || !newTeamName.trim()}
                  onClick={() => void handleCreateTeam()}
                >
                  Create team
                </Button>
              </div>
            </div>
          </div>

          <div className="mt-5 grid gap-4 sm:grid-cols-2">
            <div>
              <h3 className="text-lg text-foreground">Members</h3>
              <ul className="mt-2 space-y-1 font-mono text-xs text-muted-foreground">
                {members.length === 0 ? (
                  <li>No members loaded</li>
                ) : (
                  members.map((m) => (
                    <li key={m.userId}>
                      {m.email} · {m.role}
                      {m.name ? ` · ${m.name}` : ""}
                    </li>
                  ))
                )}
              </ul>
            </div>
            <div className="space-y-2">
              <h3 className="text-lg text-foreground">Invite</h3>
              <div className="flex flex-wrap gap-2">
                <input
                  value={inviteEmail}
                  onChange={(e) => setInviteEmail(e.target.value)}
                  className="min-w-[12rem] flex-1 rounded-none border border-border bg-background px-3 py-2 font-mono text-sm"
                  placeholder="teammate@example.com"
                />
                <Button
                  className="rounded-none"
                  disabled={teamBusy || !inviteEmail.trim() || !currentTeam}
                  onClick={() => void handleInviteMember()}
                >
                  Add member
                </Button>
              </div>
              <p className="text-xs text-muted-foreground">
                Creates the user if needed (dev-friendly). They can{" "}
                <code className="font-mono">
                  baks login --email you@example.com --name You
                </code>{" "}
                and switch to this team.
              </p>
            </div>
          </div>
    </div>
  );
}
