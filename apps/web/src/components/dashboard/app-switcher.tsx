"use client";

import { AppWindowIcon, BoxesIcon, ChevronDownIcon, PlusIcon } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Combobox } from "@/components/ui/combobox";
import { useDashboard } from "@/components/dashboard/provider";
import { cn } from "cn";

/** Focused-app picker for pages that scope to one app. */
export function AppSwitcher({ className }: { className?: string }) {
  const {
    apps,
    selectedSlug,
    setSelectedSlug,
    setLogService,
    setWizardOpen,
    hasApps,
    agentConnected,
  } = useDashboard();

  if (!hasApps) {
    return (
      <Button
        variant="outline"
        size="sm"
        className={cn("h-8 rounded-full font-mono text-[11px]", className)}
        disabled={!agentConnected}
        onClick={() => setWizardOpen(true)}
      >
        <BoxesIcon aria-hidden="true" className="size-3.5" />
        Deploy app
      </Button>
    );
  }

  const appRows = apps as { id: string; slug: string; name: string }[];
  const current =
    appRows.find((a) => a.slug === selectedSlug) || appRows[0];

  return (
    <Combobox
      options={appRows.map((a) => ({
        value: a.slug,
        label: a.name,
        description: a.slug,
      }))}
      value={current?.slug || selectedSlug}
      onValueChange={(slug) => {
        setSelectedSlug(slug);
        setLogService("");
      }}
      searchPlaceholder="Search apps…"
      emptyText="No apps found."
      aria-label="Current app"
      align="end"
      contentClassName="min-w-56"
      trigger={
        <Button
          type="button"
          variant="outline"
          size="sm"
          role="combobox"
          className={cn(
            "h-8 max-w-[10rem] gap-1.5 rounded-full font-mono text-[11px] text-foreground sm:max-w-44",
            className,
          )}
          aria-label="Current app"
        >
          <AppWindowIcon aria-hidden="true" className="size-3.5 opacity-60" />
          <span className="truncate">{current?.slug || selectedSlug || "app"}</span>
          <ChevronDownIcon
            aria-hidden="true"
            className="size-3 opacity-60"
          />
        </Button>
      }
    />
  );
}
