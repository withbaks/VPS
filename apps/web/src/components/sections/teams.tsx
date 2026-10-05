"use client";

import { UserPlusIcon, UsersIcon } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Combobox } from "@/components/ui/combobox";
import { EmptyState } from "@/components/ui/empty-state";
import { useDashboard } from "@/components/dashboard/provider";
import { PageHeader } from "@/components/layout/page-header";

const fieldClass =
  "h-8 w-full rounded-md border border-hairline-strong bg-card px-2.5 text-sm text-foreground outline-none focus-visible:ring-[3px] focus-visible:ring-ring/40";

export function TeamsSection() {
  const {
    authUser,
    currentTeam,
    members,
    loginEmail,
    setLoginEmail,
    loginName,
    setLoginName,
    inviteEmail,
    setInviteEmail,
    newTeamName,
    setNewTeamName,
    teamBusy,
    teams,
    status,
    handleDevLogin,
    handleSwitchTeam,
    handleInviteMember,
    handleCreateTeam,
    handleLogout,
    getStoredToken,
  } = useDashboard();

  return (
    <div className="animate-rise space-y-4">
      <PageHeader
        title="Teams"
        description="Members and roles. Apps and data stay scoped to the active team."
        badge={
          <Badge variant="outline" className="rounded-sm font-mono text-[11px]">
            {authUser
              ? `${authUser.email} · ${currentTeam || "no team"}`
              : "signed out"}
          </Badge>
        }
      />

      <div className="grid min-w-0 gap-4 md:grid-cols-2">
        <section className="glass-panel overflow-hidden rounded-xl">
          <div className="border-b border-hairline px-3 py-2.5">
            <h2 className="text-sm font-semibold text-foreground">Session</h2>
            <p className="mt-0.5 text-xs text-muted-foreground">
              Sign in with any email and name for this browser.
            </p>
          </div>
          <div className="space-y-2 px-3 py-3">
            <div className="grid gap-2 sm:grid-cols-2">
              <div className="space-y-1">
                <label
                  htmlFor="team-login-email"
                  className="text-xs font-medium text-muted-foreground"
                >
                  Email
                </label>
                <input
                  id="team-login-email"
                  value={loginEmail}
                  onChange={(e) => setLoginEmail(e.target.value)}
                  className={`${fieldClass} font-mono`}
                  placeholder="you@example.com"
                />
              </div>
              <div className="space-y-1">
                <label
                  htmlFor="team-login-name"
                  className="text-xs font-medium text-muted-foreground"
                >
                  Name
                </label>
                <input
                  id="team-login-name"
                  value={loginName}
                  onChange={(e) => setLoginName(e.target.value)}
                  className={fieldClass}
                  placeholder="You"
                />
              </div>
            </div>
            <div className="flex flex-wrap gap-2">
              <Button
                size="sm"
                disabled={teamBusy || !loginEmail.trim() || !loginName.trim()}
                onClick={() => void handleDevLogin()}
              >
                {teamBusy ? "…" : "Sign in"}
              </Button>
              {authUser ? (
                <Button size="sm" variant="outline" onClick={handleLogout}>
                  Sign out
                </Button>
              ) : null}
            </div>
            <p className="font-mono text-[11px] text-muted-foreground">
              token {getStoredToken() ? "stored" : "none"}
              {status?.auth?.defaultToken ? " · default available" : ""}
            </p>
          </div>
        </section>

        <section className="glass-panel overflow-hidden rounded-xl">
          <div className="border-b border-hairline px-3 py-2.5">
            <h2 className="text-sm font-semibold text-foreground">Active team</h2>
            <p className="mt-0.5 text-xs text-muted-foreground">
              Switch scope or create another team.
            </p>
          </div>
          <div className="space-y-2 px-3 py-3">
            <div className="space-y-1">
              <label
                htmlFor="active-team"
                className="text-xs font-medium text-muted-foreground"
              >
                Team
              </label>
              <Combobox
                options={teams.map(
                  (t: {
                    id: string;
                    slug: string;
                    name: string;
                    role?: string;
                  }) => ({
                    value: t.slug,
                    label: t.name,
                    description: `${t.slug}${t.role ? ` · ${t.role}` : ""}`,
                  }),
                )}
                value={currentTeam || undefined}
                onValueChange={(slug) => void handleSwitchTeam(slug)}
                disabled={teamBusy || teams.length === 0}
                placeholder="Select team"
                searchPlaceholder="Search teams…"
                emptyText="No teams found."
                aria-label="Active team"
              />
            </div>
            <div className="flex flex-wrap gap-2">
              <label htmlFor="new-team-name" className="sr-only">
                New team name
              </label>
              <input
                id="new-team-name"
                value={newTeamName}
                onChange={(e) => setNewTeamName(e.target.value)}
                className={`min-w-[10rem] flex-1 ${fieldClass}`}
                placeholder="New team name"
              />
              <Button
                size="sm"
                variant="outline"
                disabled={teamBusy || !newTeamName.trim()}
                onClick={() => void handleCreateTeam()}
              >
                Create
              </Button>
            </div>
          </div>
        </section>

        <section className="glass-panel overflow-hidden rounded-xl md:col-span-2">
          <div className="flex flex-wrap items-center justify-between gap-2 border-b border-hairline px-3 py-2.5">
            <div>
              <h2 className="text-sm font-semibold text-foreground">Members</h2>
              <p className="mt-0.5 text-xs text-muted-foreground">
                People on {currentTeam || "this team"}.
              </p>
            </div>
            <UsersIcon
              aria-hidden="true"
              className="size-3.5 text-muted-foreground"
            />
          </div>

          <div className="grid min-w-0 gap-0 md:grid-cols-[1.2fr_1fr]">
            <ul className="divide-y divide-hairline">
              {members.length === 0 ? (
                <li>
                  <EmptyState
                    compact
                    icon={UsersIcon}
                    title="No members yet"
                    description="Invite someone with the form on the right."
                  />
                </li>
              ) : (
                members.map((m) => (
                    <li
                      key={m.userId}
                      className="flex items-center justify-between gap-2 px-3 py-2.5"
                    >
                      <div className="min-w-0">
                        <p className="truncate text-sm font-medium text-foreground">
                          {m.name || m.email || m.userId}
                        </p>
                        <p className="truncate font-mono text-[11px] text-muted-foreground">
                          {m.email || "no email"}
                        </p>
                      </div>
                      <Badge
                        variant="outline"
                        className="shrink-0 rounded-sm capitalize"
                      >
                        {m.role}
                      </Badge>
                    </li>
                  ))
              )}
            </ul>

            <div className="border-t border-hairline px-3 py-3 lg:border-l lg:border-t-0">
              <div className="mb-2 flex items-center gap-1.5">
                <UserPlusIcon
                  aria-hidden="true"
                  className="size-3.5 text-muted-foreground"
                />
                <h3 className="text-sm font-semibold text-foreground">Invite</h3>
              </div>
              <div className="flex flex-wrap gap-2">
                <label htmlFor="invite-email" className="sr-only">
                  Invite email
                </label>
                <input
                  id="invite-email"
                  value={inviteEmail}
                  onChange={(e) => setInviteEmail(e.target.value)}
                  className={`min-w-[12rem] flex-1 ${fieldClass} font-mono`}
                  placeholder="teammate@example.com"
                />
                <Button
                  size="sm"
                  disabled={teamBusy || !inviteEmail.trim() || !currentTeam}
                  onClick={() => void handleInviteMember()}
                >
                  Add
                </Button>
              </div>
              <p className="mt-2 text-xs leading-relaxed text-muted-foreground">
                Creates the user if needed. They sign in with the same email,
                then switch to this team.
              </p>
            </div>
          </div>
        </section>
      </div>
    </div>
  );
}
