"use client";

import * as React from "react";
import { MenuIcon } from "lucide-react";
import { AppSidebar } from "@/components/layout/app-sidebar";
import { TopHeader } from "@/components/layout/top-header";
import { CommandMenu } from "@/components/command-menu";
import { Button } from "@/components/ui/button";
import { cn } from "cn";
import type { TeamRecord } from "@/lib/api";

export function AppShell({
  children,
  email,
  team,
  teamName,
  teams,
  onSwitchTeam,
  onSignOut,
}: {
  children: React.ReactNode;
  email?: string;
  team?: string;
  teamName?: string;
  teams?: TeamRecord[];
  onSwitchTeam?: (slug: string) => void;
  onSignOut?: () => void;
}) {
  const [commandOpen, setCommandOpen] = React.useState(false);
  const [mobileNavOpen, setMobileNavOpen] = React.useState(false);

  return (
    <div className="flex min-h-screen bg-canvas text-foreground">
      <AppSidebar
        onSearchOpen={() => setCommandOpen(true)}
        className="hidden md:flex"
      />

      {mobileNavOpen ? (
        <div className="fixed inset-0 z-40 md:hidden">
          <button
            type="button"
            className="absolute inset-0 bg-foreground/20"
            aria-label="Close navigation"
            onClick={() => setMobileNavOpen(false)}
          />
          <AppSidebar
            onSearchOpen={() => {
              setMobileNavOpen(false);
              setCommandOpen(true);
            }}
            className="relative z-50 h-full border-r border-sidebar-border"
          />
        </div>
      ) : null}

      <div className="flex min-w-0 flex-1 flex-col">
        <div className="flex items-center gap-2 border-b border-border px-3 py-2 md:hidden">
          <Button
            variant="ghost"
            size="icon-sm"
            aria-label="Open navigation"
            onClick={() => setMobileNavOpen(true)}
          >
            <MenuIcon />
          </Button>
          <p className="text-sm font-medium">Cloud with Baks</p>
          {team ? (
            <span className="ml-auto truncate font-mono text-[11px] text-muted-foreground">
              {teamName || team}
            </span>
          ) : null}
        </div>

        <div className="flex min-h-0 flex-1 flex-col p-3 sm:p-4 md:p-5">
          <div
            className={cn(
              "flex min-h-0 flex-1 flex-col overflow-hidden rounded-xl bg-card text-card-foreground ring-1 ring-foreground/10",
            )}
          >
            <TopHeader
              email={email}
              team={team}
              teamName={teamName}
              teams={teams}
              onSwitchTeam={onSwitchTeam}
              onSignOut={onSignOut}
            />
            <main
              id="main-content"
              aria-label="Dashboard content"
              className="min-h-0 flex-1 overflow-y-auto px-4 py-5 sm:px-6"
            >
              {children}
            </main>
          </div>
        </div>
      </div>

      <CommandMenu open={commandOpen} onOpenChange={setCommandOpen} />
    </div>
  );
}
