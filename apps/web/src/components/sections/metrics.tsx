"use client";

import { useState } from "react";
import { ChevronDownIcon } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { useDashboard } from "@/components/dashboard/provider";
import { PageHeader } from "@/components/layout/page-header";
import { TrendSparkline } from "@/components/dashboard/sparkline";
import { PercentMeter } from "@/components/dashboard/percent-meter";
import {
  StatusPill,
  type StatusTone,
} from "@/components/dashboard/status-pill";
import { cn } from "cn";

function usageTone(percent: number): StatusTone {
  if (percent >= 90) return "critical";
  if (percent >= 75) return "serious";
  if (percent >= 55) return "warn";
  return "good";
}

function MetricRow({
  label,
  sampleCount,
  newestAt,
  collecting,
  cpuPct,
  memPct,
  restarts,
  cpuHist,
  memHist,
  memDetail,
}: {
  label: string;
  sampleCount: number;
  newestAt?: string;
  collecting: boolean;
  cpuPct: number;
  memPct: number;
  restarts: number;
  cpuHist: number[];
  memHist: number[];
  memDetail: string;
}) {
  const [expanded, setExpanded] = useState(false);
  const primaryIsCpu = cpuPct >= memPct;
  const primaryPct = primaryIsCpu ? cpuPct : memPct;
  const primaryLabel = primaryIsCpu ? "CPU" : "Memory";
  const secondaryLabel = primaryIsCpu ? "Memory" : "CPU";
  const secondaryPct = primaryIsCpu ? memPct : cpuPct;
  const restartElevated = restarts > 0;
  const panelId = `metrics-trends-${label.replace(/\s+/g, "-")}`;

  return (
    <li className="rounded-xl bg-card px-4 py-4 ring-1 ring-foreground/10">
      <div className="flex flex-col gap-3">
        <div className="flex flex-col gap-2 sm:flex-row sm:items-start sm:justify-between">
          <div className="min-w-0">
            <p className="font-mono text-sm text-foreground">{label}</p>
            {collecting ? (
              <span className="mt-1 inline-flex items-center gap-1.5 rounded-none bg-highlight px-1.5 py-0.5 font-mono text-[10px] font-medium text-highlight-foreground">
                live
              </span>
            ) : null}
          </div>
          <StatusPill
            status={restartElevated ? "degraded" : "healthy"}
            label={
              restartElevated
                ? `${restarts} restart${restarts === 1 ? "" : "s"}`
                : "healthy"
            }
            tone={
              restarts >= 3
                ? "critical"
                : restartElevated
                  ? "warn"
                  : "good"
            }
          />
        </div>

        <PercentMeter
          value={primaryPct}
          label={primaryLabel}
          detail={`${primaryPct.toFixed(1)}%`}
          tone={usageTone(primaryPct)}
        />

        <p className="font-mono text-[11px] text-muted-foreground">
          {secondaryLabel} {secondaryPct.toFixed(1)}% · Restarts {restarts}
        </p>

        <button
          type="button"
          className="inline-flex w-fit items-center gap-1 font-mono text-[11px] text-avni hover:underline"
          aria-expanded={expanded}
          aria-controls={panelId}
          onClick={() => setExpanded((v) => !v)}
        >
          <ChevronDownIcon
            className={cn(
              "size-3.5 transition-transform",
              expanded ? "rotate-0" : "-rotate-90",
            )}
            aria-hidden="true"
          />
          {expanded ? "Hide trends" : "Show trends"}
        </button>

        {expanded ? (
          <div id={panelId} className="space-y-4 border-t border-border pt-4">
            <p className="font-mono text-[11px] text-muted-foreground">
              {sampleCount} samples
              {newestAt
                ? ` · latest ${new Date(newestAt).toLocaleTimeString()}`
                : ""}
            </p>
            <div className="grid gap-5 sm:grid-cols-2">
              <div className="space-y-2">
                <PercentMeter
                  value={cpuPct}
                  label="CPU"
                  detail={`${cpuPct.toFixed(2)}% live`}
                  tone={usageTone(cpuPct)}
                />
                <TrendSparkline
                  values={cpuHist}
                  seriesIndex={0}
                  periodLabel="last 15m"
                  decorative
                />
              </div>
              <div className="space-y-2">
                <PercentMeter
                  value={memPct}
                  label="Memory"
                  detail={memDetail}
                  tone={usageTone(memPct)}
                />
                <TrendSparkline
                  values={memHist}
                  seriesIndex={1}
                  periodLabel="last 15m"
                  decorative
                />
              </div>
            </div>
            <div className="rounded-lg bg-well px-3 py-2">
              <p className="text-[11px] uppercase tracking-wide text-well-foreground">
                Restarts
              </p>
              <p className="mt-0.5 text-xl tabular-nums text-foreground">
                {restarts}
              </p>
              <p className="font-mono text-[11px] text-muted-foreground">
                container restart count
              </p>
            </div>
          </div>
        ) : null}
      </div>
    </li>
  );
}

export function MetricsSection() {
  const {
    selectedApp, status, metricsSeries, metricsError, formatBytes,
  } = useDashboard();

  return (
    <div className="animate-rise space-y-4">
      <PageHeader
        title="Metrics"
        description="CPU, memory, and restart counts from Docker stats on the VPS agent."
      />
      <div className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
        {selectedApp ? (
          <Badge variant="outline" className="rounded-md font-mono text-[11px]">
            {selectedApp.slug}
          </Badge>
        ) : null}
      </div>

      {!selectedApp ? (
        <p className="mt-4 font-mono text-[11px] text-muted-foreground">
          Select an app above to view metrics.
        </p>
      ) : metricsError ? (
        <div className="mt-4 space-y-2 rounded-xl border border-status-critical/40 bg-status-critical/30 px-4 py-3">
          <StatusPill status="failed" label="metrics error" />
          <p className="text-sm text-status-critical-fg">{metricsError}</p>
        </div>
      ) : metricsSeries.length === 0 ? (
        <div className="mt-5 rounded-xl border border-dashed border-border bg-well px-5 py-6">
          <div className="mb-2 h-1 w-8 rounded-none bg-highlight" aria-hidden="true" />
          <p className="text-sm text-muted-foreground">
            No samples for{" "}
            <code className="font-mono text-xs">{selectedApp.slug}</code> yet.
            Deploy the app and keep the agent running - try{" "}
            <code className="font-mono text-xs">
              baks metrics --app {selectedApp.slug}
            </code>
            .
          </p>
        </div>
      ) : (
        <ul className="mt-5 space-y-4">
          {metricsSeries.map((series) => {
            const cur = series.current;
            const label = series.service
              ? `${series.service} · ${series.container}`
              : series.container;
            const cpuHist = series.history.map((h) => h.cpuPercent);
            const memHist = series.history.map((h) => h.memPercent);
            const cpuPct = cur?.cpuPercent ?? 0;
            const memPct = cur?.memPercent ?? 0;
            const restarts = cur?.restartCount ?? 0;
            return (
              <MetricRow
                key={`${series.service}-${series.container}`}
                label={label}
                sampleCount={series.sampleCount}
                newestAt={series.newestAt}
                collecting={Boolean(status?.metrics?.collecting)}
                cpuPct={cpuPct}
                memPct={memPct}
                restarts={restarts}
                cpuHist={cpuHist}
                memHist={memHist}
                memDetail={
                  cur
                    ? `${formatBytes(cur.memUsageBytes)} / ${formatBytes(cur.memLimitBytes)}`
                    : "n/a"
                }
              />
            );
          })}
        </ul>
      )}
    </div>
  );
}
