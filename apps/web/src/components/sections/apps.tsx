"use client";

import { Badge } from "@/components/ui/badge";
import { useDashboard } from "@/components/dashboard/provider";
import { PageHeader } from "@/components/layout/page-header";

export function AppsSection() {
  const {
    apps, deploys, hint, status, github, state, error,
    selectedSlug, setSelectedSlug, setLogService,
    addons, models, previews, policy, agentConnected,
  } = useDashboard();

  return (
    <div className="animate-rise space-y-6">
      <PageHeader
        title="Apps"
        description="Connected apps, deploy status, and platform snapshot for the active team."
      />
      <div className="grid gap-6 md:grid-cols-[1.35fr_1fr]">
          <div className="rounded-lg border border-border p-5">
            <div className="mb-4 flex items-center justify-between gap-3">
              <h2 className="text-base font-medium text-foreground">Apps list</h2>
              <span className="font-mono text-xs text-muted-foreground">
                {state === "loading" ? "…" : `${apps.length} connected`}
              </span>
            </div>

            {state === "loading" && (
              <p className="text-sm text-muted-foreground">
                Checking the control plane…
              </p>
            )}

            {state === "error" && (
              <div className="rounded-lg border border-destructive/30 bg-destructive/5 p-4">
                <p className="text-sm font-medium text-destructive">
                  Control plane unreachable
                </p>
                <p className="mt-1 text-sm text-muted-foreground">{error}</p>
                <p className="mt-3 font-mono text-xs text-muted-foreground">
                  Fresh box: make bootstrap && baks doctor
                </p>
              </div>
            )}

            {state === "ready" && apps.length === 0 && (
              <div className="rounded-lg border border-dashed border-border bg-muted px-5 py-8">
                <p className="text-xl text-foreground">No apps yet</p>
                <p className="mt-2 max-w-md text-sm leading-relaxed text-muted-foreground">
                  Bootstrap the control plane, log in, then ship the sample app.
                  Soft-auth lists the seeded personal team only.
                </p>
                <ol className="mt-5 space-y-2 font-mono text-xs text-foreground">
                  <li>1. make bootstrap   # or: baks init</li>
                  <li>2. baks doctor</li>
                  <li>3. baks login --email you@example.com</li>
                  <li>4. baks deploy --name hello --dir examples/hello</li>
                </ol>
              </div>
            )}

            {state === "ready" && apps.length > 0 && (
              <ul className="divide-y divide-border">
                {apps.map((app) => {
                  const active = app.slug === selectedSlug;
                  return (
                    <li key={app.id} className="py-4">
                      <button
                        type="button"
                        onClick={() => {
                          setSelectedSlug(app.slug);
                          setLogService("");
                        }}
                        className={`flex w-full flex-col gap-2 rounded-lg text-left transition sm:flex-row sm:items-center sm:justify-between ${
                          active ? "bg-secondary/70 px-3 py-2" : "px-0"
                        }`}
                      >
                        <div className="min-w-0">
                          <p className="font-medium text-foreground">{app.name}</p>
                          <p className="font-mono text-xs text-muted-foreground">
                            {app.slug}
                            {` · ×${app.replicas && app.replicas > 0 ? app.replicas : 1}`}
                            {app.services && app.services.length > 0
                              ? ` · ${app.services.length} services`
                              : app.image
                                ? ` · ${app.image}`
                                : ""}
                          </p>
                          {app.url ? (
                            <a
                              href={app.url}
                              target="_blank"
                              rel="noreferrer"
                              onClick={(e) => e.stopPropagation()}
                              className="mt-1 inline-block truncate font-mono text-sm text-foreground underline-offset-2 hover:underline"
                            >
                              {app.url}
                            </a>
                          ) : (
                            <p className="mt-1 text-sm text-muted-foreground">
                              HTTPS URL pending…
                            </p>
                          )}
                          {app.services && app.services.length > 0 ? (
                            <ul className="mt-2 space-y-1">
                              {app.services.map((svc) => (
                                <li
                                  key={svc.name}
                                  className="font-mono text-[11px] text-foreground"
                                >
                                  {svc.name}
                                  {svc.primary ? " ★" : ""} ·{" "}
                                  {svc.public ? "public" : "private"}
                                  {svc.status ? ` · ${svc.status}` : ""}
                                  {svc.url ? (
                                    <>
                                      {" · "}
                                      <a
                                        href={svc.url}
                                        target="_blank"
                                        rel="noreferrer"
                                        onClick={(e) => e.stopPropagation()}
                                        className="text-foreground underline-offset-2 hover:underline"
                                      >
                                        {svc.url}
                                      </a>
                                    </>
                                  ) : !svc.public && svc.networkAlias ? (
                                    <> · dns://{svc.networkAlias}:{svc.port}</>
                                  ) : null}
                                </li>
                              ))}
                            </ul>
                          ) : null}
                          {app.githubRepo ? (
                            <p className="mt-1 font-mono text-[11px] text-foreground">
                              repo: {app.githubRepo}@{app.githubBranch || "main"}
                            </p>
                          ) : null}
                          {app.customDomains && app.customDomains.length > 0 ? (
                            <p className="mt-1 font-mono text-[11px] text-muted-foreground">
                              custom: {app.customDomains.join(", ")}
                            </p>
                          ) : null}
                          {app.previousImage ? (
                            <p className="mt-1 font-mono text-[11px] text-muted-foreground">
                              prev: {app.previousImage}
                            </p>
                          ) : null}
                        </div>
                        <Badge
                          variant="outline"
                          className="w-fit rounded-md capitalize"
                        >
                          {app.status}
                        </Badge>
                      </button>
                    </li>
                  );
                })}
              </ul>
            )}
          </div>

          <div className="animate-rise-delay-2 space-y-6">
            <div className="rounded-lg border border-border p-5">
              <h2 className="text-base font-medium text-foreground">Deploy status</h2>

              {state === "loading" && (
                <p className="mt-4 text-sm text-muted-foreground">Loading…</p>
              )}

              {state === "ready" && deploys.length === 0 && (
                <div className="mt-4 rounded-lg bg-secondary/70 px-4 py-5">
                  <p className="text-sm font-medium text-foreground">Idle</p>
                  <p className="mt-1 text-sm text-muted-foreground">
                    {hint ||
                      "No deploys queued. Run baks deploy when you are ready."}
                  </p>
                </div>
              )}

              {state === "ready" && deploys.length > 0 && (
                <ul className="mt-4 space-y-3">
                  {deploys.slice(0, 8).map((deploy) => (
                    <li key={deploy.id} className="rounded-lg bg-secondary/60 p-3">
                      <div className="flex items-center justify-between gap-2">
                        <span className="font-mono text-xs text-muted-foreground">
                          {deploy.kind === "rollback" ? "rollback · " : ""}
                          {deploy.appName || deploy.id}
                          {deploy.strategy ? ` · ${deploy.strategy}` : ""}
                        </span>
                        <Badge className="rounded-md capitalize">
                          {deploy.status}
                        </Badge>
                      </div>
                      {deploy.replicasTotal && deploy.replicasTotal > 0 ? (
                        <div className="mt-2">
                          <div className="flex items-center justify-between font-mono text-[11px] text-muted-foreground">
                            <span>
                              Rollout {deploy.replicasUpdated ?? 0}/
                              {deploy.replicasTotal}
                              {deploy.step ? ` - ${deploy.step}` : ""}
                            </span>
                            <span>
                              {Math.min(
                                100,
                                Math.round(
                                  ((deploy.replicasUpdated ?? 0) /
                                    deploy.replicasTotal) *
                                    100,
                                ),
                              )}
                              %
                            </span>
                          </div>
                          <div className="mt-1 h-1.5 overflow-hidden rounded-full bg-border/70">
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
                      <p className="mt-2 text-sm text-muted-foreground">
                        {deploy.message}
                      </p>
                      {deploy.url ? (
                        <a
                          href={deploy.url}
                          target="_blank"
                          rel="noreferrer"
                          className="mt-2 inline-block font-mono text-xs text-foreground underline-offset-2 hover:underline"
                        >
                          {deploy.url}
                        </a>
                      ) : null}
                    </li>
                  ))}
                </ul>
              )}
            </div>

            <div className="rounded-lg border border-border p-5">
              <h2 className="text-base font-medium text-foreground">Platform</h2>
              {status ? (
                <dl className="mt-4 space-y-2 text-sm">
                  <div className="flex justify-between gap-3">
                    <dt className="text-muted-foreground">Control plane</dt>
                    <dd className="font-mono text-foreground">{status.controlPlane}</dd>
                  </div>
                  <div className="flex justify-between gap-3">
                    <dt className="text-muted-foreground">Store</dt>
                    <dd className="font-mono text-foreground">
                      {status.store ?? "unknown"}
                    </dd>
                  </div>
                  <div className="flex justify-between gap-3">
                    <dt className="text-muted-foreground">Agent</dt>
                    <dd
                      className={`font-mono ${agentConnected ? "text-foreground" : "text-foreground"}`}
                    >
                      {status.agent}
                    </dd>
                  </div>
                  <div className="flex justify-between gap-3">
                    <dt className="text-muted-foreground">Phase</dt>
                    <dd className="font-mono">{status.phase}</dd>
                  </div>
                  <div className="flex justify-between gap-3">
                    <dt className="text-muted-foreground">GitHub</dt>
                    <dd className="font-mono text-foreground">
                      {github?.connected
                        ? `${github.mode}@${github.login}`
                        : "offline"}
                    </dd>
                  </div>
                  <div className="flex justify-between gap-3">
                    <dt className="text-muted-foreground">Previews</dt>
                    <dd className="font-mono text-foreground">
                      {status.previews?.activePreviews ?? previews.length} active
                    </dd>
                  </div>
                  <div className="flex justify-between gap-3">
                    <dt className="text-muted-foreground">Policy</dt>
                    <dd className="font-mono text-[11px] text-foreground">
                      {(policy?.productionBranches ??
                        status.previews?.productionBranches ??
                        ["main"]
                      ).join(",")}
                      →prod
                    </dd>
                  </div>
                  <div className="flex justify-between gap-3">
                    <dt className="text-muted-foreground">Addons</dt>
                    <dd className="font-mono text-foreground">
                      {status.addons
                        ? `${status.addons.running ?? 0}/${status.addons.count ?? 0} running`
                        : `${addons.filter((a) => a.status === "running").length}/${addons.length}`}
                    </dd>
                  </div>
                  <div className="flex justify-between gap-3">
                    <dt className="text-muted-foreground">Models</dt>
                    <dd className="font-mono text-foreground">
                      {status.models
                        ? `${status.models.running ?? 0}/${status.models.count ?? 0} running`
                        : `${models.filter((m) => m.status === "running").length}/${models.length}`}
                    </dd>
                  </div>
                  <div className="flex justify-between gap-3">
                    <dt className="text-muted-foreground">Metrics</dt>
                    <dd className="font-mono text-foreground">
                      {status.metrics?.collecting
                        ? `collecting · ${status.metrics.recentSamples ?? 0}`
                        : "waiting"}
                    </dd>
                  </div>
                  <div className="flex justify-between gap-3">
                    <dt className="text-muted-foreground">Scaling</dt>
                    <dd className="font-mono text-foreground">
                      {status.scaling
                        ? `${status.scaling.totalReplicas ?? 0} replicas · max ${status.scaling.maxReplicas ?? 16}`
                        : "single-host"}
                    </dd>
                  </div>
                  <div className="flex justify-between gap-3">
                    <dt className="text-muted-foreground">Rollouts</dt>
                    <dd className="font-mono text-foreground">
                      {status.rollouts
                        ? `${status.rollouts.defaultWhenN ?? "rolling"} when N>1`
                        : "rolling"}
                    </dd>
                  </div>
                  <div className="flex justify-between gap-3">
                    <dt className="text-muted-foreground">Base domain</dt>
                    <dd className="font-mono">{status.baseDomain ?? "…"}</dd>
                  </div>
                  <div className="flex justify-between gap-3">
                    <dt className="text-muted-foreground">TLS</dt>
                    <dd className="font-mono text-foreground">
                      {status.tlsMode ?? "…"}
                    </dd>
                  </div>
                  {status.exampleAppURL ? (
                    <div className="flex justify-between gap-3">
                      <dt className="text-muted-foreground">App URL</dt>
                      <dd className="truncate font-mono text-foreground">
                        {status.exampleAppURL}
                      </dd>
                    </div>
                  ) : null}
                  {status.tlsNote ? (
                    <p className="pt-2 text-xs leading-relaxed text-muted-foreground">
                      {status.tlsNote}
                    </p>
                  ) : null}
                  <p className="pt-2 text-sm leading-relaxed text-muted-foreground">
                    {status.message}
                  </p>
                </dl>
              ) : (
                <p className="mt-4 text-sm text-muted-foreground">
                  Status unavailable until the API is reachable.
                </p>
              )}
            </div>
          </div>
      </div>
    </div>
  );
}
