"use client";

import { useState } from "react";
import Link from "next/link";
import {
  CopyIcon,
  ExternalLinkIcon,
  RocketIcon,
  RotateCcwIcon,
  TerminalIcon,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import { useToast } from "@/components/ui/toast";
import { useDashboard } from "@/components/dashboard/provider";
import { copyText } from "@/components/dashboard/happy-path";
import { PercentMeter } from "@/components/dashboard/percent-meter";
import {
  StatusPill,
  resolveStatusTone,
} from "@/components/dashboard/status-pill";
import { preferredOpenURL, rollbackApp } from "@/lib/api";
import { shortenDeployMessage } from "@/lib/deploy-message";
import { cn } from "cn";

export type DeployListApp = {
  slug: string;
  name: string;
  previousImage?: string;
  services?: Array<{ previousImage?: string }>;
};

export type DeployListRow = {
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
  httpUrl?: string;
};

export function deployFailed(status: string): boolean {
  const tone = resolveStatusTone(status);
  return tone === "critical" || /fail|error|crash/i.test(status || "");
}

function findAppForDeploy(
  deploy: DeployListRow,
  apps: DeployListApp[],
): DeployListApp | undefined {
  const key = (deploy.appName || "").toLowerCase();
  if (!key) return undefined;
  return apps.find(
    (a) => a.name.toLowerCase() === key || a.slug.toLowerCase() === key,
  );
}

function appCanRollback(app: DeployListApp | undefined): boolean {
  if (!app) return false;
  return (
    Boolean(app.previousImage) ||
    Boolean(app.services?.some((s) => s.previousImage))
  );
}

export function DeployListItem({
  deploy,
  apps,
  onSelectApp,
  onRedeploy,
}: {
  deploy: DeployListRow;
  apps: DeployListApp[];
  onSelectApp: (slug: string) => void;
  onRedeploy: (slug: string) => void;
}) {
  const { agentConnected, refreshAppsAndDeploys } = useDashboard();
  const { toast } = useToast();
  const [rollbackBusy, setRollbackBusy] = useState(false);

  const pct =
    deploy.replicasTotal && deploy.replicasTotal > 0
      ? Math.min(
          100,
          Math.round(
            ((deploy.replicasUpdated ?? 0) / deploy.replicasTotal) * 100,
          ),
        )
      : null;
  const tone = resolveStatusTone(deploy.status);
  const meterTone =
    tone === "critical" || tone === "good" || tone === "warn"
      ? tone
      : "primary";
  const short = shortenDeployMessage(deploy.message);
  const failed = deployFailed(deploy.status);
  const deployUrl = preferredOpenURL(deploy) || deploy.url;
  const app = findAppForDeploy(deploy, apps);
  const canRollback = appCanRollback(app);

  async function handleRollback() {
    if (!app || !canRollback || rollbackBusy) return;
    setRollbackBusy(true);
    try {
      onSelectApp(app.slug);
      const res = await rollbackApp(app.slug);
      toast(`Rollback queued: ${res.deploy.id}`, { tone: "good" });
      await refreshAppsAndDeploys();
    } catch (err) {
      toast(err instanceof Error ? err.message : "Rollback failed", {
        tone: "critical",
      });
    } finally {
      setRollbackBusy(false);
    }
  }

  async function handleCopyId() {
    await copyText(deploy.id);
    toast("Deploy ID copied");
  }

  return (
    <li className="px-4 py-3">
      <div className="flex items-start justify-between gap-2">
        <div className="min-w-0">
          <p className="truncate font-mono text-xs text-foreground">
            {deploy.kind === "rollback" ? "rollback · " : ""}
            {deploy.appName || deploy.id}
            {deploy.strategy ? ` · ${deploy.strategy}` : ""}
          </p>
          {short ? (
            <p
              className={cn(
                "mt-0.5 text-[11px] leading-snug",
                failed ? "text-status-critical-fg" : "text-muted-foreground",
              )}
            >
              {short}
            </p>
          ) : null}
        </div>
        <StatusPill status={deploy.status} />
      </div>
      {pct !== null ? (
        <div className="mt-2">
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
      {deployUrl ? (
        <a
          href={deployUrl}
          target="_blank"
          rel="noreferrer"
          className="mt-1.5 inline-block truncate font-mono text-[11px] text-muted-foreground underline-offset-2 hover:underline"
        >
          {deployUrl}
        </a>
      ) : null}

      <div className="mt-2.5 flex flex-wrap gap-1.5">
        {deployUrl ? (
          <Button asChild size="sm" variant="outline">
            <a href={deployUrl} target="_blank" rel="noreferrer">
              <ExternalLinkIcon aria-hidden="true" className="size-3.5" />
              Open
            </a>
          </Button>
        ) : null}
        {app ? (
          <Button asChild size="sm" variant="outline">
            <Link href="/logs" onClick={() => onSelectApp(app.slug)}>
              <TerminalIcon aria-hidden="true" className="size-3.5" />
              Logs
            </Link>
          </Button>
        ) : null}
        {app && canRollback ? (
          <Button
            size="sm"
            variant="outline"
            disabled={!agentConnected || rollbackBusy}
            onClick={() => void handleRollback()}
          >
            <RotateCcwIcon aria-hidden="true" className="size-3.5" />
            {rollbackBusy ? "Rolling back…" : "Rollback"}
          </Button>
        ) : null}
        {app ? (
          <Button
            size="sm"
            variant="ghost"
            disabled={!agentConnected}
            onClick={() => {
              onRedeploy(app.slug);
              toast("Opening deploy wizard");
            }}
          >
            <RocketIcon aria-hidden="true" className="size-3.5" />
            Redeploy
          </Button>
        ) : null}
        <Button size="sm" variant="ghost" onClick={() => void handleCopyId()}>
          <CopyIcon aria-hidden="true" className="size-3.5" />
          Copy ID
        </Button>
      </div>
    </li>
  );
}
