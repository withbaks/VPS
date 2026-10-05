"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { usePathname } from "next/navigation";
import {
  ChevronDownIcon,
  SearchIcon,
} from "lucide-react";
import { cn } from "cn";
import { navGroups, type NavGroup } from "@/components/layout/nav-config";
import { Button } from "@/components/ui/button";
import { useDashboard } from "@/components/dashboard/provider";

function groupHasActive(group: NavGroup, pathname: string): boolean {
  return group.items.some((item) =>
    item.href === "/"
      ? pathname === "/"
      : pathname === item.href || pathname.startsWith(`${item.href}/`),
  );
}

function isDayOneHref(href: string): boolean {
  return href === "/" || href === "/apps";
}

export function AppSidebar({
  onSearchOpen,
  onNavigate,
  className,
  collapsed = false,
}: {
  onSearchOpen: () => void;
  onNavigate?: () => void;
  className?: string;
  collapsed?: boolean;
}) {
  const pathname = usePathname();
  const { hasApps, firstRun, state, agentConnected } = useDashboard();
  const progressive = !hasApps;

  const systemOk = state === "ready" && agentConnected;
  const systemDegraded = state === "ready" && !agentConnected;
  const statusLabel = systemOk
    ? "All systems operational"
    : systemDegraded
      ? "Agent not connected"
      : state === "loading"
        ? "Checking systems…"
        : "Control plane offline";
  const statusDotClass = systemOk
    ? "bg-status-good-fg"
    : systemDegraded || state === "loading"
      ? "bg-status-warn-fg"
      : "bg-status-critical-fg";
  const productLine = `Baks © ${new Date().getFullYear()}`;

  const [openGroups, setOpenGroups] = useState<Record<string, boolean>>(() => {
    const initial: Record<string, boolean> = {};
    for (const group of navGroups) {
      if (group.collapsible) {
        initial[group.title] = group.defaultOpen ?? false;
      }
    }
    return initial;
  });

  useEffect(() => {
    for (const group of navGroups) {
      if (group.collapsible && groupHasActive(group, pathname)) {
        setOpenGroups((prev) =>
          prev[group.title] ? prev : { ...prev, [group.title]: true },
        );
      }
    }
  }, [pathname]);

  return (
    <aside
      className={cn(
        "flex h-full shrink-0 flex-col gap-3 overflow-hidden border-r border-sidebar-border bg-sidebar px-2 py-4 text-sidebar-foreground transition-[width] duration-200",
        collapsed ? "w-[3.75rem] items-center" : "w-56 px-3",
        className,
      )}
    >
      <div
        className={cn(
          "flex w-full items-start",
          collapsed ? "justify-center" : "px-1",
        )}
      >
        {!collapsed ? (
          <Link
            href="/"
            className="min-w-0 flex-1 px-1"
            onClick={() => onNavigate?.()}
          >
            <p className="text-base font-semibold tracking-tight text-foreground">
              Cloud with Baks
            </p>
            <p className="mt-0.5 text-xs text-muted-foreground">
              {progressive
                ? `Step ${firstRun.stepIndex} of 4: ${firstRun.stepLabel}`
                : "Ops console"}
            </p>
          </Link>
        ) : (
          <Link
            href="/"
            className="flex size-8 items-center justify-center rounded-md text-sm font-semibold text-foreground"
            aria-label="Cloud with Baks"
            title="Cloud with Baks"
            onClick={() => onNavigate?.()}
          >
            B
          </Link>
        )}
      </div>

      <Button
        type="button"
        variant="outline"
        className={cn(
          "border-hairline-strong bg-card text-xs text-muted-foreground",
          collapsed
            ? "size-8 justify-center px-0"
            : "h-8 w-full justify-between px-2.5",
        )}
        onClick={onSearchOpen}
        aria-label="Open command palette"
        aria-haspopup="dialog"
        aria-keyshortcuts="Meta+K Control+K"
        title="Search (⌘K)"
      >
        <span className="inline-flex items-center gap-2">
          <SearchIcon className="size-3.5" aria-hidden="true" />
          {!collapsed ? <span>Search</span> : null}
        </span>
        {!collapsed ? (
          <kbd className="rounded-sm border border-hairline bg-muted px-1.5 py-0.5 font-mono text-[10px] text-muted-foreground">
            ⌘K
          </kbd>
        ) : null}
      </Button>

      <nav
        aria-label="Primary"
        className={cn(
          "flex-1 overflow-y-auto pb-2",
          collapsed ? "w-full space-y-1" : "space-y-5",
        )}
      >
        {navGroups.map((group) => {
          const groupIsDayOne = group.items.every((i) => isDayOneHref(i.href));
          const collapsible = Boolean(group.collapsible);
          const isOpen = collapsed
            ? true
            : collapsible
              ? (openGroups[group.title] ?? group.defaultOpen ?? false)
              : true;
          const panelId = `nav-group-${group.title.toLowerCase()}`;
          const mutedGroup = progressive && !groupIsDayOne;

          return (
            <div
              key={group.title}
              className={cn(mutedGroup && "opacity-55")}
            >
              {!collapsed && collapsible ? (
                <button
                  type="button"
                  className="mb-1.5 flex w-full items-center justify-between rounded-sm px-2 py-1 text-xs text-muted-foreground hover:text-foreground"
                  aria-expanded={isOpen}
                  aria-controls={panelId}
                  onClick={() =>
                    setOpenGroups((prev) => ({
                      ...prev,
                      [group.title]: !isOpen,
                    }))
                  }
                >
                  <span>
                    {group.title}
                    {mutedGroup ? " · after first deploy" : ""}
                  </span>
                  <ChevronDownIcon
                    className={cn(
                      "size-3.5 transition-transform",
                      isOpen ? "rotate-0" : "-rotate-90",
                    )}
                    aria-hidden="true"
                  />
                </button>
              ) : null}
              {!collapsed && !collapsible ? (
                <p className="mb-1.5 px-2 text-xs text-muted-foreground">
                  {group.title}
                  {mutedGroup ? " · after first deploy" : ""}
                </p>
              ) : null}
              {isOpen ? (
                <ul
                  id={panelId}
                  className={cn(
                    "space-y-0.5",
                    collapsed && "flex flex-col items-center",
                  )}
                >
                  {group.items.map((item) => {
                    const active =
                      item.href === "/"
                        ? pathname === "/"
                        : pathname === item.href ||
                          pathname.startsWith(`${item.href}/`);
                    const mutedItem = progressive && !isDayOneHref(item.href);
                    return (
                      <li key={item.href} className={cn(collapsed && "w-full")}>
                        <Link
                          href={item.href}
                          aria-current={active ? "page" : undefined}
                          title={item.title}
                          aria-label={item.title}
                          onClick={() => onNavigate?.()}
                          className={cn(
                            "flex items-center rounded-md text-sm transition-colors",
                            collapsed
                              ? "mx-auto size-8 justify-center"
                              : "gap-2 px-2 py-1.5",
                            active
                              ? "bg-secondary font-medium text-foreground"
                              : mutedItem
                                ? "text-muted-foreground hover:bg-secondary/70 hover:text-foreground"
                                : "text-sidebar-foreground hover:bg-secondary/80 hover:text-foreground",
                          )}
                        >
                          <item.icon
                            className={cn(
                              "size-3.5 shrink-0",
                              active
                                ? "text-foreground"
                                : "text-muted-foreground",
                            )}
                            aria-hidden="true"
                          />
                          {!collapsed ? <span>{item.title}</span> : null}
                        </Link>
                      </li>
                    );
                  })}
                </ul>
              ) : null}
            </div>
          );
        })}
      </nav>

      <div
        className={cn(
          "mt-auto w-full",
          collapsed ? "flex justify-center" : "px-0.5",
        )}
      >
        {collapsed ? (
          <div
            className="flex size-8 items-center justify-center rounded-md border border-hairline bg-card"
            title={statusLabel}
            aria-label={statusLabel}
          >
            <span
              className={cn("size-2 rounded-full", statusDotClass)}
              aria-hidden="true"
            />
          </div>
        ) : (
          <div className="glass-panel rounded-lg px-3 py-2.5">
            <div className="flex items-center gap-2">
              <span
                className={cn("size-2 shrink-0 rounded-full", statusDotClass)}
                aria-hidden="true"
              />
              <p className="text-xs font-medium text-foreground">{statusLabel}</p>
            </div>
            <p className="mt-1 pl-4 text-[11px] text-muted-foreground">
              {productLine}
            </p>
          </div>
        )}
      </div>
    </aside>
  );
}
