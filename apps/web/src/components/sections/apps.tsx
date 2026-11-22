"use client";

import { useEffect, useMemo, useState, type ReactNode } from "react";
import { createPortal } from "react-dom";
import Link from "next/link";
import {
  ChevronDownIcon,
  ExternalLinkIcon,
  GlobeIcon,
  PlusIcon,
  RocketIcon,
  SearchIcon,
  Trash2Icon,
  XIcon,
} from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { EmptyState } from "@/components/ui/empty-state";
import { SearchField } from "@/components/ui/search-field";
import { useToast } from "@/components/ui/toast";
import { useDashboard } from "@/components/dashboard/provider";
import {
  FirstRunChecklist,
  PhaseEmptyState,
  copyText,
} from "@/components/dashboard/happy-path";
import { DeployWizard } from "@/components/dashboard/deploy-wizard";
import { DeployListItem } from "@/components/dashboard/deploy-list-item";
import { DomainPanel } from "@/components/dashboard/domain-panel";
import { PageHeader } from "@/components/layout/page-header";
import { preferredOpenURL } from "@/lib/api";
import { StatusPill } from "@/components/dashboard/status-pill";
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
    previousImage?: string;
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

export function AppsSection() {
  const {
    apps,
    deploys,
    state,
    error,
    selectedSlug,
    setSelectedSlug,
    setLogService,
    agentConnected,
    currentTeam,
    wizardOpen,
    setWizardOpen,
    wizardPrefill,
    setWizardPrefill,
    deploySuccess,
    setDeploySuccess,
    onWizardSuccess,
    firstRun,
    hasApps,
    selectedApp,
    status,
    refreshAppsAndDeploys,
    onDestroyApp,
    deployBusy,
  } = useDashboard();
  const { toast } = useToast();

  const [detailsOpen, setDetailsOpen] = useState(false);
  const [collapsed, setCollapsed] = useState(false);
  const [appQuery, setAppQuery] = useState("");
  const [drawerApp, setDrawerApp] = useState<string | null>(null);
  const [domainAppSlug, setDomainAppSlug] = useState<string | null>(null);
  const [portalReady, setPortalReady] = useState(false);
  const [deletingSlug, setDeletingSlug] = useState("");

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

  const drawerDeploys = useMemo(() => {
    if (!drawerApp) return [];
    const key = drawerApp.toLowerCase();
    return (deploys as DeployRow[]).filter((d) => {
      const name = (d.appName || "").toLowerCase();
      return name === key || name.includes(key);
    });
  }, [deploys, drawerApp]);

  useEffect(() => {
    setPortalReady(true);
  }, []);

  useEffect(() => {
    if (typeof window === "undefined") return;
    const params = new URLSearchParams(window.location.search);
    const domainsSlug = params.get("domains");
    if (!domainsSlug) return;
    setDomainAppSlug(domainsSlug);
    setSelectedSlug(domainsSlug);
    params.delete("domains");
    const next = params.toString();
    const url = `${window.location.pathname}${next ? `?${next}` : ""}${window.location.hash}`;
    window.history.replaceState({}, "", url);
  }, [setSelectedSlug]);

  useEffect(() => {
    if (!drawerApp) return;
    function onKey(e: KeyboardEvent) {
      if (e.key === "Escape") setDrawerApp(null);
    }
    window.addEventListener("keydown", onKey);
    const prev = document.body.style.overflow;
    document.body.style.overflow = "hidden";
    return () => {
      window.removeEventListener("keydown", onKey);
      document.body.style.overflow = prev;
    };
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
    setDomainAppSlug(null);
    setDrawerApp(app.name || app.slug);
  }

  function openAppDomains(app: AppRow) {
    selectApp(app.slug);
    setDrawerApp(null);
    setDomainAppSlug(app.slug);
  }

  function selectApp(slug: string) {
    setSelectedSlug(slug);
    setLogService("");
  }

  function redeployApp(slug: string) {
    selectApp(slug);
    setWizardOpen(true);
  }

  const domainPanelApp = useMemo(() => {
    if (!domainAppSlug) return null;
    return (
      appRows.find((a) => a.slug === domainAppSlug) ||
      (selectedApp?.slug === domainAppSlug
        ? (selectedApp as AppRow)
        : null)
    );
  }, [appRows, domainAppSlug, selectedApp]);

  return (
    <div className="animate-rise space-y-4">
      <PageHeader
        title="Apps"
        description={
          hasApps
            ? "Search apps, manage domains, or open per-app deployments."
            : "Deploy from GitHub or a folder, or run a test sample to create your first app."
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
                onClick={() => {
                  void copyText(deploySuccess.trustTip).then(() => {
                    toast("TLS tip copied");
                  });
                }}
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
                  const lastFail = (deploys as DeployRow[]).find((d) => {
                    const match =
                      d.appName === app.slug ||
                      d.appName === app.name ||
                      (d as { appId?: string }).appId === app.id;
                    if (!match) return false;
                    const s = (d.status || "").toLowerCase();
                    return s === "failed" || s === "error";
                  });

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
                            <span className="mt-1 block truncate font-mono text-[11px] text-foreground/70">
                              {open || app.slug}
                              {replicas > 1 ? ` · ×${replicas}` : ""}
                            </span>
                            {lastFail?.message &&
                            (app.status || "").toLowerCase() === "failed" ? (
                              <span className="mt-1.5 block text-left text-[11px] leading-snug text-status-critical-fg">
                                {lastFail.message}
                              </span>
                            ) : null}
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
                                  {app.customDomains.length > 1 ? "s" : ""}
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
                                onClick={() => {
                                  setWizardPrefill({
                                    appSlug: app.slug,
                                    source: app.githubRepo
                                      ? "github"
                                      : "upload",
                                  });
                                  setWizardOpen(true);
                                }}
                              >
                                Redeploy
                              </Button>
                              <Button
                                size="sm"
                                variant="outline"
                                onClick={() => openAppDomains(app)}
                              >
                                <GlobeIcon
                                  aria-hidden="true"
                                  className="size-3.5"
                                />
                                Domains
                                {app.customDomains &&
                                app.customDomains.length > 0
                                  ? ` (${app.customDomains.length})`
                                  : ""}
                              </Button>
                              <Button
                                size="sm"
                                variant="ghost"
                                onClick={() => openAppDeploys(app)}
                              >
                                View deployments
                              </Button>
                              <Button
                                size="sm"
                                variant="destructive"
                                disabled={
                                  deployBusy ||
                                  deletingSlug === app.slug ||
                                  app.status === "destroying"
                                }
                                onClick={() => {
                                  void (async () => {
                                    if (
                                      !window.confirm(
                                        `Delete ${app.name}? This tears down containers and routes.`,
                                      )
                                    ) {
                                      return;
                                    }
                                    setDeletingSlug(app.slug);
                                    const ok = await onDestroyApp(app.slug);
                                    setDeletingSlug("");
                                    if (ok) {
                                      toast(`Delete queued for ${app.slug}`, {
                                        tone: "good",
                                      });
                                    } else {
                                      toast("Could not delete app", {
                                        tone: "critical",
                                      });
                                    }
                                  })();
                                }}
                              >
                                <Trash2Icon
                                  aria-hidden="true"
                                  className="size-3.5"
                                />
                                {app.status === "destroying" ||
                                deletingSlug === app.slug
                                  ? "Deleting…"
                                  : "Delete"}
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
        </>
      ) : null}

      {portalReady && drawerApp
        ? createPortal(
            <div className="fixed inset-0 z-[100] flex justify-end">
              <button
                type="button"
                className="absolute inset-0 animate-overlay-fade bg-black/45"
                aria-label="Close deployments panel"
                onClick={() => setDrawerApp(null)}
              />
              <aside
                role="dialog"
                aria-modal="true"
                aria-label={`Deployments for ${drawerApp}`}
                className="relative flex h-full w-full flex-col border-l border-hairline bg-background shadow-xl animate-sheet-slide sm:w-1/2"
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
                        <DeployListItem
                          key={deploy.id}
                          deploy={deploy}
                          apps={appRows}
                          onSelectApp={selectApp}
                          onRedeploy={redeployApp}
                        />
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
            </div>,
            document.body,
          )
        : null}

      {domainPanelApp ? (
        <DomainPanel
          app={domainPanelApp}
          status={status}
          onClose={() => setDomainAppSlug(null)}
          onChanged={refreshAppsAndDeploys}
        />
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
