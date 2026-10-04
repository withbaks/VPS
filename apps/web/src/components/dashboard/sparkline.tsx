"use client";

import { cn } from "cn";

const CHART_STROKES = [
  "var(--chart-1)",
  "var(--chart-2)",
  "var(--chart-3)",
  "var(--chart-4)",
  "var(--chart-5)",
] as const;

export type TrendSparklineProps = {
  values: number[];
  /** 0-based index into --chart-1…5 */
  seriesIndex?: number;
  stroke?: string;
  periodLabel?: string;
  showPeak?: boolean;
  className?: string;
  /** When true and numbers are adjacent, mark decorative */
  decorative?: boolean;
  emptyLabel?: string;
};

export function TrendSparkline({
  values,
  seriesIndex = 0,
  stroke,
  periodLabel,
  showPeak = true,
  className,
  decorative = true,
  emptyLabel = "collecting…",
}: TrendSparklineProps) {
  const color =
    stroke ?? CHART_STROKES[Math.max(0, Math.min(seriesIndex, CHART_STROKES.length - 1))];

  if (values.length < 2) {
    return (
      <div
        className={cn(
          "flex h-12 flex-col justify-center gap-0.5 font-mono text-[11px] text-muted-foreground",
          className,
        )}
      >
        {periodLabel ? <span>{periodLabel}</span> : null}
        <span>{emptyLabel}</span>
      </div>
    );
  }

  const max = Math.max(...values);
  const min = Math.min(...values);
  const span = Math.max(max - min, 0.01);
  const peak = max;
  const peakIndex = values.lastIndexOf(peak);
  const w = 160;
  const h = 40;
  const pts = values
    .map((v, i) => {
      const x = (i / (values.length - 1)) * w;
      const y = h - ((v - min) / span) * (h - 8) - 4;
      return `${x},${y}`;
    })
    .join(" ");

  const peakX = (peakIndex / (values.length - 1)) * w;
  const peakY = h - ((peak - min) / span) * (h - 8) - 4;
  const peakText =
    Number.isInteger(peak) || Math.abs(peak) >= 10
      ? peak.toFixed(0)
      : peak.toFixed(1);

  const ariaLabel = [
    periodLabel,
    `peak ${peakText}`,
    `${values.length} samples`,
  ]
    .filter(Boolean)
    .join(", ");

  return (
    <div className={cn("space-y-1", className)}>
      <div className="flex items-baseline justify-between gap-2 font-mono text-[11px] text-muted-foreground">
        {periodLabel ? <span>{periodLabel}</span> : <span />}
        {showPeak ? (
          <span className="tabular-nums text-foreground">
            peak {peakText}
          </span>
        ) : null}
      </div>
      <svg
        viewBox={`0 0 ${w} ${h}`}
        className="h-10 w-40 overflow-visible"
        aria-hidden={decorative ? true : undefined}
        aria-label={decorative ? undefined : ariaLabel}
        role={decorative ? undefined : "img"}
      >
        <polyline
          fill="none"
          stroke={color}
          strokeWidth="2"
          strokeLinejoin="round"
          strokeLinecap="round"
          points={pts}
          className="motion-safe:transition-[stroke] motion-safe:duration-200"
        />
        {showPeak ? (
          <circle
            cx={peakX}
            cy={peakY}
            r="2.5"
            fill={color}
            className="motion-safe:transition-[cx,cy] motion-safe:duration-200"
          />
        ) : null}
      </svg>
    </div>
  );
}

/** @deprecated Prefer TrendSparkline */
export function Sparkline({
  values,
  stroke = "var(--chart-1)",
}: {
  values: number[];
  stroke?: string;
}) {
  return <TrendSparkline values={values} stroke={stroke} decorative />;
}
