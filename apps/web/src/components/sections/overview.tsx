"use client";

import Link from "next/link";
import { Badge } from "@/components/ui/badge";
import { PageHeader } from "@/components/layout/page-header";
import { useDashboard } from "@/components/dashboard/provider";
import { Button } from "@/components/ui/button";
import {
  CopyTeamLoginButton,
  HappyPathLadder,
} from "@/components/dashboard/happy-path";
import { DeployWizard } from "@/components/dashboard/deploy-wizard";

export function OverviewSection() {
  const {
    apps,
    state,
    error,
    status,
    github,
    deploys,
    previews,
    addons,
    models,
    policy,
    getApiBase,
    selectedSlug,
    setSelectedSlug,
    setLogService,
    currentTeam,
    agentConnected,
    wizardOpen,
    setWizardOpen,
    onWizardSuccess,
  } = useDashboard();

  const running = apps.filter((a) => a.status === "running").length;
  const latest = deploys[0];
  const healthyEmpty =
    state === "ready" &&
    apps.length === 0 &&
    Boolean(status) &&
    agentConnected;

  return (
    <div className="animate-rise space-y-8">
      <PageHeader
        title="Overview"
        description="Platform health and a short apps summary. Use the sidebar for deploy, logs, data, and team work."
        badge={
          <Badge variant="outline" className="rounded-md font-mono text-[11px]">
            {status
              ? `${status.phase ?? "ready"} · ${status.store ?? "store"}`
              : "offline"}
          </Badge>
        }
        actions={
          <div className="flex flex-wrap gap-2">
            <Button
              className="rounded-md"
              disabled={state === "error" || !agentConnected}
              onClick={() => setWizardOpen(true)}
            >
              Deploy app
            </Button>
            <CopyTeamLoginButton />
          </div>
        }
      />

      <div className="grid gap-6 lg:grid-cols-[1.2fr_1fr]">
        <div className="space-y-4">
          <div className="flex items-center justify-between gap-3">
            <h2 className="text-lg font-medium text-foreground">Apps</h2>
            <Link
              href="/apps"
              className="font-mono text-xs text-muted-foreground underline-offset-2 hover:underline"
            >
              View all
            </Link>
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
            <ul className="divide-y divide-border rounded-lg border border-border">
              {apps.slice(0, 5).map((app) => {
                const active = app.slug === selectedSlug;
                return (
                  <li key={app.id}>
                    <button
                      type="button"
                      onClick={() => {
                        setSelectedSlug(app.slug);
                        setLogService("");
                      }}
                      className={`flex w-full items-center justify-between gap-3 px-4 py-3 text-left transition ${
                        active ? "bg-secondary" : "hover:bg-muted/60"
                      }`}
                    >
                      <div className="min-w-0">
                        <p className="font-medium text-foreground">{app.name}</p>
                        <p className="truncate font-mono text-xs text-muted-foreground">
                          {app.slug}
                          {app.httpUrl || app.url
                            ? ` · ${app.httpUrl || app.url}`
                            : ""}
                        </p>
                      </div>
                      <Badge variant="outline" className="rounded-md capitalize">
                        {app.status}
                      </Badge>
                    </button>
                  </li>
                );
              })}
            </ul>
          )}

          <p className="font-mono text-[11px] text-muted-foreground">
            {running}/{apps.length} running · API {getApiBase()}
          </p>
        </div>

        <div className="space-y-4 rounded-lg border border-border p-5">
          <h2 className="text-lg font-medium text-foreground">Platform</h2>
          {status ? (
            <dl className="space-y-2 text-sm">
              <div className="flex justify-between gap-3">
                <dt className="text-muted-foreground">Control plane</dt>
                <dd className="font-mono">{status.controlPlane}</dd>
              </div>
              <div className="flex justify-between gap-3">
                <dt className="text-muted-foreground">Agent</dt>
                <dd className="font-mono">{status.agent}</dd>
              </div>
              <div className="flex justify-between gap-3">
                <dt className="text-muted-foreground">GitHub</dt>
                <dd className="font-mono">
                  {github?.connected
                    ? `${github.mode}@${github.login}`
                    : "offline"}
                </dd>
              </div>
              <div className="flex justify-between gap-3">
                <dt className="text-muted-foreground">Previews</dt>
                <dd className="font-mono">
                  {status.previews?.activePreviews ?? previews.length} active
                </dd>
              </div>
              <div className="flex justify-between gap-3">
                <dt className="text-muted-foreground">Addons</dt>
                <dd className="font-mono">
                  {status.addons
                    ? `${status.addons.running ?? 0}/${status.addons.count ?? 0}`
                    : `${addons.filter((a) => a.status === "running").length}/${addons.length}`}
                </dd>
              </div>
              <div className="flex justify-between gap-3">
                <dt className="text-muted-foreground">Models</dt>
                <dd className="font-mono text-avni">
                  {status.models
                    ? `${status.models.running ?? 0}/${status.models.count ?? 0}`
                    : `${models.filter((m) => m.status === "running").length}/${models.length}`}
                </dd>
              </div>
              <div className="flex justify-between gap-3">
                <dt className="text-muted-foreground">Policy</dt>
                <dd className="font-mono text-[11px]">
                  {(
                    policy?.productionBranches ??
                    status.previews?.productionBranches ?? ["main"]
                  ).join(",")}
                  →prod
                </dd>
              </div>
              <div className="flex justify-between gap-3">
                <dt className="text-muted-foreground">Latest deploy</dt>
                <dd className="truncate font-mono text-[11px]">
                  {latest
                    ? `${latest.appName || latest.id} · ${latest.status}`
                    : "idle"}
                </dd>
              </div>
              {status.message ? (
                <p className="pt-2 text-sm leading-relaxed text-muted-foreground">
                  {status.message}
                </p>
              ) : null}
            </dl>
          ) : (
            <p className="text-sm text-muted-foreground">
              Status unavailable until the API is reachable.
            </p>
          )}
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
