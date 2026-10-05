"use client";

import { useEffect, useMemo, useState, type ReactNode } from "react";
import Link from "next/link";
import {
  ChevronDownIcon,
  ExternalLinkIcon,
  GlobeIcon,
  PlusIcon,
  RocketIcon,
  SearchIcon,
  XIcon,
} from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Combobox } from "@/components/ui/combobox";
import { EmptyState } from "@/components/ui/empty-state";
import { useDashboard } from "@/components/dashboard/provider";
import {
  FirstRunChecklist,
  PhaseEmptyState,
  copyText,
} from "@/components/dashboard/happy-path";
import { DeployWizard } from "@/components/dashboard/deploy-wizard";
import { PageHeader } from "@/components/layout/page-header";
import { preferredOpenURL } from "@/lib/api";
import { shortenDeployMessage } from "@/lib/deploy-message";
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

type DeployRow = {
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

type TabId = "apps" | "deploys";
type DeployOutcome = "all" | "ok" | "failed";

function deployFailed(status: string): boolean {
  const tone = resolveStatusTone(status);
  return tone === "critical" || /fail|error|crash/i.test(status || "");
}

function SearchField({
  value,
  onChange,
  placeholder,
  "aria-label": ariaLabel,
}: {
  value: string;
  onChange: (value: string) => void;
  placeholder: string;
  "aria-label": string;
}) {
  return (
    <div className="relative">
      <SearchIcon
        aria-hidden="true"
        className="pointer-events-none absolute top-1/2 left-3.5 size-4 -translate-y-1/2 text-muted-foreground"
      />
      <input
        value={value}
        onChange={(e) => onChange(e.target.value)}
        placeholder={placeholder}
        aria-label={ariaLabel}
        className="h-11 w-full rounded-2xl border border-hairline/80 bg-card/70 pr-10 pl-10 text-sm text-foreground outline-none backdrop-blur-sm placeholder:text-muted-foreground focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/30"
      />
      {value ? (
        <button
          type="button"
          aria-label="Clear search"
          className="absolute top-1/2 right-3 -translate-y-1/2 rounded-md p-1 text-muted-foreground hover:bg-muted hover:text-foreground"
          onClick={() => onChange("")}
        >
          <XIcon className="size-3.5" aria-hidden="true" />
        </button>
      ) : null}
    </div>
  );
}

function DetailItem({
  label,
  children,
}: {
  label: string;
  children: ReactNode;
}) {
  return (
    <div className="min-w-0 rounded-xl bg-well/80 px-3 py-2.5 ring-1 ring-hairline/60">
      <p className="text-[10px] font-medium tracking-wide text-muted-foreground uppercase">
        {label}
      </p>
      <div className="mt-1 break-all text-sm text-foreground">{children}</div>
    </div>
  );
}

function DeployListItem({ deploy }: { deploy: DeployRow }) {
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
    </li>
  );
}

export function AppsSection() {
  const {
    apps,
    deploys,
    hint,
    state,
    error,
    selectedSlug,
    setSelectedSlug,
    setLogService,
    agentConnected,
    currentTeam,
    wizardOpen,
    setWizardOpen,
    deploySuccess,
    setDeploySuccess,
    onWizardSuccess,
    firstRun,
    hasApps,
    selectedApp,
  } = useDashboard();

  const [tab, setTab] = useState<TabId>("apps");
  const [detailsOpen, setDetailsOpen] = useState(false);
  const [collapsed, setCollapsed] = useState(false);
  const [appQuery, setAppQuery] = useState("");
  const [deployQuery, setDeployQuery] = useState("");
  const [deployApp, setDeployApp] = useState("all");
  const [deployOutcome, setDeployOutcome] = useState<DeployOutcome>("all");
  const [drawerApp, setDrawerApp] = useState<string | null>(null);

  const focus =
    (selectedApp as AppRow | null) ||
    (apps[0] as AppRow | undefined) ||
    null;
  const focusSlug = focus?.slug || selectedSlug;
  const successApp =
    deploySuccess &&
    apps.find((a: { slug: string }) => a.slug === deploySuccess.slug);

  const appRows = apps as AppRow[];
  const filteredApps = useMemo(() => {
    const q = appQuery.trim().toLowerCase();
    if (!q) return appRows;
    return appRows.filter((app) => {
      const hay = [
        app.name,
        app.slug,
        app.status,
        preferredOpenURL(app),
        ...(app.customDomains || []),
      ]
        .filter(Boolean)
        .join(" ")
        .toLowerCase();
      return hay.includes(q);
    });
  }, [appRows, appQuery]);

  const filteredDeploys = useMemo(() => {
    const rows = deploys as DeployRow[];
    const q = deployQuery.trim().toLowerCase();
    return rows.filter((deploy) => {
      if (deployApp !== "all") {
        const name = (deploy.appName || "").toLowerCase();
        if (name !== deployApp.toLowerCase()) return false;
      }
      if (deployOutcome === "failed" && !deployFailed(deploy.status))
        return false;
      if (deployOutcome === "ok" && deployFailed(deploy.status)) return false;
      if (!q) return true;
      const hay = [
        deploy.appName,
        deploy.id,
        deploy.status,
        deploy.message,
        deploy.strategy,
        deploy.kind,
      ]
        .filter(Boolean)
        .join(" ")
        .toLowerCase();
      return hay.includes(q);
    });
  }, [deploys, deployQuery, deployApp, deployOutcome]);

  const drawerDeploys = useMemo(() => {
    if (!drawerApp) return [];
    const key = drawerApp.toLowerCase();
    return (deploys as DeployRow[]).filter((d) => {
      const name = (d.appName || "").toLowerCase();
      return name === key || name.includes(key);
    });
  }, [deploys, drawerApp]);

  const deployAppOptions = useMemo(() => {
    const names = new Set<string>();
    for (const d of deploys as DeployRow[]) {
      if (d.appName) names.add(d.appName);
    }
    for (const a of appRows) names.add(a.name);
    return [
      { value: "all", label: "All apps" },
      ...[...names].sort().map((name) => ({
        value: name,
        label: name,
      })),
    ];
  }, [deploys, appRows]);

  useEffect(() => {
    if (!drawerApp) return;
    function onKey(e: KeyboardEvent) {
      if (e.key === "Escape") setDrawerApp(null);
    }
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [drawerApp]);

  function toggleApp(slug: string) {
    if (slug === focusSlug && !collapsed) {
      setCollapsed(true);
      setDetailsOpen(false);
      return;
    }
    setSelectedSlug(slug);
    setLogService("");
    setDetailsOpen(false);
    setCollapsed(false);
  }

  function openAppDeploys(app: AppRow) {
    setDrawerApp(app.name || app.slug);
  }

  return (
    <div className="animate-rise space-y-4">
      <PageHeader
        title="Apps"
        description={
          hasApps
            ? "Search and open an app, or review deploys in the other tab."
            : "Deploy the hello example to create your first app."
        }
        badge={
          hasApps ? (
            <Badge
              variant="outline"
              className="rounded-sm font-mono text-[11px]"
            >
              {apps.length} total
            </Badge>
          ) : null
        }
        actions={
          <Button
            disabled={state === "error" || !agentConnected}
            onClick={() => setWizardOpen(true)}
          >
            <PlusIcon aria-hidden="true" className="size-3.5" />
            Deploy app
          </Button>
        }
      />

      {deploySuccess ? (
        <div
          className="rounded-xl border border-status-good/50 bg-status-good/35 px-4 py-3"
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
                <p className="text-sm font-semibold text-foreground">
                  {successApp?.status === "running" ||
                  preferredOpenURL(deploySuccess) ||
                  deploySuccess.url
                    ? "Deploy succeeded"
                    : "Deploy queued"}
                </p>
              </div>
              <p className="mt-1 truncate font-mono text-xs text-muted-foreground">
                {deploySuccess.slug}
                {preferredOpenURL(deploySuccess)
                  ? ` · ${preferredOpenURL(deploySuccess)}`
                  : ""}
              </p>
            </div>
            <div className="flex flex-wrap gap-2">
              {preferredOpenURL(deploySuccess) ? (
                <Button asChild>
                  <a
                    href={preferredOpenURL(deploySuccess)}
                    target="_blank"
                    rel="noreferrer"
                  >
                    Open URL
                  </a>
                </Button>
              ) : null}
              <Button
                size="sm"
                variant="outline"
                onClick={() => copyText(deploySuccess.trustTip)}
              >
                Copy TLS tip
              </Button>
              <Button
                size="sm"
                variant="ghost"
                onClick={() => setDeploySuccess(null)}
              >
                Dismiss
              </Button>
            </div>
          </div>
        </div>
      ) : null}

      {state === "error" ? (
        <div
          className="rounded-xl border border-destructive/30 bg-destructive/5 p-4"
          role="alert"
        >
          <p className="text-sm font-medium text-destructive">
            Control plane unreachable
          </p>
          <p className="mt-1 text-sm text-muted-foreground">{error}</p>
          <p className="mt-2 font-mono text-[11px] text-muted-foreground">
            make bootstrap && baks doctor
          </p>
        </div>
      ) : null}

      {!hasApps && state !== "loading" && state !== "error" ? (
        <FirstRunChecklist
          firstRun={firstRun}
          teamSlug={currentTeam}
          onDeployClick={() => setWizardOpen(true)}
          deployDisabled={!agentConnected}
          openUrl={
            deploySuccess
              ? preferredOpenURL(deploySuccess) || deploySuccess.url
              : null
          }
        />
      ) : null}

      {state === "error" && !hasApps ? (
        <PhaseEmptyState
          firstRun={firstRun}
          onDeployClick={() => setWizardOpen(true)}
          deployDisabled
        />
      ) : null}

      {hasApps ? (
        <>
          <div
            role="tablist"
            aria-label="Apps views"
            className="flex w-fit gap-0.5 rounded-full border border-hairline/70 bg-card/55 p-0.5"
          >
            {(
              [
                { id: "apps" as const, label: "Apps", count: apps.length },
                {
                  id: "deploys" as const,
                  label: "Deploys",
                  count: deploys.length,
                },
              ] as const
            ).map((item) => {
              const active = tab === item.id;
              return (
                <button
                  key={item.id}
                  type="button"
                  role="tab"
                  aria-selected={active}
                  onClick={() => setTab(item.id)}
                  className={cn(
                    "rounded-full px-3 py-1.5 text-xs font-medium transition-colors",
                    active
                      ? "bg-primary text-primary-foreground"
                      : "text-muted-foreground hover:text-foreground",
                  )}
                >
                  {item.label}
                  <span
                    className={cn(
                      "ml-1.5 font-mono tabular-nums",
                      active ? "opacity-80" : "opacity-60",
                    )}
                  >
                    {item.count}
                  </span>
                </button>
              );
            })}
          </div>

          {tab === "apps" ? (
            <section aria-label="Apps" className="space-y-3">
              <SearchField
                value={appQuery}
                onChange={setAppQuery}
                placeholder="Search apps by name, slug, or URL"
                aria-label="Search apps"
              />

              {filteredApps.length === 0 ? (
                <EmptyState
                  compact
                  icon={SearchIcon}
                  title="No matching apps"
                  description="Try another name, slug, or clear the search."
                />
              ) : (
                <ul className="grid gap-3 sm:grid-cols-2">
                  {filteredApps.map((app) => {
                    const open = preferredOpenURL(app);
                    const expanded = !collapsed && app.slug === focusSlug;
                    const replicas =
                      app.replicas && app.replicas > 0 ? app.replicas : 1;
                    const panelId = `app-card-${app.slug}`;

                    return (
                      <li key={app.id} className="min-w-0">
                        <article
                          className={cn(
                            "glass-panel overflow-hidden rounded-2xl transition-shadow",
                            expanded && "ring-1 ring-hairline-strong",
                          )}
                        >
                          <button
                            type="button"
                            aria-expanded={expanded}
                            aria-controls={panelId}
                            onClick={() => toggleApp(app.slug)}
                            className="flex w-full items-start gap-3 px-4 py-3.5 text-left hover:bg-muted/30"
                          >
                            <span className="min-w-0 flex-1">
                              <span className="flex flex-wrap items-center gap-2">
                                <span className="truncate text-sm font-semibold text-foreground">
                                  {app.name}
                                </span>
                                <StatusPill status={app.status} />
                              </span>
                              <span className="mt-1 block truncate font-mono text-[11px] text-muted-foreground">
                                {open || app.slug}
                                {replicas > 1 ? ` · ×${replicas}` : ""}
                              </span>
                            </span>
                            <ChevronDownIcon
                              aria-hidden="true"
                              className={cn(
                                "mt-1 size-4 shrink-0 text-muted-foreground transition-transform",
                                expanded ? "rotate-0" : "-rotate-90",
                              )}
                            />
                          </button>

                          {expanded ? (
                            <div
                              id={panelId}
                              className="space-y-3 border-t border-hairline px-4 py-3"
                            >
                              {app.customDomains &&
                              app.customDomains.length > 0 ? (
                                <p className="flex flex-wrap items-center gap-1.5 text-[11px] text-muted-foreground">
                                  <GlobeIcon
                                    aria-hidden="true"
                                    className="size-3 shrink-0"
                                  />
                                  <span className="font-medium text-foreground/80">
                                    Custom domain
                                  </span>
                                  <span className="font-mono">
                                    {app.customDomains.join(", ")}
                                  </span>
                                </p>
                              ) : null}

                              <div className="flex flex-wrap gap-2">
                                {open ? (
                                  <Button asChild size="sm">
                                    <a
                                      href={open}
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
                                <Button
                                  size="sm"
                                  variant="outline"
                                  disabled={!agentConnected}
                                  onClick={() => setWizardOpen(true)}
                                >
                                  Redeploy
                                </Button>
                                <Button
                                  size="sm"
                                  variant="ghost"
                                  onClick={() => openAppDeploys(app)}
                                >
                                  View deployments
                                </Button>
                              </div>

                              <nav
                                aria-label={`${app.name} shortcuts`}
                                className="flex flex-wrap items-center gap-x-1 text-xs text-muted-foreground"
                              >
                                {(
                                  [
                                    { href: "/logs", label: "Logs" },
                                    { href: "/metrics", label: "Metrics" },
                                    { href: "/secrets", label: "Secrets" },
                                    { href: "/scale", label: "Scale" },
                                  ] as const
                                ).map((item, i) => (
                                  <span
                                    key={item.href}
                                    className="inline-flex items-center"
                                  >
                                    {i > 0 ? (
                                      <span
                                        className="mx-1.5 opacity-40"
                                        aria-hidden="true"
                                      >
                                        ·
                                      </span>
                                    ) : null}
                                    <Link
                                      href={item.href}
                                      onClick={() =>
                                        setSelectedSlug(app.slug)
                                      }
                                      className="underline-offset-2 hover:text-foreground hover:underline"
                                    >
                                      {item.label}
                                    </Link>
                                  </span>
                                ))}
                              </nav>

                              <button
                                type="button"
                                className="inline-flex items-center gap-1 text-xs text-muted-foreground hover:text-foreground"
                                aria-expanded={detailsOpen}
                                onClick={() => setDetailsOpen((v) => !v)}
                              >
                                <ChevronDownIcon
                                  className={cn(
                                    "size-3.5 transition-transform",
                                    detailsOpen ? "rotate-0" : "-rotate-90",
                                  )}
                                  aria-hidden="true"
                                />
                                {detailsOpen ? "Hide details" : "Show details"}
                              </button>

                              {detailsOpen ? (
                                <div className="grid gap-2 sm:grid-cols-2">
                                  <DetailItem label="Slug">
                                    <span className="font-mono text-xs">
                                      {app.slug}
                                    </span>
                                  </DetailItem>
                                  <DetailItem label="Status">
                                    <StatusPill status={app.status} />
                                  </DetailItem>
                                  <DetailItem label="Replicas">
                                    {replicas}
                                  </DetailItem>
                                  <DetailItem label="URL">
                                    {open ? (
                                      <a
                                        href={open}
                                        target="_blank"
                                        rel="noreferrer"
                                        className="font-mono text-xs underline-offset-2 hover:underline"
                                      >
                                        {open}
                                      </a>
                                    ) : (
                                      <span className="text-muted-foreground">
                                        Pending
                                      </span>
                                    )}
                                  </DetailItem>
                                  {app.customDomains &&
                                  app.customDomains.length > 0 ? (
                                    <DetailItem label="Custom domain">
                                      <span className="font-mono text-xs">
                                        {app.customDomains.join(", ")}
                                      </span>
                                    </DetailItem>
                                  ) : null}
                                  <DetailItem label="Image">
                                    {app.image ? (
                                      <span className="font-mono text-xs">
                                        {app.image}
                                      </span>
                                    ) : (
                                      <span className="text-muted-foreground">
                                        Not recorded yet
                                      </span>
                                    )}
                                  </DetailItem>
                                  {app.previousImage ? (
                                    <DetailItem label="Previous image">
                                      <span className="font-mono text-xs">
                                        {app.previousImage}
                                      </span>
                                    </DetailItem>
                                  ) : null}
                                  {app.githubRepo ? (
                                    <DetailItem label="Repository">
                                      <span className="font-mono text-xs">
                                        {app.githubRepo}@
                                        {app.githubBranch || "main"}
                                      </span>
                                    </DetailItem>
                                  ) : null}
                                  {app.services &&
                                  app.services.length > 0 ? (
                                    <DetailItem label="Services">
                                      <ul className="space-y-1 font-mono text-xs">
                                        {app.services.map((svc) => {
                                          const svcOpen =
                                            preferredOpenURL(svc);
                                          return (
                                            <li key={svc.name}>
                                              {svc.name}
                                              {svc.primary ? " ★" : ""} ·{" "}
                                              {svc.public
                                                ? "public"
                                                : "private"}
                                              {svc.status
                                                ? ` · ${svc.status}`
                                                : ""}
                                              {svcOpen
                                                ? ` · ${svcOpen}`
                                                : null}
                                            </li>
                                          );
                                        })}
                                      </ul>
                                    </DetailItem>
                                  ) : null}
                                </div>
                              ) : null}
                            </div>
                          ) : null}
                        </article>
                      </li>
                    );
                  })}
                </ul>
              )}
            </section>
          ) : (
            <section aria-label="Deploys" className="space-y-3">
              <div className="flex flex-col gap-2 sm:flex-row sm:items-center">
                <div className="min-w-0 flex-1">
                  <SearchField
                    value={deployQuery}
                    onChange={setDeployQuery}
                    placeholder="Search deploys"
                    aria-label="Search deploys"
                  />
                </div>
                <div className="flex flex-wrap gap-2 sm:w-auto">
                  <Combobox
                    options={deployAppOptions}
                    value={deployApp}
                    onValueChange={setDeployApp}
                    placeholder="All apps"
                    searchPlaceholder="Filter by app…"
                    emptyText="No apps found."
                    aria-label="Filter deploys by app"
                    className="min-w-[9rem]"
                    contentClassName="min-w-48"
                  />
                  <Combobox
                    options={[
                      { value: "all", label: "All outcomes" },
                      { value: "ok", label: "Succeeded" },
                      { value: "failed", label: "Failed" },
                    ]}
                    value={deployOutcome}
                    onValueChange={(v) =>
                      setDeployOutcome(v as DeployOutcome)
                    }
                    placeholder="Outcome"
                    searchPlaceholder="Filter outcome…"
                    aria-label="Filter deploys by outcome"
                    className="min-w-[8.5rem]"
                    contentClassName="min-w-40"
                  />
                </div>
              </div>

              <div className="flex items-center justify-between gap-2">
                <p className="font-mono text-[11px] text-muted-foreground">
                  {filteredDeploys.length} shown
                </p>
                <Link
                  href="/rollouts"
                  className="text-xs text-muted-foreground underline-offset-2 hover:underline"
                >
                  Full rollouts
                </Link>
              </div>

              <div className="glass-panel overflow-hidden rounded-[1.35rem]">
                {state === "loading" ? (
                  <p className="px-4 py-4 text-sm text-muted-foreground">
                    Loading…
                  </p>
                ) : null}

                {state === "ready" && deploys.length === 0 ? (
                  <EmptyState
                    compact
                    icon={RocketIcon}
                    title="No deploys yet"
                    description={
                      hint || "Use Deploy app to ship the hello example."
                    }
                    actions={
                      <Button
                        size="sm"
                        disabled={!agentConnected}
                        onClick={() => setWizardOpen(true)}
                      >
                        Deploy
                      </Button>
                    }
                  />
                ) : null}

                {state === "ready" &&
                deploys.length > 0 &&
                filteredDeploys.length === 0 ? (
                  <EmptyState
                    compact
                    icon={SearchIcon}
                    title="No matching deploys"
                    description="Clear filters or try another search."
                  />
                ) : null}

                {state === "ready" && filteredDeploys.length > 0 ? (
                  <ul className="max-h-[28rem] divide-y divide-hairline overflow-y-auto">
                    {filteredDeploys.map((deploy) => (
                      <DeployListItem key={deploy.id} deploy={deploy} />
                    ))}
                  </ul>
                ) : null}
              </div>
            </section>
          )}
        </>
      ) : null}

      {drawerApp ? (
        <div className="fixed inset-0 z-50 flex justify-end">
          <button
            type="button"
            className="absolute inset-0 bg-black/40 backdrop-blur-[2px]"
            aria-label="Close deployments panel"
            onClick={() => setDrawerApp(null)}
          />
          <aside
            role="dialog"
            aria-modal="true"
            aria-label={`Deployments for ${drawerApp}`}
            className="relative flex h-full w-full flex-col border-l border-hairline bg-background shadow-xl sm:w-1/2"
          >
            <div className="flex items-start justify-between gap-3 border-b border-hairline px-5 py-4">
              <div className="min-w-0">
                <p className="text-xs font-medium tracking-wide text-muted-foreground uppercase">
                  Deployments
                </p>
                <h2 className="mt-0.5 truncate text-lg font-semibold text-foreground">
                  {drawerApp}
                </h2>
                <p className="mt-0.5 font-mono text-[11px] text-muted-foreground">
                  {drawerDeploys.length} deploy
                  {drawerDeploys.length === 1 ? "" : "s"}
                </p>
              </div>
              <Button
                type="button"
                size="icon-sm"
                variant="ghost"
                aria-label="Close"
                onClick={() => setDrawerApp(null)}
              >
                <XIcon aria-hidden="true" />
              </Button>
            </div>

            <div className="min-h-0 flex-1 overflow-y-auto">
              {drawerDeploys.length === 0 ? (
                <EmptyState
                  compact
                  icon={RocketIcon}
                  title="No deploys for this app"
                  description="Redeploy to start a new rollout."
                />
              ) : (
                <ul className="divide-y divide-hairline">
                  {drawerDeploys.map((deploy) => (
                    <DeployListItem key={deploy.id} deploy={deploy} />
                  ))}
                </ul>
              )}
            </div>

            <div className="border-t border-hairline px-5 py-3">
              <Button
                variant="outline"
                size="sm"
                className="w-full"
                asChild
              >
                <Link href="/rollouts">Open full rollouts</Link>
              </Button>
            </div>
          </aside>
        </div>
      ) : null}

      <DeployWizard
        open={wizardOpen}
        onOpenChange={setWizardOpen}
        onSuccess={onWizardSuccess}
        disabled={!agentConnected}
      />
    </div>
  );
}
