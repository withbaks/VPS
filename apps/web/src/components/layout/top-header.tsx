"use client";

import { BellIcon, MoonIcon, SunIcon, UsersIcon } from "lucide-react";
import Link from "next/link";
import { useTheme } from "next-themes";
import { usePathname } from "next/navigation";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { breadcrumbsFor } from "@/components/layout/nav-config";
import type { TeamRecord } from "@/lib/api";

export function TopHeader({
  email,
  team,
  teamName,
  teams = [],
  onSwitchTeam,
  onSignOut,
}: {
  email?: string;
  team?: string;
  teamName?: string;
  teams?: TeamRecord[];
  onSwitchTeam?: (slug: string) => void;
  onSignOut?: () => void;
}) {
  const pathname = usePathname();
  const crumbs = breadcrumbsFor(pathname);
  const { resolvedTheme, setTheme } = useTheme();
  const teamLabel = teamName || team || "no team";

  return (
    <header className="flex h-12 shrink-0 items-center justify-between gap-3 border-b border-border px-4 sm:px-6">
      <nav aria-label="Breadcrumb" className="min-w-0">
        <ol className="flex flex-wrap items-center gap-1.5 text-sm">
          {crumbs.map((crumb, i) => (
            <li key={`${crumb.title}-${i}`} className="flex items-center gap-1.5">
              {i > 0 ? (
                <span className="text-muted-foreground">/</span>
              ) : null}
              <span
                className={
                  i === crumbs.length - 1
                    ? "font-medium text-foreground"
                    : "text-muted-foreground"
                }
              >
                {crumb.title}
              </span>
            </li>
          ))}
        </ol>
      </nav>

      <div className="flex items-center gap-1.5">
        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            <Button
              variant="outline"
              size="sm"
              className="rounded-none max-w-52"
              aria-label={`Current team ${teamLabel}. Open team switcher`}
            >
              <UsersIcon aria-hidden="true" className="size-3.5 shrink-0" />
              <span className="truncate font-mono text-[11px]">{teamLabel}</span>
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end" className="min-w-48">
            <DropdownMenuLabel>Team</DropdownMenuLabel>
            {teams.length === 0 ? (
              <DropdownMenuItem disabled>No teams loaded</DropdownMenuItem>
            ) : (
              teams.map((t) => (
                <DropdownMenuItem
                  key={t.id}
                  disabled={!onSwitchTeam || t.slug === team}
                  onClick={() => onSwitchTeam?.(t.slug)}
                >
                  <span className="font-mono text-xs">
                    {t.name}
                    {t.slug === team ? " · active" : ""}
                  </span>
                </DropdownMenuItem>
              ))
            )}
            <DropdownMenuSeparator />
            <DropdownMenuItem asChild>
              <Link href="/teams">Manage teams</Link>
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>

        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            <Button
              variant="ghost"
              size="icon-sm"
              aria-label="Notifications"
              title="Notifications"
            >
              <BellIcon aria-hidden="true" />
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end" className="min-w-56">
            <DropdownMenuLabel>Notifications</DropdownMenuLabel>
            <DropdownMenuItem disabled className="text-muted-foreground">
              No notifications yet
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>

        <Button
          variant="ghost"
          size="icon-sm"
          aria-label={
            resolvedTheme === "dark"
              ? "Switch to light theme"
              : "Switch to dark theme"
          }
          onClick={() =>
            setTheme(resolvedTheme === "dark" ? "light" : "dark")
          }
        >
          <SunIcon className="dark:hidden" aria-hidden="true" />
          <MoonIcon className="hidden dark:block" aria-hidden="true" />
        </Button>
        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            <Button
              variant="outline"
              size="sm"
              className="rounded-none max-w-44"
              aria-label={
                email
                  ? `Account menu for ${email}${team ? `, team ${team}` : ""}`
                  : "Account menu"
              }
            >
              <span className="truncate font-mono text-[11px]">
                {email || "signed out"}
              </span>
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end" className="min-w-52">
            <DropdownMenuLabel>Account</DropdownMenuLabel>
            <div className="px-2 py-1.5 text-xs text-muted-foreground">
              <div className="truncate font-mono text-foreground">
                {email || "not signed in"}
              </div>
              <div className="mt-0.5 truncate">
                Team: {teamLabel}
              </div>
            </div>
            <DropdownMenuSeparator />
            <DropdownMenuItem asChild>
              <Link href="/teams">Teams</Link>
            </DropdownMenuItem>
            <DropdownMenuItem
              onClick={() =>
                setTheme(resolvedTheme === "dark" ? "light" : "dark")
              }
            >
              {resolvedTheme === "dark"
                ? "Switch to light theme"
                : "Switch to dark theme"}
            </DropdownMenuItem>
            {onSignOut ? (
              <>
                <DropdownMenuSeparator />
                <DropdownMenuItem onClick={onSignOut}>
                  Sign out
                </DropdownMenuItem>
              </>
            ) : null}
          </DropdownMenuContent>
        </DropdownMenu>
      </div>
    </header>
  );
}
