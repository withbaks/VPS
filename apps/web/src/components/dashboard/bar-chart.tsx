"use client";

import { useId, useState } from "react";
import { cn } from "cn";

export type BarAppBreakdown = {
  name: string;
  ok: number;
  failed: number;
};

export type BarDatum = {
  id: string;
  label: string;
  value: number;
  ok?: number;
  failed?: number;
  /** Optional short caption under the axis */
  hint?: string;
  tone?: "good" | "warn" | "critical" | "neutral";
  apps?: BarAppBreakdown[];
};

const FILL = {
  good: "var(--status-good-fg)",
  critical: "var(--status-critical-fg)",
  stub: "color-mix(in srgb, var(--foreground) 12%, transparent)",
} as const;

function niceMax(raw: number): number {
  if (raw <= 0) return 4;
  if (raw <= 4) return 4;
  if (raw <= 8) return 8;
  if (raw <= 12) return 12;
  return Math.ceil(raw / 5) * 5;
}

function segmentStyle(fill: string) {
  return {
    background: `linear-gradient(
      to top,
      color-mix(in srgb, ${fill} 28%, transparent) 0%,
      color-mix(in srgb, ${fill} 88%, transparent) 100%
    )`,
    boxShadow: `0 0 0 1px color-mix(in srgb, ${fill} 28%, transparent) inset`,
  };
}

/** Rounded stacked bar chart with hover details. */
export function BarChart({
  data,
  className,
  height = 260,
  emptyLabel = "Nothing to chart yet",
  unit = "",
  valueLabel,
  ariaLabel = "Bar chart",
}: {
  data: BarDatum[];
  className?: string;
  height?: number;
  emptyLabel?: string;
  unit?: string;
  valueLabel?: string;
  ariaLabel?: string;
}) {
  const tipId = useId();
  const [activeId, setActiveId] = useState<string | null>(null);

  if (data.length === 0) {
    return (
      <div
        className={cn(
          "flex items-center justify-center text-sm text-muted-foreground",
          className,
        )}
        style={{ height }}
      >
        {emptyLabel}
      </div>
    );
  }

  const dataMax = Math.max(...data.map((d) => d.value), 0);
  const max = niceMax(dataMax);
  const ticks = [max, Math.round(max / 2), 0];
  const chartH = height - 36;
  const total = data.reduce((sum, d) => sum + d.value, 0);
  const active = data.find((d) => d.id === activeId) ?? null;

  return (
    <div className={cn("w-full", className)}>
      <div
        className="relative grid"
        style={{
          height: chartH,
          gridTemplateColumns: "2.25rem 1fr",
        }}
      >
        <div
          className="relative mr-2 flex flex-col justify-between py-0.5"
          aria-hidden="true"
        >
          {ticks.map((t) => (
            <span
              key={t}
              className="font-mono text-[10px] tabular-nums text-muted-foreground/80"
            >
              {t}
              {unit}
            </span>
          ))}
        </div>

        <div className="relative min-w-0" role="img" aria-label={ariaLabel}>
          {ticks.map((t, i) => (
            <div
              key={t}
              className={cn(
                "pointer-events-none absolute inset-x-0 border-t",
                i === ticks.length - 1
                  ? "border-hairline/80"
                  : "border-dashed border-hairline/35",
              )}
              style={{ top: `${(i / (ticks.length - 1)) * 100}%` }}
              aria-hidden="true"
            />
          ))}

          <div className="absolute inset-0 flex items-end justify-between gap-2 sm:gap-3">
            {data.map((d, i) => {
              const ok = d.ok ?? Math.max(d.value - (d.failed ?? 0), 0);
              const failed = d.failed ?? 0;
              const pct = Math.max((d.value / max) * 100, 0);
              const showValue = d.value > 0;
              const isActive = activeId === d.id;
              const tipLabel = [
                d.label,
                `${d.value}${unit}${valueLabel ? ` ${valueLabel}` : ""}`,
                ok ? `${ok} ok` : null,
                failed ? `${failed} failed` : null,
              ]
                .filter(Boolean)
                .join(". ");

              return (
                <div
                  key={d.id}
                  className="relative z-[1] flex h-full min-w-0 flex-1 flex-col items-center justify-end"
                  onMouseEnter={() => setActiveId(d.id)}
                  onMouseLeave={() =>
                    setActiveId((cur) => (cur === d.id ? null : cur))
                  }
                  onFocus={() => setActiveId(d.id)}
                  onBlur={() =>
                    setActiveId((cur) => (cur === d.id ? null : cur))
                  }
                >
                  {showValue ? (
                    <span className="mb-1.5 font-mono text-[11px] tabular-nums text-foreground">
                      {d.value}
                      {unit}
                    </span>
                  ) : (
                    <span className="mb-1.5 h-[14px]" aria-hidden="true" />
                  )}

                  <div className="relative flex w-full flex-1 items-end justify-center">
                    <button
                      type="button"
                      tabIndex={0}
                      aria-label={tipLabel}
                      aria-describedby={isActive ? tipId : undefined}
                      className={cn(
                        "flex w-[48%] max-w-12 origin-bottom flex-col justify-end overflow-hidden rounded-t-xl outline-none sm:w-[42%] sm:max-w-14",
                        "focus-visible:ring-2 focus-visible:ring-ring/50",
                        d.value > 0 && "motion-safe:animate-bar-rise",
                        isActive && "brightness-110",
                      )}
                      style={{
                        height: d.value > 0 ? `${Math.max(pct, 8)}%` : "3px",
                        background: d.value > 0 ? undefined : FILL.stub,
                        animationDelay: `${i * 50}ms`,
                      }}
                    >
                      {d.value > 0 ? (
                        <>
                          {failed > 0 ? (
                            <div
                              className="w-full min-h-[3px] rounded-t-xl"
                              style={{
                                flexGrow: failed,
                                ...segmentStyle(FILL.critical),
                              }}
                            />
                          ) : null}
                          {ok > 0 ? (
                            <div
                              className={cn(
                                "w-full min-h-[3px]",
                                failed === 0 && "rounded-t-xl",
                              )}
                              style={{
                                flexGrow: ok,
                                ...segmentStyle(FILL.good),
                              }}
                            />
                          ) : null}
                        </>
                      ) : null}
                    </button>

                    {isActive ? (
                      <div
                        id={tipId}
                        role="tooltip"
                        className="pointer-events-none absolute bottom-[calc(100%+0.5rem)] left-1/2 z-20 w-max max-w-[14rem] -translate-x-1/2 rounded-lg border border-hairline bg-popover px-3 py-2 text-left shadow-md"
                      >
                        <p className="text-xs font-semibold text-foreground">
                          {d.label}
                        </p>
                        <p className="mt-0.5 font-mono text-[11px] text-muted-foreground">
                          {d.value}
                          {unit}
                          {valueLabel ? ` ${valueLabel}` : ""}
                          {d.value > 0
                            ? ` · ${ok} ok · ${failed} failed`
                            : ""}
                        </p>
                        {d.apps && d.apps.length > 0 ? (
                          <ul className="mt-2 space-y-1 border-t border-hairline pt-2">
                            {d.apps.slice(0, 5).map((app) => (
                              <li
                                key={app.name}
                                className="flex items-baseline justify-between gap-3 font-mono text-[11px]"
                              >
                                <span className="truncate text-foreground">
                                  {app.name}
                                </span>
                                <span className="shrink-0 text-muted-foreground">
                                  {app.ok > 0 ? `${app.ok} ok` : null}
                                  {app.ok > 0 && app.failed > 0 ? " · " : null}
                                  {app.failed > 0
                                    ? `${app.failed} failed`
                                    : null}
                                  {app.ok === 0 && app.failed === 0
                                    ? "0"
                                    : null}
                                </span>
                              </li>
                            ))}
                            {d.apps.length > 5 ? (
                              <li className="font-mono text-[10px] text-muted-foreground">
                                +{d.apps.length - 5} more
                              </li>
                            ) : null}
                          </ul>
                        ) : d.value > 0 ? (
                          <p className="mt-2 border-t border-hairline pt-2 text-[11px] text-muted-foreground">
                            No app names on these deploys
                          </p>
                        ) : (
                          <p className="mt-2 border-t border-hairline pt-2 text-[11px] text-muted-foreground">
                            No deploys this day
                          </p>
                        )}
                      </div>
                    ) : null}
                  </div>
                </div>
              );
            })}
          </div>
        </div>
      </div>

      <div
        className="mt-2 grid"
        style={{ gridTemplateColumns: "2.25rem 1fr" }}
        aria-hidden="true"
      >
        <div />
        <div className="flex justify-between gap-2 sm:gap-3">
          {data.map((d) => (
            <div
              key={d.id}
              className="min-w-0 flex-1 text-center text-[11px] text-muted-foreground sm:text-xs"
            >
              <p className="truncate font-medium text-foreground/80">{d.label}</p>
              {d.hint ? (
                <p className="mt-0.5 truncate text-[10px] text-muted-foreground">
                  {d.hint}
                </p>
              ) : null}
            </div>
          ))}
        </div>
      </div>

      {valueLabel ? (
        <p className="mt-3 font-mono text-[11px] text-muted-foreground">
          {total} {valueLabel} total
          {active ? ` · ${active.label}` : ""}
        </p>
      ) : null}
    </div>
  );
}
