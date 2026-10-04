"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { ChevronDownIcon, SearchIcon } from "lucide-react";
import { cn } from "cn";
import { navGroups, type NavGroup } from "@/components/layout/nav-config";
import { Button } from "@/components/ui/button";

function groupHasActive(group: NavGroup, pathname: string): boolean {
  return group.items.some((item) =>
    item.href === "/"
      ? pathname === "/"
      : pathname === item.href || pathname.startsWith(`${item.href}/`),
  );
}

export function AppSidebar({
  onSearchOpen,
  className,
}: {
  onSearchOpen: () => void;
  className?: string;
}) {
  const pathname = usePathname();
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
        "flex w-56 shrink-0 flex-col gap-4 border-r border-sidebar-border bg-sidebar px-3 py-4 text-sidebar-foreground",
        className,
      )}
    >
      <div className="px-2">
        <Link href="/" className="block">
          <p className="text-base font-medium tracking-tight text-foreground">
            Cloud with Baks
          </p>
          <p className="mt-0.5 text-[11px] font-semibold uppercase tracking-[0.14em] text-muted-foreground">
            Ops console
          </p>
        </Link>
      </div>

      <Button
        type="button"
        variant="outline"
        className="h-8 justify-between border-hairline-strong bg-card px-2.5 text-xs text-muted-foreground"
        onClick={onSearchOpen}
        aria-label="Open command palette"
        aria-haspopup="dialog"
        aria-keyshortcuts="Meta+K Control+K"
      >
        <span className="inline-flex items-center gap-2">
          <SearchIcon className="size-3.5" aria-hidden="true" />
          Search
        </span>
        <kbd className="font-mono text-[10px] tracking-wide text-muted-foreground">
          ⌘K
        </kbd>
      </Button>

      <nav
        aria-label="Primary"
        className="flex-1 space-y-5 overflow-y-auto pb-4"
      >
        {navGroups.map((group) => {
          const collapsible = Boolean(group.collapsible);
          const isOpen = collapsible
            ? (openGroups[group.title] ?? group.defaultOpen ?? false)
            : true;
          const panelId = `nav-group-${group.title.toLowerCase()}`;

          return (
            <div key={group.title}>
              {collapsible ? (
                <button
                  type="button"
                  className="mb-1.5 flex w-full items-center justify-between rounded-none px-2 py-1 text-[11px] font-semibold uppercase tracking-[0.14em] text-muted-foreground hover:text-foreground"
                  aria-expanded={isOpen}
                  aria-controls={panelId}
                  onClick={() =>
                    setOpenGroups((prev) => ({
                      ...prev,
                      [group.title]: !isOpen,
                    }))
                  }
                >
                  <span>{group.title}</span>
                  <ChevronDownIcon
                    className={cn(
                      "size-3.5 transition-transform",
                      isOpen ? "rotate-0" : "-rotate-90",
                    )}
                    aria-hidden="true"
                  />
                </button>
              ) : group.title !== "Primary" ? (
                <p className="mb-1.5 px-2 text-[11px] font-semibold uppercase tracking-[0.14em] text-muted-foreground">
                  {group.title}
                </p>
              ) : null}
              {isOpen ? (
                <ul id={panelId} className="space-y-0.5">
                  {group.items.map((item) => {
                    const active =
                      item.href === "/"
                        ? pathname === "/"
                        : pathname === item.href ||
                          pathname.startsWith(`${item.href}/`);
                    return (
                      <li key={item.href}>
                        <Link
                          href={item.href}
                          aria-current={active ? "page" : undefined}
                          className={cn(
                            "flex items-center gap-2 rounded-none px-2 py-1.5 text-sm transition-colors",
                            active
                              ? "bg-sidebar-accent font-medium text-sidebar-accent-foreground"
                              : "text-sidebar-foreground hover:bg-sidebar-accent/70 hover:text-foreground",
                          )}
                        >
                          <item.icon className="size-3.5 shrink-0" aria-hidden="true" />
                          <span>{item.title}</span>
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
    </aside>
  );
}
