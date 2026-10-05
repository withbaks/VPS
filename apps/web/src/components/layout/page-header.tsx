import type { ReactNode } from "react";
import { AppSwitcher } from "@/components/dashboard/app-switcher";
import { cn } from "cn";

export function PageHeader({
  title,
  description,
  actions,
  badge,
  appSelect = false,
}: {
  title: string;
  description?: string;
  actions?: ReactNode;
  badge?: ReactNode;
  /** Show focused-app picker beside the title block (Logs, Metrics, …). */
  appSelect?: boolean;
}) {
  const trailing = appSelect || actions;

  return (
    <div
      className={cn(
        "animate-rise mb-3 flex flex-col gap-2.5 sm:flex-row sm:justify-between sm:gap-3",
        appSelect ? "sm:items-center" : "sm:items-start",
      )}
    >
      <div className="min-w-0">
        <div className="flex max-w-full flex-wrap items-center gap-2">
          <h1 className="text-2xl font-semibold tracking-tight text-foreground sm:text-[1.65rem] sm:leading-tight">
            {title}
          </h1>
          {badge ? (
            <div className="max-w-full min-w-0 truncate">{badge}</div>
          ) : null}
        </div>
        {description ? (
          <p className="mt-1 max-w-2xl text-sm leading-snug text-muted-foreground">
            {description}
          </p>
        ) : null}
      </div>
      {trailing ? (
        <div className="flex w-full flex-wrap items-center gap-2 sm:w-auto sm:shrink-0 sm:justify-end">
          {appSelect ? <AppSwitcher /> : null}
          {actions}
        </div>
      ) : null}
    </div>
  );
}
