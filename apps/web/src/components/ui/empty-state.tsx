import type { LucideIcon } from "lucide-react";
import type { ReactNode } from "react";
import { cn } from "cn";

/** Calm empty / unconfigured surface used across the dashboard. */
export function EmptyState({
  icon: Icon,
  title,
  description,
  hint,
  actions,
  children,
  className,
  compact,
}: {
  icon?: LucideIcon;
  title: string;
  description?: string;
  /** Optional monospace CLI / path hint under the description. */
  hint?: string;
  actions?: ReactNode;
  children?: ReactNode;
  className?: string;
  /** Tighter left-aligned row for inside list cards. */
  compact?: boolean;
}) {
  if (compact) {
    return (
      <div
        className={cn(
          "flex items-start gap-3 px-3 py-5 text-sm text-muted-foreground",
          className,
        )}
      >
        {Icon ? (
          <span className="mt-0.5 flex size-8 shrink-0 items-center justify-center rounded-lg bg-well/80 ring-1 ring-hairline backdrop-blur-sm">
            <Icon aria-hidden="true" className="size-4 text-muted-foreground" />
          </span>
        ) : null}
        <div className="min-w-0 space-y-1">
          <p className="font-medium text-foreground">{title}</p>
          {description ? (
            <p className="leading-relaxed text-muted-foreground">{description}</p>
          ) : null}
          {hint ? (
            <p className="break-all font-mono text-[11px] text-muted-foreground/90">
              {hint}
            </p>
          ) : null}
          {children}
          {actions ? (
            <div className="flex flex-wrap gap-2 pt-1">{actions}</div>
          ) : null}
        </div>
      </div>
    );
  }

  return (
    <div
      className={cn(
        "glass-panel flex flex-col items-center rounded-xl border-dashed px-6 py-10 text-center",
        className,
      )}
    >
      {Icon ? (
        <span className="mb-3 flex size-10 items-center justify-center rounded-xl bg-card/70 ring-1 ring-hairline backdrop-blur-sm">
          <Icon aria-hidden="true" className="size-5 text-muted-foreground" />
        </span>
      ) : null}
      <p className="text-base font-semibold tracking-tight text-foreground">
        {title}
      </p>
      {description ? (
        <p className="mt-1.5 max-w-sm text-sm leading-relaxed text-muted-foreground">
          {description}
        </p>
      ) : null}
      {hint ? (
        <p className="mt-2 max-w-md break-all rounded-md bg-card/70 px-2.5 py-1.5 font-mono text-[11px] text-muted-foreground ring-1 ring-hairline backdrop-blur-sm">
          {hint}
        </p>
      ) : null}
      {children}
      {actions ? (
        <div className="mt-4 flex flex-wrap items-center justify-center gap-2">
          {actions}
        </div>
      ) : null}
    </div>
  );
}
