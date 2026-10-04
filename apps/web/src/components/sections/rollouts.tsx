"use client";

import { Badge } from "@/components/ui/badge";
import { PageHeader } from "@/components/layout/page-header";
import { useDashboard } from "@/components/dashboard/provider";

export function RolloutsSection() {
  const { deploys, state, hint, status } = useDashboard();

  return (
    <div className="animate-rise">
      <PageHeader
        title="Rollouts"
        description="Live deploy and rollback activity from the Postgres-backed control plane. Redeploys with N>1 use rolling by default."
        badge={
          <Badge variant="outline" className="rounded-md font-mono text-[11px]">
            {status?.rollouts
              ? `${status.rollouts.defaultWhenN ?? "rolling"} when N>1`
              : "rolling"}
          </Badge>
        }
      />

      {state === "loading" && (
        <p className="text-sm text-muted-foreground">Loading…</p>
      )}

      {state === "ready" && deploys.length === 0 && (
        <div className="rounded-lg border border-border bg-secondary px-4 py-5">
          <p className="text-sm font-medium text-foreground">Idle</p>
          <p className="mt-1 text-sm text-muted-foreground">
            {hint || "No deploys queued. Run baks deploy when you are ready."}
          </p>
        </div>
      )}

      {state === "ready" && deploys.length > 0 && (
        <ul className="space-y-3">
          {deploys.slice(0, 12).map((deploy) => (
            <li key={deploy.id} className="rounded-lg border border-border p-4">
              <div className="flex items-center justify-between gap-2">
                <span className="font-mono text-xs text-muted-foreground">
                  {deploy.kind === "rollback" ? "rollback · " : ""}
                  {deploy.appName || deploy.id}
                  {deploy.strategy ? ` · ${deploy.strategy}` : ""}
                </span>
                <Badge className="rounded-md capitalize">{deploy.status}</Badge>
              </div>
              {deploy.replicasTotal && deploy.replicasTotal > 0 ? (
                <div className="mt-2">
                  <div className="flex items-center justify-between font-mono text-[11px] text-muted-foreground">
                    <span>
                      Rollout {deploy.replicasUpdated ?? 0}/{deploy.replicasTotal}
                      {deploy.step ? ` - ${deploy.step}` : ""}
                    </span>
                    <span>
                      {Math.min(
                        100,
                        Math.round(
                          ((deploy.replicasUpdated ?? 0) / deploy.replicasTotal) *
                            100,
                        ),
                      )}
                      %
                    </span>
                  </div>
                  <div className="mt-1 h-1.5 overflow-hidden rounded-full bg-border">
                    <div
                      className="h-full rounded-full bg-primary transition-all duration-500"
                      style={{
                        width: `${Math.min(
                          100,
                          Math.round(
                            ((deploy.replicasUpdated ?? 0) /
                              deploy.replicasTotal) *
                              100,
                          ),
                        )}%`,
                      }}
                    />
                  </div>
                </div>
              ) : null}
              <p className="mt-2 text-sm text-muted-foreground">{deploy.message}</p>
              {deploy.url ? (
                <a
                  href={deploy.url}
                  target="_blank"
                  rel="noreferrer"
                  className="mt-2 inline-block font-mono text-xs underline-offset-2 hover:underline"
                >
                  {deploy.url}
                </a>
              ) : null}
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
