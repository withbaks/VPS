"use client";

import { useState } from "react";
import Link from "next/link";
import { ChevronDownIcon } from "lucide-react";
import { Button } from "@/components/ui/button";
import { useDashboard } from "@/components/dashboard/provider";
import { HappyPathLadder, copyText } from "@/components/dashboard/happy-path";
import { DeployWizard } from "@/components/dashboard/deploy-wizard";
import { PageHeader } from "@/components/layout/page-header";
import { preferredOpenURL } from "@/lib/api";
import {
  StatusPill,
  resolveStatusTone,
} from "@/components/dashboard/status-pill";
import { PercentMeter } from "@/components/dashboard/percent-meter";
import { cn } from "cn";

type AppRow = {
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
};

function AppListItem({
  app,
  active,
  onSelect,
}: {
  app: AppRow;
  active: boolean;
  onSelect: () => void;
}) {
  const [expanded, setExpanded] = useState(false);
  const open = preferredOpenURL(app);
  const replicas = app.replicas && app.replicas > 0 ? app.replicas : 1;
  const detailId = `app-detail-${app.slug}`;

  return (
    <li className="py-4">
      <div
        className={cn(
          "rounded-xl transition",
          active ? "bg-well px-3 py-2" : "px-0",
        )}
      >
        <button
          type="button"
          onClick={onSelect}
          className="flex w-full flex-col gap-2 text-left sm:flex-row sm:items-center sm:justify-between"
        >
          <div className="min-w-0">
            <p className="font-medium text-foreground">{app.name}</p>
            {open ? (
              <a
                href={open}
                target="_blank"
                rel="noreferrer"
                onClick={(e) => e.stopPropagation()}
                className="mt-1 inline-block truncate font-mono text-sm text-avni underline-offset-2 hover:underline"
              >
                {open}
              </a>
            ) : (
              <p className="mt-1 text-sm text-muted-foreground">
                URL pending...
              </p>
            )}
            {replicas > 1 ? (
              <p className="mt-1 font-mono text-[11px] text-muted-foreground">
                ×{replicas} replicas
              </p>
            ) : null}
          </div>
          <StatusPill status={app.status} className="w-fit" />
        </button>

        <button
          type="button"
          className="mt-2 inline-flex items-center gap-1 font-mono text-[11px] text-avni hover:underline"
          aria-expanded={expanded}
          aria-controls={detailId}
          onClick={() => setExpanded((v) => !v)}
        >
          <ChevronDownIcon
            className={cn(
              "size-3.5 transition-transform",
              expanded ? "rotate-0" : "-rotate-90",
            )}
            aria-hidden="true"
          />
          {expanded ? "Hide details" : "Show details"}
        </button>

        {expanded ? (
          <div id={detailId} className="mt-3 space-y-1 border-t border-border pt-3">
            <p className="font-mono text-xs text-muted-foreground">
              {app.slug}
              {app.image ? ` · ${app.image}` : ""}
            </p>
            {app.services && app.services.length > 0 ? (
              <ul className="space-y-1">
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
                            className="text-avni underline-offset-2 hover:underline"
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
              <p className="font-mono text-[11px] text-foreground">
                repo: {app.githubRepo}@{app.githubBranch || "main"}
              </p>
            ) : null}
            {app.customDomains && app.customDomains.length > 0 ? (
              <p className="font-mono text-[11px] text-muted-foreground">
                custom: {app.customDomains.join(", ")}
              </p>
            ) : null}
            {app.previousImage ? (
              <p className="font-mono text-[11px] text-muted-foreground">
                prev: {app.previousImage}
              </p>
            ) : null}
          </div>
        ) : null}
      </div>
    </li>
  );
}

export function AppsSection() {
  const {
    apps, deploys, hint, status, state, error,
    selectedSlug, setSelectedSlug, setLogService,
    agentConnected, currentTeam,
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
        description="Connected apps and recent deploys for the active team."
        actions={
          <Button
            className="rounded-none"
            disabled={state === "error" || !agentConnected}
            onClick={() => setWizardOpen(true)}
          >
            Deploy app
          </Button>
        }
      />

      {deploySuccess ? (
        <div
          className="rounded-xl border border-status-good/50 bg-status-good/35 px-5 py-4"
          role="status"
          aria-live="polite"
        >
          <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
            <div className="min-w-0">
              <div className="flex flex-wrap items-center gap-2">
                <StatusPill
                  status={
                    successApp?.status === "running" ||
                    preferredOpenURL(deploySuccess) ||
                    deploySuccess.url
                      ? "succeeded"
                      : "queued"
                  }
                />
                <p className="text-base font-medium text-foreground">
                  {successApp?.status === "running" ||
                  preferredOpenURL(deploySuccess) ||
                  deploySuccess.url
                    ? "Deploy succeeded"
                    : "Deploy queued"}
                </p>
              </div>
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
                <Button asChild size="lg" className="rounded-none">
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
                <Button asChild size="sm" variant="outline" className="rounded-none">
                  <a href={deploySuccess.url} target="_blank" rel="noreferrer">
                    Open HTTPS
                  </a>
                </Button>
              ) : null}
              <Button
                size="sm"
                variant="outline"
                className="rounded-none"
                onClick={() => copyText(deploySuccess.trustTip)}
              >
                Copy TLS tip
              </Button>
              <Button
                size="sm"
                variant="ghost"
                className="rounded-none"
                onClick={() => setDeploySuccess(null)}
              >
                Dismiss
              </Button>
            </div>
          </div>
        </div>
      ) : null}

      <div className="grid gap-6 md:grid-cols-[1.35fr_1fr]">
        <div className="rounded-xl bg-card p-5 ring-1 ring-foreground/10">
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
            <ul className="divide-y divide-border">
              {(apps as AppRow[]).map((app) => (
                <AppListItem
                  key={app.id}
                  app={app}
                  active={app.slug === selectedSlug}
                  onSelect={() => {
                    setSelectedSlug(app.slug);
                    setLogService("");
                  }}
                />
              ))}
            </ul>
          )}
        </div>

        <div className="animate-rise-delay-2 space-y-4">
          <div className="rounded-xl bg-card p-5 ring-1 ring-foreground/10">
            <h2 className="text-base font-medium text-foreground">Deploy status</h2>

            {state === "loading" && (
              <p className="mt-4 text-sm text-muted-foreground">Loading...</p>
            )}

            {state === "ready" && deploys.length === 0 && (
              <div className="mt-4 rounded-xl bg-well px-4 py-5">
                <p className="text-sm font-medium text-foreground">Idle</p>
                <p className="mt-1 text-sm text-muted-foreground">
                  {hint ||
                    "No deploys queued. Use Deploy app to ship the hello example."}
                </p>
                <Button
                  size="sm"
                  className="mt-3 rounded-none"
                  disabled={!agentConnected}
                  onClick={() => setWizardOpen(true)}
                >
                  Deploy example hello
                </Button>
              </div>
            )}

            {state === "ready" && deploys.length > 0 && (
              <ul className="mt-4 space-y-3">
                {deploys.slice(0, 3).map((deploy: {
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
                }) => {
                  const pct =
                    deploy.replicasTotal && deploy.replicasTotal > 0
                      ? Math.min(
                          100,
                          Math.round(
                            ((deploy.replicasUpdated ?? 0) /
                              deploy.replicasTotal) *
                              100,
                          ),
                        )
                      : null;
                  const tone = resolveStatusTone(deploy.status);
                  const meterTone =
                    tone === "critical" ||
                    tone === "good" ||
                    tone === "warn"
                      ? tone
                      : "primary";
                  return (
                    <li key={deploy.id} className="rounded-xl bg-well/70 p-3">
                      <div className="flex items-center justify-between gap-2">
                        <span className="font-mono text-xs text-muted-foreground">
                          {deploy.kind === "rollback" ? "rollback · " : ""}
                          {deploy.appName || deploy.id}
                          {deploy.strategy ? ` · ${deploy.strategy}` : ""}
                        </span>
                        <StatusPill status={deploy.status} />
                      </div>
                      {pct !== null ? (
                        <div className="mt-2">
                          <PercentMeter
                            value={pct}
                            label="Rollout"
                            detail={`${deploy.replicasUpdated ?? 0}/${deploy.replicasTotal}${
                              deploy.step ? ` - ${deploy.step}` : ""
                            }`}
                            tone={meterTone}
                            size="sm"
                          />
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
                          className="mt-2 inline-block font-mono text-xs text-avni underline-offset-2 hover:underline"
                        >
                          {preferredOpenURL(deploy) || deploy.url}
                        </a>
                      ) : null}
                    </li>
                  );
                })}
              </ul>
            )}
          </div>

          <p className="font-mono text-[11px] text-muted-foreground">
            Platform health lives on{" "}
            <Link href="/" className="text-avni underline-offset-2 hover:underline">
              Overview
            </Link>
            .
          </p>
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
