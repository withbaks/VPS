"use client";

import * as React from "react";
import { cn } from "cn";
import type { StatusTone } from "@/components/dashboard/status-pill";

type PercentMeterProps = {
  value: number;
  label?: string;
  detail?: string;
  tone?: StatusTone | "primary";
  className?: string;
  showValue?: boolean;
  size?: "sm" | "md";
};

const FILL_CLASS: Record<StatusTone | "primary", string> = {
  primary: "text-muted-foreground",
  good: "text-status-good-fg",
  warn: "text-status-warn-fg",
  serious: "text-status-serious-fg",
  critical: "text-status-critical-fg",
  neutral: "text-muted-foreground",
};

function clampPercent(value: number): number {
  if (!Number.isFinite(value)) return 0;
  return Math.min(100, Math.max(0, value));
}

export function PercentMeter({
  value,
  label,
  detail,
  tone = "primary",
  className,
  showValue = true,
  size = "md",
}: PercentMeterProps) {
  const pct = clampPercent(value);
  const rounded = Math.round(pct);
  const [flash, setFlash] = React.useState(false);
  const prev = React.useRef(rounded);

  React.useEffect(() => {
    if (prev.current === rounded) return;
    prev.current = rounded;
    setFlash(true);
    const id = window.setTimeout(() => setFlash(false), 240);
    return () => window.clearTimeout(id);
  }, [rounded]);

  return (
    <div className={cn("space-y-1.5", className)}>
      {(label || showValue || detail) && (
        <div className="flex items-end justify-between gap-3">
          <div className="min-w-0">
            {label ? (
              <p
                className={cn(
                  "font-medium text-foreground",
                  size === "md" ? "text-sm" : "text-xs",
                )}
              >
                {label}
              </p>
            ) : null}
            {detail ? (
              <p className="truncate font-mono text-[11px] text-muted-foreground">
                {detail}
              </p>
            ) : null}
          </div>
          {showValue ? (
            <p
              className={cn(
                "shrink-0 font-mono tabular-nums text-foreground motion-safe:transition-opacity motion-safe:duration-200",
                size === "md" ? "text-2xl leading-none" : "text-sm leading-none",
                flash && "motion-safe:animate-meter-flash",
              )}
            >
              {rounded}%
            </p>
          ) : null}
        </div>
      )}
      <div
        className={cn(
          "overflow-hidden rounded-md bg-border/80",
          size === "md" ? "h-2" : "h-1.5",
        )}
        role="progressbar"
        aria-valuemin={0}
        aria-valuemax={100}
        aria-valuenow={rounded}
        aria-label={label ? `${label}: ${rounded}%` : `${rounded}%`}
      >
        <div
          className={cn(
            "meter-pixel h-full rounded-md motion-safe:transition-[width] motion-safe:duration-300 motion-safe:ease-out",
            FILL_CLASS[tone],
          )}
          style={{ width: `${pct}%` }}
        />
      </div>
    </div>
  );
}
