"use client";

import { HistoryIcon } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { EmptyState } from "@/components/ui/empty-state";
import { PageHeader } from "@/components/layout/page-header";
import { useDashboard } from "@/components/dashboard/provider";
import {
  StatusPill,
  resolveStatusTone,
} from "@/components/dashboard/status-pill";
import { PercentMeter } from "@/components/dashboard/percent-meter";
import { shortenDeployMessage } from "@/lib/deploy-message";
import { cn } from "cn";

export function RolloutsSection() {
  const { deploys, state, hint, status } = useDashboard();
  const strategy =
    status?.rollouts?.defaultWhenN ?? "rolling";

  return (
    <div className="animate-rise space-y-4">
      <PageHeader
        title="Rollouts"
        description="Live deploy and rollback activity across apps."
        badge={
          <Badge variant="outline" className="rounded-sm font-mono text-[11px]">
            {strategy} when N&gt;1
          </Badge>
        }
      />

      {state === "loading" ? (
        <p className="text-sm text-muted-foreground">Loading…</p>
      ) : null}

      {state === "ready" && deploys.length === 0 ? (
        <EmptyState
          icon={HistoryIcon}
          title="No rollouts yet"
          description={
            hint || "Deploy an app to see rolling updates and rollbacks here."
          }
          hint="baks deploy --name hello --dir examples/hello"
        />
      ) : null}

      {state === "ready" && deploys.length > 0 ? (
        <ul className="divide-y divide-hairline glass-panel overflow-hidden rounded-xl">
          {deploys.slice(0, 12).map((deploy) => {
            const pct =
              deploy.replicasTotal && deploy.replicasTotal > 0
                ? Math.min(
                    100,
                    Math.round(
                      ((deploy.replicasUpdated ?? 0) / deploy.replicasTotal) *
                        100,
                    ),
                  )
                : null;
            const tone = resolveStatusTone(deploy.status);
            const meterTone =
              tone === "critical" || tone === "good" || tone === "warn"
                ? tone
                : "primary";
            const short = shortenDeployMessage(deploy.message);
            const failed =
              tone === "critical" || /fail/i.test(deploy.status || "");

            return (
              <li key={deploy.id} className="px-3 py-3">
                <div className="flex items-start justify-between gap-3">
                  <div className="min-w-0">
                    <p className="truncate font-mono text-sm text-foreground">
                      {deploy.kind === "rollback" ? "rollback · " : ""}
                      {deploy.appName || deploy.id}
                      {deploy.strategy ? (
                        <span className="text-muted-foreground">
                          {" "}
                          · {deploy.strategy}
                        </span>
                      ) : null}
                    </p>
                    {short ? (
                      <p
                        className={cn(
                          "mt-1 text-xs leading-snug",
                          failed
                            ? "text-status-critical-fg"
                            : "text-muted-foreground",
                        )}
                      >
                        {short}
                      </p>
                    ) : null}
                  </div>
                  <StatusPill status={deploy.status} />
                </div>

                {pct !== null ? (
                  <div className="mt-2.5">
                    <PercentMeter
                      value={pct}
                      label="Progress"
                      detail={`${deploy.replicasUpdated ?? 0}/${deploy.replicasTotal}${
                        deploy.step ? ` · ${deploy.step}` : ""
                      }`}
                      tone={meterTone}
                      size="sm"
                    />
                  </div>
                ) : null}

                {deploy.url ? (
                  <a
                    href={deploy.url}
                    target="_blank"
                    rel="noreferrer"
                    className="mt-2 inline-block truncate font-mono text-[11px] text-muted-foreground underline-offset-2 hover:underline"
                  >
                    {deploy.url}
                  </a>
                ) : null}
              </li>
            );
          })}
        </ul>
      ) : null}
    </div>
  );
}
