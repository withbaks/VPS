"use client";

import {
  BellIcon,
  CheckIcon,
  ChevronDownIcon,
  MenuIcon,
  MonitorIcon,
  MoonIcon,
  PanelLeftCloseIcon,
  PanelLeftIcon,
  SearchIcon,
  SparklesIcon,
  SunIcon,
  UsersIcon,
} from "lucide-react";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { useTheme } from "next-themes";
import { Button } from "@/components/ui/button";
import { Combobox } from "@/components/ui/combobox";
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
import { cn } from "cn";

export function TopHeader({
  email,
  team,
  teamName,
  teams = [],
  onSwitchTeam,
  onSignOut,
  sidebarCollapsed = false,
  onToggleSidebar,
  onOpenMobileNav,
  onOpenSearch,
}: {
  email?: string;
  team?: string;
  teamName?: string;
  teams?: TeamRecord[];
  onSwitchTeam?: (slug: string) => void;
  onSignOut?: () => void;
  sidebarCollapsed?: boolean;
  onToggleSidebar?: () => void;
  onOpenMobileNav?: () => void;
  onOpenSearch?: () => void;
}) {
  const pathname = usePathname();
  const crumbs = breadcrumbsFor(pathname);
  const pageTitle = crumbs[crumbs.length - 1]?.title ?? "Dashboard";
  const { theme, setTheme } = useTheme();
  const teamLabel = teamName || team || "no team";
  const initials = (email || "B")
    .split("@")[0]
    .slice(0, 2)
    .toUpperCase();

  return (
    <header className="flex min-h-12 shrink-0 flex-wrap items-center gap-x-2 gap-y-2 border-b border-transparent bg-transparent px-4 py-2.5 sm:px-6">
      <div className="flex min-w-0 flex-1 items-center gap-2">
        {onOpenMobileNav ? (
          <Button
            type="button"
            variant="outline"
            size="icon-sm"
            className="shrink-0 border-hairline-strong md:hidden"
            aria-label="Open navigation"
            onClick={onOpenMobileNav}
          >
            <MenuIcon aria-hidden="true" />
          </Button>
        ) : null}

        {onToggleSidebar ? (
          <Button
            type="button"
            variant="outline"
            size="icon-sm"
            className="hidden shrink-0 border-hairline-strong md:inline-flex"
            aria-label={
              sidebarCollapsed ? "Expand navigation" : "Collapse navigation"
            }
            title={
              sidebarCollapsed ? "Expand navigation" : "Collapse navigation"
            }
            onClick={onToggleSidebar}
          >
            {sidebarCollapsed ? (
              <PanelLeftIcon aria-hidden="true" />
            ) : (
              <PanelLeftCloseIcon aria-hidden="true" />
            )}
          </Button>
        ) : null}

        {onOpenSearch ? (
          <Button
            type="button"
            variant="outline"
            size="icon-sm"
            className="shrink-0 border-hairline-strong md:hidden"
            aria-label="Open search"
            title="Search"
            onClick={onOpenSearch}
          >
            <SearchIcon aria-hidden="true" />
          </Button>
        ) : null}

        <nav aria-label="Breadcrumb" className="min-w-0">
          <ol className="flex items-center gap-1.5 text-sm">
            {crumbs.length > 1 ? (
              <>
                <li className="hidden text-muted-foreground sm:list-item">
                  {crumbs[0].title}
                </li>
                <li
                  className="hidden text-muted-foreground sm:list-item"
                  aria-hidden="true"
                >
                  /
                </li>
              </>
            ) : null}
            <li
              className="truncate font-medium text-foreground"
              aria-current="page"
            >
              {pageTitle}
            </li>
          </ol>
        </nav>
      </div>

      <div className="flex min-w-0 flex-wrap items-center justify-end">
        <div className="flex min-w-0 items-center gap-0.5 rounded-full border border-hairline/70 bg-card/55 p-0.5 backdrop-blur-xl dark:border-hairline/60 dark:bg-black/30">
          <Combobox
            options={teams.map((t) => ({
              value: t.slug,
              label: t.name,
              description: t.slug,
            }))}
            value={team || undefined}
            onValueChange={(slug) => onSwitchTeam?.(slug)}
            disabled={!onSwitchTeam || teams.length === 0}
            searchPlaceholder="Search teams…"
            emptyText="No teams found."
            aria-label={`Current team ${teamLabel}`}
            align="end"
            contentClassName="min-w-52"
            footer={
              <Button
                variant="ghost"
                size="sm"
                className="h-8 w-full justify-start rounded-md px-2 text-xs"
                asChild
              >
                <Link href="/teams">Manage teams</Link>
              </Button>
            }
            trigger={
              <Button
                type="button"
                variant="ghost"
                size="sm"
                role="combobox"
                className="hidden h-7 max-w-40 rounded-full text-foreground/70 hover:text-foreground sm:inline-flex"
                aria-label={`Current team ${teamLabel}. Open team switcher`}
              >
                <UsersIcon
                  aria-hidden="true"
                  className="size-3.5 shrink-0 opacity-50"
                />
                <span className="truncate text-[11px]">{teamLabel}</span>
                <ChevronDownIcon
                  aria-hidden="true"
                  className="size-3 opacity-50"
                />
              </Button>
            }
          />

          <span
            className="mx-0.5 hidden h-4 w-px bg-hairline sm:block"
            aria-hidden="true"
          />

          <div className="hidden items-center sm:flex">
            <DropdownMenu>
              <DropdownMenuTrigger asChild>
                <Button
                  variant="ghost"
                  size="icon-sm"
                  className="rounded-full text-foreground/55 hover:text-foreground"
                  aria-label="Notifications"
                  title="Notifications"
                >
                  <BellIcon aria-hidden="true" />
                </Button>
              </DropdownMenuTrigger>
              <DropdownMenuContent align="end" className="min-w-56">
                <DropdownMenuLabel>Notifications</DropdownMenuLabel>
                <div className="px-2.5 py-3 text-xs leading-relaxed text-muted-foreground">
                  No notifications yet. Deploy activity will show up here.
                </div>
              </DropdownMenuContent>
            </DropdownMenu>

            <DropdownMenu>
              <DropdownMenuTrigger asChild>
                <Button
                  variant="ghost"
                  size="icon-sm"
                  className="rounded-full text-foreground/55 hover:text-foreground"
                  aria-label="What's new"
                  title="What's new"
                >
                  <SparklesIcon aria-hidden="true" />
                </Button>
              </DropdownMenuTrigger>
              <DropdownMenuContent align="end" className="min-w-56">
                <DropdownMenuLabel>What&apos;s new</DropdownMenuLabel>
                <div className="space-y-2 px-2.5 py-2">
                  <p className="text-xs leading-relaxed text-foreground/90">
                    Guided first-run checklist on Dashboard
                  </p>
                  <p className="text-xs leading-relaxed text-muted-foreground">
                    Atmosphere workspace with grain, frosted panels, and quieter
                    status chrome.
                  </p>
                </div>
              </DropdownMenuContent>
            </DropdownMenu>

            <DropdownMenu>
              <DropdownMenuTrigger asChild>
                <Button
                  variant="ghost"
                  size="icon-sm"
                  className="rounded-full text-foreground/55 hover:text-foreground"
                  aria-label="Color theme"
                  title="Color theme"
                >
                  <SunIcon className="dark:hidden" aria-hidden="true" />
                  <MoonIcon className="hidden dark:block" aria-hidden="true" />
                </Button>
              </DropdownMenuTrigger>
              <DropdownMenuContent align="end" className="min-w-40">
                <DropdownMenuLabel>Theme</DropdownMenuLabel>
                {(
                  [
                    { id: "system", label: "System", icon: MonitorIcon },
                    { id: "light", label: "Light", icon: SunIcon },
                    { id: "dark", label: "Dark", icon: MoonIcon },
                  ] as const
                ).map((opt) => (
                  <DropdownMenuItem
                    key={opt.id}
                    onClick={() => setTheme(opt.id)}
                    className={cn(theme === opt.id && "bg-secondary")}
                  >
                    <opt.icon aria-hidden="true" />
                    <span className="flex-1">{opt.label}</span>
                    {theme === opt.id ? (
                      <CheckIcon className="size-3.5 text-foreground" />
                    ) : null}
                  </DropdownMenuItem>
                ))}
              </DropdownMenuContent>
            </DropdownMenu>
          </div>

          <span
            className="mx-0.5 hidden h-4 w-px bg-hairline sm:block"
            aria-hidden="true"
          />

          <DropdownMenu>
            <DropdownMenuTrigger asChild>
              <Button
                variant="ghost"
                size="sm"
                className="max-w-[10rem] gap-2 rounded-full text-foreground/75 hover:text-foreground sm:max-w-48"
                aria-label={
                  email
                    ? `Account menu for ${email}${team ? `, team ${team}` : ""}`
                    : "Account menu"
                }
              >
                <span
                  className="flex size-5 shrink-0 items-center justify-center rounded-full bg-secondary text-[10px] font-semibold text-foreground ring-1 ring-hairline"
                  aria-hidden="true"
                >
                  {initials}
                </span>
                <span className="hidden truncate text-xs text-foreground sm:inline">
                  {email || "signed out"}
                </span>
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end" className="min-w-56">
              <DropdownMenuLabel>Account</DropdownMenuLabel>
              <div className="px-2.5 pb-2 text-xs text-muted-foreground">
                <div className="truncate text-sm text-foreground">
                  {email || "not signed in"}
                </div>
                <div className="mt-0.5 truncate">Team: {teamLabel}</div>
              </div>
              <DropdownMenuSeparator />
              <div className="sm:hidden">
                <DropdownMenuLabel>Team</DropdownMenuLabel>
                {teams.length === 0 ? (
                  <DropdownMenuItem disabled>No teams loaded</DropdownMenuItem>
                ) : (
                  teams.map((t) => {
                    const active = t.slug === team;
                    return (
                      <DropdownMenuItem
                        key={t.id}
                        disabled={!onSwitchTeam || active}
                        onClick={() => onSwitchTeam?.(t.slug)}
                        className={cn(active && "bg-secondary")}
                      >
                        <span className="min-w-0 flex-1 truncate text-xs">
                          {t.name}
                        </span>
                        {active ? (
                          <CheckIcon className="size-3.5 text-foreground" />
                        ) : null}
                      </DropdownMenuItem>
                    );
                  })
                )}
                <DropdownMenuSeparator />
              </div>
              <DropdownMenuItem asChild>
                <Link href="/teams">Profile</Link>
              </DropdownMenuItem>
              <DropdownMenuSeparator />
              <DropdownMenuLabel>Theme</DropdownMenuLabel>
              {(
                [
                  { id: "system", label: "System" },
                  { id: "light", label: "Light" },
                  { id: "dark", label: "Dark" },
                ] as const
              ).map((opt) => (
                <DropdownMenuItem
                  key={opt.id}
                  onClick={() => setTheme(opt.id)}
                  className={cn(theme === opt.id && "bg-secondary")}
                >
                  <span className="flex-1">{opt.label}</span>
                  {theme === opt.id ? (
                    <CheckIcon className="size-3.5 text-foreground" />
                  ) : null}
                </DropdownMenuItem>
              ))}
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
      </div>
    </header>
  );
}
