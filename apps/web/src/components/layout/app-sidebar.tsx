"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { SearchIcon } from "lucide-react";
import { cn } from "cn";
import { navGroups } from "@/components/layout/nav-config";
import { Button } from "@/components/ui/button";

export function AppSidebar({
  onSearchOpen,
  className,
}: {
  onSearchOpen: () => void;
  className?: string;
}) {
  const pathname = usePathname();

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
          <p className="mt-0.5 font-mono text-[11px] text-muted-foreground">
            ops console
          </p>
        </Link>
      </div>

      <Button
        type="button"
        variant="outline"
        className="h-8 justify-between rounded-md border-hairline-strong bg-card px-2.5 text-xs text-muted-foreground"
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
        {navGroups.map((group) => (
          <div key={group.title}>
            <p className="mb-1.5 px-2 text-[11px] font-medium uppercase tracking-wide text-muted-foreground">
              {group.title}
            </p>
            <ul className="space-y-0.5">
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
                        "flex items-center gap-2 rounded-md px-2 py-1.5 text-sm transition-colors",
                        active
                          ? "bg-sidebar-accent font-medium text-sidebar-accent-foreground"
                          : "text-muted-foreground hover:bg-sidebar-accent/60 hover:text-foreground",
                      )}
                    >
                      <item.icon className="size-3.5 shrink-0" aria-hidden="true" />
                      <span>{item.title}</span>
                    </Link>
                  </li>
                );
              })}
            </ul>
          </div>
        ))}
      </nav>
    </aside>
  );
}
