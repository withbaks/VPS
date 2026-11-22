"use client";

import { useEffect, useMemo, useState } from "react";
import Link from "next/link";
import {
  ActivityIcon,
  BoxesIcon,
  ExternalLinkIcon,
  PlusIcon,
  RocketIcon,
  ServerIcon,
  ShieldIcon,
} from "lucide-react";
import { EmptyState } from "@/components/ui/empty-state";
import { useDashboard } from "@/components/dashboard/provider";
import { Button } from "@/components/ui/button";
import { FirstRunChecklist } from "@/components/dashboard/happy-path";
import { DeployWizard } from "@/components/dashboard/deploy-wizard";
import { StatusPill } from "@/components/dashboard/status-pill";
import { BarChart, type BarDatum } from "@/components/dashboard/bar-chart";
import { preferredOpenURL } from "@/lib/api";
import { shortenDeployMessage } from "@/lib/deploy-message";

type AppRow = {
  id: string;
  slug: string;
  name: string;
  status: string;
  httpUrl?: string;
  url?: string;
};

function greetingForHour(hour: number): string {
  if (hour < 12) return "Good morning";
  if (hour < 18) return "Good afternoon";
  return "Good evening";
}

function startOfLocalDay(d: Date): Date {
  return new Date(d.getFullYear(), d.getMonth(), d.getDate());
}

function deployDayBuckets(
  deploys: {
    createdAt: string;
    status: string;
    appName?: string;
    appId?: string;
  }[],
  days = 7,
): BarDatum[] {
  const today = startOfLocalDay(new Date());
  const buckets: {
    key: string;
    label: string;
    ok: number;
    failed: number;
    apps: Map<string, { name: string; ok: number; failed: number }>;
  }[] = [];

  for (let i = days - 1; i >= 0; i--) {
    const day = new Date(today);
    day.setDate(today.getDate() - i);
    const key = `${day.getFullYear()}-${day.getMonth()}-${day.getDate()}`;
    const label =
      i === 0
        ? "Today"
        : day.toLocaleDateString(undefined, { weekday: "short" });
    buckets.push({ key, label, ok: 0, failed: 0, apps: new Map() });
  }

  const index = new Map(buckets.map((b, i) => [b.key, i]));
  for (const deploy of deploys) {
    const at = new Date(deploy.createdAt);
    if (Number.isNaN(at.getTime())) continue;
    const local = startOfLocalDay(at);
    const key = `${local.getFullYear()}-${local.getMonth()}-${local.getDate()}`;
    const idx = index.get(key);
    if (idx === undefined) continue;

    const s = String(deploy.status || "").toLowerCase();
    const isFailed = ["failed", "error", "crashed"].includes(s);
    if (isFailed) buckets[idx].failed += 1;
    else buckets[idx].ok += 1;

    const name =
      (deploy.appName && deploy.appName.trim()) ||
      deploy.appId ||
      "unknown";
    const row = buckets[idx].apps.get(name) || {
      name,
      ok: 0,
      failed: 0,
    };
    if (isFailed) row.failed += 1;
    else row.ok += 1;
    buckets[idx].apps.set(name, row);
  }

  return buckets.map((b) => {
    const value = b.ok + b.failed;
    const tone: BarDatum["tone"] =
      value === 0
        ? "neutral"
        : b.failed > 0 && b.ok > 0
          ? "warn"
          : b.failed > 0
            ? "critical"
            : "good";
    const hint =
      value === 0
        ? "none"
        : b.failed > 0 && b.ok > 0
          ? `${b.ok} ok · ${b.failed} failed`
          : b.failed > 0
            ? `${b.failed} failed`
            : `${b.ok} ok`;
    return {
      id: b.key,
      label: b.label,
      value,
      ok: b.ok,
      failed: b.failed,
      hint,
      tone,
      apps: [...b.apps.values()].sort(
        (a, c) => c.ok + c.failed - (a.ok + a.failed),
      ),
    };
  });
}

export function OverviewSection() {
  const {
    apps,
    state,
    error,
    status,
    deploys,
    currentTeam,
    agentConnected,
    wizardOpen,
    setWizardOpen,
    wizardPrefill,
    setWizardPrefill,
    onWizardSuccess,
    firstRun,
    hasApps,
    deploySuccess,
    setDeploySuccess,
    selectedApp,
    loginEmail,
    authUser,
    setSelectedSlug,
    getApiBase,
  } = useDashboard();

  const running = apps.filter((a: AppRow) => a.status === "running").length;
  const failed = apps.filter((a: AppRow) =>
    ["failed", "error", "crashed"].includes(
      String(a.status || "").toLowerCase(),
    ),
  ).length;
  const openUrl = deploySuccess
    ? preferredOpenURL(deploySuccess) || deploySuccess.url
    : null;
  const showFirstRun =
    !hasApps ||
    firstRun.phase === "open_url" ||
    firstRun.phase === "stack_down" ||
    firstRun.phase === "agent_down";

  const focusApp =
    (selectedApp as AppRow | null) ||
    (apps[0] as AppRow | undefined) ||
    null;
  const focusOpen = focusApp ? preferredOpenURL(focusApp) : null;

  const [hour, setHour] = useState(12);
  useEffect(() => {
    setHour(new Date().getHours());
  }, []);
  const greetName =
    (authUser as { email?: string } | null)?.email?.split("@")[0] ||
    loginEmail?.split("@")[0] ||
    "there";

  const chartData: BarDatum[] = useMemo(
    () =>
      deployDayBuckets(
        deploys as {
          createdAt: string;
          status: string;
          appName?: string;
          appId?: string;
        }[],
      ),
    [deploys],
  );
  const weekTotal = chartData.reduce((sum, d) => sum + d.value, 0);

  return (
    <div className="animate-rise space-y-5">
      <header className="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
        <div className="min-w-0">
          <p className="text-sm text-muted-foreground">
            {greetingForHour(hour)},{" "}
            <span className="text-foreground">{greetName}</span>
          </p>
          <h1 className="mt-1 text-3xl font-semibold tracking-tight text-foreground sm:text-[2.15rem] sm:leading-tight">
            Overview
          </h1>
          <p className="mt-2 max-w-lg text-sm leading-relaxed text-muted-foreground">
            {hasApps
              ? `${running}/${apps.length} running${
                  failed ? ` · ${failed} need care` : ""
                } · ${currentTeam || "no team"}`
              : "One successful deploy unlocks the rest of the console."}
          </p>
        </div>
        <div className="flex flex-wrap gap-2">
          <Button
            disabled={state === "error" || !agentConnected}
            onClick={() => setWizardOpen(true)}
          >
            <PlusIcon aria-hidden="true" className="size-3.5" />
            {hasApps ? "Deploy app" : "Deploy test sample"}
          </Button>
          {hasApps ? (
            <Button variant="outline" asChild>
              <Link href="/apps">Apps</Link>
            </Button>
          ) : null}
        </div>
      </header>

      {state === "error" ? (
        <div
          className="rounded-xl border border-destructive/30 bg-status-critical p-4"
          role="alert"
          aria-live="assertive"
        >
          <p className="text-sm font-medium text-status-critical-fg">
            Control plane unreachable
          </p>
          <p className="mt-1 text-sm text-muted-foreground">
            {error || "Start the stack, then refresh."}
          </p>
          <p className="mt-2 font-mono text-[11px] text-muted-foreground">
            make bootstrap && ./bin/baks doctor
          </p>
        </div>
      ) : null}

      {deploySuccess && openUrl ? (
        <div
          className="rounded-xl border border-status-good/40 bg-status-good/30 px-4 py-3"
          role="status"
          aria-live="polite"
        >
          <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
            <div className="min-w-0">
              <p className="text-sm font-semibold text-foreground">
                Deploy landed
              </p>
              <p className="mt-0.5 truncate font-mono text-xs text-muted-foreground">
                {deploySuccess.slug} · {openUrl}
              </p>
            </div>
            <div className="flex flex-wrap gap-2">
              <Button asChild>
                <a href={openUrl} target="_blank" rel="noreferrer">
                  Open
                </a>
              </Button>
              <Button variant="outline" onClick={() => setDeploySuccess(null)}>
                Dismiss
              </Button>
            </div>
          </div>
        </div>
      ) : null}

      {showFirstRun ? (
        <FirstRunChecklist
          firstRun={firstRun}
          teamSlug={currentTeam}
          onDeployClick={() => setWizardOpen(true)}
          deployDisabled={state === "error" || !agentConnected}
          openUrl={openUrl}
        />
      ) : null}

      {hasApps && firstRun.phase === "has_apps" ? (
        <>
          <section
            aria-label="Health summary"
            className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4"
          >
            {(
              [
                {
                  label: "Control plane",
                  value: status?.controlPlane || "ok",
                  detail: getApiBase(),
                  icon: ServerIcon,
                  tone: state === "error" ? "critical" : "good",
                },
                {
                  label: "Agent",
                  value: agentConnected ? "Connected" : "Offline",
                  detail: agentConnected
                    ? "Ready to deploy"
                    : "Start the agent",
                  icon: ActivityIcon,
                  tone: agentConnected ? "good" : "serious",
                },
                {
                  label: "TLS",
                  value: status?.tlsMode || "missing",
                  detail: status?.phase || "phase unknown",
                  icon: ShieldIcon,
                  tone: status?.tlsMode ? "neutral" : "warn",
                },
                {
                  label: "Fleet",
                  value: `${running}/${apps.length}`,
                  detail: failed ? `${failed} failed` : "All clear",
                  icon: BoxesIcon,
                  tone: failed ? "critical" : "good",
                },
              ] as const
            ).map((card) => (
              <div
                key={card.label}
                className="glass-panel rounded-2xl px-4 py-3.5"
              >
                <div className="flex items-center justify-between gap-2">
                  <p className="text-xs font-medium tracking-wide text-muted-foreground uppercase">
                    {card.label}
                  </p>
                  <card.icon
                    aria-hidden="true"
                    className="size-3.5 text-muted-foreground"
                  />
                </div>
                <p className="mt-2.5 text-xl font-semibold tracking-tight text-foreground capitalize">
                  {card.value}
                </p>
                <p className="mt-1 truncate font-mono text-[11px] text-muted-foreground">
                  {card.detail}
                </p>
                <div className="mt-2.5">
                  <StatusPill
                    status={
                      card.tone === "good"
                        ? "ok"
                        : card.tone === "critical"
                          ? "failed"
                          : card.tone === "serious"
                            ? "offline"
                            : card.tone === "warn"
                              ? "pending"
                              : "internal"
                    }
                    label={
                      card.tone === "good"
                        ? "healthy"
                        : card.tone === "critical"
                          ? "attention"
                          : card.tone === "serious"
                            ? "down"
                            : card.tone === "warn"
                              ? "check"
                              : "info"
                    }
                  />
                </div>
              </div>
            ))}
          </section>

          <section
            aria-label="Deploy activity"
            className="glass-panel rounded-[1.35rem] px-5 py-4 sm:px-6"
          >
            <div className="flex flex-col gap-1 sm:flex-row sm:items-end sm:justify-between">
              <div>
                <p className="text-xs font-medium tracking-wide text-muted-foreground uppercase">
                  Last 7 days
                </p>
                <h2 className="mt-0.5 text-base font-semibold tracking-tight text-foreground">
                  Deploys per day
                </h2>
              </div>
              <p className="text-xs text-muted-foreground">
                Green = clean · Red = failed · Hover a day for apps
              </p>
            </div>

            <div className="mt-4">
              <BarChart
                data={chartData}
                height={168}
                valueLabel="deploys"
                ariaLabel={`Deploys per day over the last 7 days. ${weekTotal} total.`}
                emptyLabel="No deploys in the last week"
              />
            </div>

            {focusApp ? (
              <div className="mt-3 flex items-center gap-2.5 border-t border-hairline pt-2.5">
                <div className="flex min-w-0 flex-1 items-center gap-2">
                  <p className="shrink-0 text-[11px] font-medium tracking-wide text-muted-foreground uppercase">
                    {["failed", "error", "crashed"].includes(
                      String(focusApp.status || "").toLowerCase(),
                    )
                      ? "Fix"
                      : focusOpen
                        ? "Open"
                        : "Continue"}
                  </p>
                  <p className="truncate text-sm font-medium text-foreground">
                    {focusApp.name}
                  </p>
                  <StatusPill status={focusApp.status} />
                  {focusOpen ? (
                    <p className="hidden min-w-0 truncate font-mono text-[11px] text-muted-foreground lg:block">
                      {focusOpen}
                    </p>
                  ) : null}
                </div>
                <div className="flex shrink-0 items-center gap-1.5">
                  {["failed", "error", "crashed"].includes(
                    String(focusApp.status || "").toLowerCase(),
                  ) ? (
                    <>
                      <Button size="sm" asChild>
                        <Link
                          href="/logs"
                          onClick={() => setSelectedSlug(focusApp.slug)}
                        >
                          Check logs
                        </Link>
                      </Button>
                      {focusOpen ? (
                        <Button variant="ghost" size="sm" asChild>
                          <a
                            href={focusOpen}
                            target="_blank"
                            rel="noreferrer"
                          >
                            <ExternalLinkIcon
                              aria-hidden="true"
                              className="size-3.5"
                            />
                            Open
                          </a>
                        </Button>
                      ) : null}
                    </>
                  ) : focusOpen ? (
                    <>
                      <Button size="sm" asChild>
                        <a href={focusOpen} target="_blank" rel="noreferrer">
                          <ExternalLinkIcon
                            aria-hidden="true"
                            className="size-3.5"
                          />
                          Open app
                        </a>
                      </Button>
                      <Button variant="ghost" size="sm" asChild>
                        <Link
                          href="/logs"
                          onClick={() => setSelectedSlug(focusApp.slug)}
                        >
                          Logs
                        </Link>
                      </Button>
                    </>
                  ) : (
                    <Button size="sm" asChild>
                      <Link
                        href="/apps"
                        onClick={() => setSelectedSlug(focusApp.slug)}
                      >
                        View app
                      </Link>
                    </Button>
                  )}
                </div>
              </div>
            ) : null}
          </section>

          <section aria-label="Recent deploys" className="space-y-3">
            <div className="flex items-center justify-between gap-2">
              <h2 className="text-sm font-semibold text-foreground">
                Latest deploys
              </h2>
              <Link
                href="/rollouts"
                className="text-xs text-muted-foreground underline-offset-2 hover:underline"
              >
                Rollouts
              </Link>
            </div>
            <div className="glass-panel overflow-hidden rounded-[1.35rem]">
              {deploys.length === 0 ? (
                <EmptyState
                  compact
                  icon={RocketIcon}
                  title="No deploys yet"
                  description="New rolls will show up here."
                />
              ) : (
                <ul className="divide-y divide-hairline">
                  {deploys.slice(0, 3).map(
                    (deploy: {
                      id: string;
                      appName?: string;
                      status: string;
                      message?: string;
                    }) => {
                      const short = shortenDeployMessage(deploy.message);
                      return (
                        <li
                          key={deploy.id}
                          className="flex items-center justify-between gap-3 px-5 py-3.5"
                        >
                          <div className="min-w-0">
                            <p className="truncate font-mono text-sm text-foreground">
                              {deploy.appName || deploy.id}
                            </p>
                            {short ? (
                              <p className="mt-0.5 truncate text-xs text-muted-foreground">
                                {short}
                              </p>
                            ) : null}
                          </div>
                          <StatusPill status={deploy.status} />
                        </li>
                      );
                    },
                  )}
                </ul>
              )}
            </div>
          </section>
        </>
      ) : null}

      <DeployWizard
        open={wizardOpen}
        onOpenChange={(next) => {
          setWizardOpen(next);
          if (!next) setWizardPrefill(null);
        }}
        onSuccess={onWizardSuccess}
        disabled={!agentConnected}
        prefill={wizardPrefill}
      />
    </div>
  );
}
