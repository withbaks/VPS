"use client";

import { Badge } from "@/components/ui/badge";
import { useDashboard } from "@/components/dashboard/provider";
import { PageHeader } from "@/components/layout/page-header";
import { Sparkline } from "@/components/dashboard/sparkline";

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
            <p className="mt-4 text-sm text-destructive">{metricsError}</p>
          ) : metricsSeries.length === 0 ? (
            <div className="mt-5 rounded-lg border border-dashed border-border bg-muted px-5 py-6">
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
                return (
                  <li
                    key={`${series.service}-${series.container}`}
                    className="rounded-lg border border-border bg-background/40 px-4 py-4"
                  >
                    <div className="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
                      <div>
                        <p className="font-mono text-sm text-foreground">{label}</p>
                        <p className="mt-1 font-mono text-[11px] text-muted-foreground">
                          {series.sampleCount} samples
                          {series.newestAt
                            ? ` · latest ${new Date(series.newestAt).toLocaleTimeString()}`
                            : ""}
                        </p>
                      </div>
                      <div className="flex flex-wrap gap-6">
                        <div>
                          <p className="text-[11px] uppercase tracking-wide text-muted-foreground">
                            CPU
                          </p>
                          <p className="text-2xl text-foreground">
                            {cur ? `${cur.cpuPercent.toFixed(2)}%` : "-"}
                          </p>
                          <Sparkline values={cpuHist} />
                        </div>
                        <div>
                          <p className="text-[11px] uppercase tracking-wide text-muted-foreground">
                            Memory
                          </p>
                          <p className="text-2xl text-foreground">
                            {cur ? `${cur.memPercent.toFixed(1)}%` : "-"}
                          </p>
                          <p className="font-mono text-[11px] text-muted-foreground">
                            {cur
                              ? `${formatBytes(cur.memUsageBytes)} / ${formatBytes(cur.memLimitBytes)}`
                              : ""}
                          </p>
                          <Sparkline values={memHist} stroke="var(--avni)" />
                        </div>
                        <div>
                          <p className="text-[11px] uppercase tracking-wide text-muted-foreground">
                            Restarts
                          </p>
                          <p className="text-2xl text-foreground">
                            {cur ? cur.restartCount : "-"}
                          </p>
                        </div>
                      </div>
                    </div>
                  </li>
                );
              })}
            </ul>
          )}
    </div>
  );
}
