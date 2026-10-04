"use client";

import { useState } from "react";
import Link from "next/link";
import { ChevronDownIcon } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { PageHeader } from "@/components/layout/page-header";
import { useDashboard } from "@/components/dashboard/provider";
import { Button } from "@/components/ui/button";
import {
  CopyTeamLoginButton,
  HappyPathLadder,
} from "@/components/dashboard/happy-path";
import { DeployWizard } from "@/components/dashboard/deploy-wizard";
import { StatusPill } from "@/components/dashboard/status-pill";
import { cn } from "cn";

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

  const [platformOpen, setPlatformOpen] = useState(false);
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
              className="rounded-none"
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
              className="font-mono text-xs text-avni underline-offset-2 hover:underline"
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
            <div className="rounded-xl border border-destructive/30 bg-destructive/5 p-4">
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
            <ul className="divide-y divide-border rounded-xl bg-card ring-1 ring-foreground/10">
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
                        active ? "bg-well" : "hover:bg-muted/60"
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
                      <StatusPill status={app.status} />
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

        <div className="space-y-4 rounded-xl bg-card p-5 ring-1 ring-foreground/10">
          <h2 className="text-lg font-medium text-foreground">Platform</h2>
          {status ? (
            <dl className="space-y-2 text-sm">
              <div className="flex items-center justify-between gap-3">
                <dt className="text-muted-foreground">Control plane</dt>
                <dd>
                  <StatusPill status={status.controlPlane || "ok"} />
                </dd>
              </div>
              <div className="flex items-center justify-between gap-3">
                <dt className="text-muted-foreground">Agent</dt>
                <dd>
                  <StatusPill
                    status={
                      agentConnected
                        ? status.agent || "connected"
                        : "not_connected"
                    }
                    label={
                      agentConnected
                        ? status.agent || "connected"
                        : "not connected"
                    }
                  />
                </dd>
              </div>
              <div className="flex items-center justify-between gap-3">
                <dt className="text-muted-foreground">TLS</dt>
                <dd>
                  <StatusPill
                    status={status.tlsMode || "missing"}
                    label={status.tlsMode || "missing"}
                    tone={
                      status.tlsMode
                        ? status.tlsMode.toLowerCase().includes("off")
                          ? "warn"
                          : "good"
                        : "serious"
                    }
                  />
                </dd>
              </div>
              <div className="flex items-center justify-between gap-3">
                <dt className="text-muted-foreground">Latest deploy</dt>
                <dd className="flex min-w-0 items-center gap-2">
                  {latest ? (
                    <>
                      <span className="truncate font-mono text-[11px]">
                        {latest.appName || latest.id}
                      </span>
                      <StatusPill status={latest.status} />
                    </>
                  ) : (
                    <span className="font-mono text-[11px]">idle</span>
                  )}
                </dd>
              </div>

              <div className="pt-2">
                <button
                  type="button"
                  className="inline-flex items-center gap-1 font-mono text-[11px] text-avni hover:underline"
                  aria-expanded={platformOpen}
                  aria-controls="overview-platform-details"
                  onClick={() => setPlatformOpen((v) => !v)}
                >
                  <ChevronDownIcon
                    className={cn(
                      "size-3.5 transition-transform",
                      platformOpen ? "rotate-0" : "-rotate-90",
                    )}
                    aria-hidden="true"
                  />
                  {platformOpen ? "Hide platform details" : "Platform details"}
                </button>
                {platformOpen ? (
                  <dl
                    id="overview-platform-details"
                    className="mt-3 space-y-2 rounded-lg bg-well px-3 py-3"
                  >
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
                        {status.previews?.activePreviews ?? previews.length}{" "}
                        active
                      </dd>
                    </div>
                    <div className="flex justify-between gap-3">
                      <dt className="text-muted-foreground">Addons</dt>
                      <dd className="font-mono text-foreground">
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
                      <dd className="font-mono text-[11px] text-foreground">
                        {(
                          policy?.productionBranches ??
                          status.previews?.productionBranches ?? ["main"]
                        ).join(",")}
                        →prod
                      </dd>
                    </div>
                  </dl>
                ) : null}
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
