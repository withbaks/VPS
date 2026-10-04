"use client";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { useDashboard } from "@/components/dashboard/provider";
import { HappyPathLadder, copyText } from "@/components/dashboard/happy-path";
import { DeployWizard } from "@/components/dashboard/deploy-wizard";
import { PageHeader } from "@/components/layout/page-header";
import { preferredOpenURL } from "@/lib/api";

export function AppsSection() {
  const {
    apps, deploys, hint, status, github, state, error,
    selectedSlug, setSelectedSlug, setLogService,
    addons, models, previews, policy, agentConnected, currentTeam,
    wizardOpen, setWizardOpen, deploySuccess, setDeploySuccess, onWizardSuccess,
  } = useDashboard();

  const healthyEmpty =
    state === "ready" &&
    apps.length === 0 &&
    Boolean(status) &&
    agentConnected;

  const successApp =
    deploySuccess &&
    apps.find((a: { slug: string }) => a.slug === deploySuccess.slug);

  return (
    <div className="animate-rise space-y-6">
      <PageHeader
        title="Apps"
        description="Connected apps, deploy status, and platform snapshot for the active team."
        actions={
          <Button
            className="rounded-md"
            disabled={state === "error" || !agentConnected}
            onClick={() => setWizardOpen(true)}
          >
            Deploy app
          </Button>
        }
      />

      {deploySuccess ? (
        <div
          className="rounded-lg border border-border bg-muted/60 px-5 py-4"
          role="status"
          aria-live="polite"
        >
          <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
            <div className="min-w-0">
              <p className="text-base font-medium text-foreground">
                {successApp?.status === "running" ||
                preferredOpenURL(deploySuccess) ||
                deploySuccess.url
                  ? "Deploy succeeded"
                  : "Deploy queued"}
              </p>
              <p className="mt-1 font-mono text-xs text-muted-foreground">
                {deploySuccess.slug}
                {preferredOpenURL(deploySuccess)
                  ? ` · ${preferredOpenURL(deploySuccess)}`
                  : ""}
              </p>
              <p className="mt-2 text-xs leading-relaxed text-muted-foreground">
                Primary link is HTTP (no cert warning). HTTPS tip:{" "}
                <code className="font-mono">{deploySuccess.trustTip}</code>
              </p>
            </div>
            <div className="flex flex-wrap gap-2">
              {preferredOpenURL(deploySuccess) ? (
                <Button asChild size="lg" className="rounded-md">
                  <a
                    href={preferredOpenURL(deploySuccess)}
                    target="_blank"
                    rel="noreferrer"
                  >
                    Open URL
                  </a>
                </Button>
              ) : null}
              {deploySuccess.url &&
              deploySuccess.httpUrl &&
              deploySuccess.url !== deploySuccess.httpUrl ? (
                <Button asChild size="sm" variant="outline" className="rounded-md">
                  <a href={deploySuccess.url} target="_blank" rel="noreferrer">
                    Open HTTPS
                  </a>
                </Button>
              ) : null}
              <Button
                size="sm"
                variant="outline"
                className="rounded-md"
                onClick={() => copyText(deploySuccess.trustTip)}
              >
                Copy TLS tip
              </Button>
              <Button
                size="sm"
                variant="ghost"
                className="rounded-md"
                onClick={() => setDeploySuccess(null)}
              >
                Dismiss
              </Button>
            </div>
          </div>
        </div>
      ) : null}

      <div className="grid gap-6 md:grid-cols-[1.35fr_1fr]">
          <div className="rounded-lg border border-border p-5">
            <div className="mb-4 flex items-center justify-between gap-3">
              <h2 className="text-base font-medium text-foreground">Apps list</h2>
              <span className="font-mono text-xs text-muted-foreground">
                {state === "loading" ? "..." : `${apps.length} connected`}
              </span>
            </div>

            {state === "loading" && (
              <p className="text-sm text-muted-foreground">
                Checking the control plane...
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
              <HappyPathLadder
                teamSlug={currentTeam}
                showWrongTeamHint={healthyEmpty}
                onDeployClick={() => setWizardOpen(true)}
              />
            )}

            {state === "ready" && apps.length > 0 && (
              <ul className="divide-y divide-border">
                {apps.map((app: {
                  id: string;
                  slug: string;
                  name: string;
                  status: string;
                  url?: string;
                  httpUrl?: string;
                  image?: string;
                  replicas?: number;
                  services?: Array<{
                    name: string;
                    primary?: boolean;
                    public?: boolean;
                    status?: string;
                    url?: string;
                    httpUrl?: string;
                    networkAlias?: string;
                    port?: number;
                  }>;
                  githubRepo?: string;
                  githubBranch?: string;
                  customDomains?: string[];
                  previousImage?: string;
                }) => {
                  const active = app.slug === selectedSlug;
                  const open = preferredOpenURL(app);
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
                          {open ? (
                            <a
                              href={open}
                              target="_blank"
                              rel="noreferrer"
                              onClick={(e) => e.stopPropagation()}
                              className="mt-1 inline-block truncate font-mono text-sm text-foreground underline-offset-2 hover:underline"
                            >
                              {open}
                            </a>
                          ) : (
                            <p className="mt-1 text-sm text-muted-foreground">
                              URL pending...
                            </p>
                          )}
                          {app.services && app.services.length > 0 ? (
                            <ul className="mt-2 space-y-1">
                              {app.services.map((svc) => {
                                const svcOpen = preferredOpenURL(svc);
                                return (
                                <li
                                  key={svc.name}
                                  className="font-mono text-[11px] text-foreground"
                                >
                                  {svc.name}
                                  {svc.primary ? " ★" : ""} ·{" "}
                                  {svc.public ? "public" : "private"}
                                  {svc.status ? ` · ${svc.status}` : ""}
                                  {svcOpen ? (
                                    <>
                                      {" · "}
                                      <a
                                        href={svcOpen}
                                        target="_blank"
                                        rel="noreferrer"
                                        onClick={(e) => e.stopPropagation()}
                                        className="text-foreground underline-offset-2 hover:underline"
                                      >
                                        {svcOpen}
                                      </a>
                                    </>
                                  ) : !svc.public && svc.networkAlias ? (
                                    <> · dns://{svc.networkAlias}:{svc.port}</>
                                  ) : null}
                                </li>
                                );
                              })}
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
                <p className="mt-4 text-sm text-muted-foreground">Loading...</p>
              )}

              {state === "ready" && deploys.length === 0 && (
                <div className="mt-4 rounded-lg bg-secondary/70 px-4 py-5">
                  <p className="text-sm font-medium text-foreground">Idle</p>
                  <p className="mt-1 text-sm text-muted-foreground">
                    {hint ||
                      "No deploys queued. Use Deploy app to ship the hello example."}
                  </p>
                  <Button
                    size="sm"
                    className="mt-3 rounded-md"
                    disabled={!agentConnected}
                    onClick={() => setWizardOpen(true)}
                  >
                    Deploy example hello
                  </Button>
                </div>
              )}

              {state === "ready" && deploys.length > 0 && (
                <ul className="mt-4 space-y-3">
                  {deploys.slice(0, 8).map((deploy: {
                    id: string;
                    kind?: string;
                    appName?: string;
                    status: string;
                    strategy?: string;
                    replicasTotal?: number;
                    replicasUpdated?: number;
                    step?: string;
                    message: string;
                    url?: string;
                  }) => (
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
                      {preferredOpenURL(deploy) || deploy.url ? (
                        <a
                          href={preferredOpenURL(deploy) || deploy.url}
                          target="_blank"
                          rel="noreferrer"
                          className="mt-2 inline-block font-mono text-xs text-foreground underline-offset-2 hover:underline"
                        >
                          {preferredOpenURL(deploy) || deploy.url}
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
                        : `${addons.filter((a: { status: string }) => a.status === "running").length}/${addons.length}`}
                    </dd>
                  </div>
                  <div className="flex justify-between gap-3">
                    <dt className="text-muted-foreground">Models</dt>
                    <dd className="font-mono text-foreground">
                      {status.models
                        ? `${status.models.running ?? 0}/${status.models.count ?? 0} running`
                        : `${models.filter((m: { status: string }) => m.status === "running").length}/${models.length}`}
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
                    <dd className="font-mono">{status.baseDomain ?? "..."}</dd>
                  </div>
                  <div className="flex justify-between gap-3">
                    <dt className="text-muted-foreground">TLS</dt>
                    <dd className="font-mono text-foreground">
                      {status.tlsMode ?? "..."}
                    </dd>
                  </div>
                  {status.exampleAppHTTPURL || status.exampleAppURL ? (
                    <div className="flex justify-between gap-3">
                      <dt className="text-muted-foreground">App URL</dt>
                      <dd className="truncate font-mono text-foreground">
                        {status.exampleAppHTTPURL || status.exampleAppURL}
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

      <DeployWizard
        open={wizardOpen}
        onOpenChange={setWizardOpen}
        onSuccess={onWizardSuccess}
        disabled={!agentConnected}
      />
    </div>
  );
}
